package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
	"github.com/Depthmark/repositories-settings/internal/logger"
	"github.com/Depthmark/repositories-settings/internal/reconciler"
	"github.com/Depthmark/repositories-settings/internal/yamlstrict"
	"github.com/golang-jwt/jwt/v5"
)

// decodeAPIError reads an /api error body and checks the fields every one
// carries.
func decodeAPIError(t *testing.T, rr *httptest.ResponseRecorder) apiErrorResponse {
	t.Helper()
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json: %s", ct, rr.Body.String())
	}
	var body apiErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding %q: %v", rr.Body.String(), err)
	}
	if body.Error != http.StatusText(rr.Code) {
		t.Errorf("error = %q, want the generic %q", body.Error, http.StatusText(rr.Code))
	}
	if body.TraceID == "" || body.TraceID != rr.Header().Get("X-Request-ID") {
		t.Errorf("trace_id = %q, want the request's %q", body.TraceID, rr.Header().Get("X-Request-ID"))
	}
	return body
}

// apiServer serves /api with the static token "t" and settings that load
// whatever settings returns, against a GitHub at upstream.
func apiServer(t *testing.T, logs *bytes.Buffer, settings func(context.Context, config.Repo, string) (*config.Resolution, error)) *Server {
	t.Helper()
	rl := ghclient.NewRateLimiter(logger.Discard(), ghclient.Options{Concurrency: 2})
	t.Cleanup(rl.Stop)
	return New(":0", Deps{
		Logger:     slog.New(slog.NewTextHandler(logs, nil)),
		Client:     ghclient.New(ghclient.Config{APIURL: "https://example.invalid", Limiter: rl, Logger: logger.Discard()}),
		Reconciler: reconciler.New(logger.Discard()),
		APIToken:   "t",
		Settings:   settings,
	})
}

func apiRequest(path, bearer, body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	return req
}

// Every /api refusal and failure answers JSON with its status, a stable
// code, the trace ID and help, and a failure keeps its reason in the log.
func TestAPIErrors_AnswerJSONWithCodeAndHelp(t *testing.T) {
	const secret = "token ghs_leaky"
	invalid := func(context.Context, config.Repo, string) (*config.Resolution, error) {
		return nil, &config.ValidationError{File: ".github/settings/repo.yml", Problems: []yamlstrict.Problem{
			{Code: yamlstrict.CodeEnum, Line: 3, Path: "repository.visibility", Args: []string{secret, "public"}},
		}}
	}
	broken := func(context.Context, config.Repo, string) (*config.Resolution, error) {
		return nil, errors.New("settings store said: " + secret)
	}
	tests := []struct {
		name       string
		settings   func(context.Context, config.Repo, string) (*config.Resolution, error)
		req        *http.Request
		wantStatus int
		wantCode   string
		wantLogged bool
	}{
		{name: "validate body not JSON", req: apiRequest("/api/validate", "", "{"), wantStatus: http.StatusBadRequest, wantCode: "body_malformed"},
		{name: "check body not JSON", req: apiRequest("/api/check", "t", "not json"), wantStatus: http.StatusBadRequest, wantCode: "body_malformed"},
		{name: "reconcile without credential", req: apiRequest("/api/reconcile", "", `{"owner":"o","repo":"r"}`), wantStatus: http.StatusUnauthorized, wantCode: "unauthenticated"},
		{name: "reconcile without repository", req: apiRequest("/api/reconcile", "t", `{"owner":"o"}`), wantStatus: http.StatusBadRequest, wantCode: "repository_required"},
		{name: "check without repository", req: apiRequest("/api/check", "t", `{}`), wantStatus: http.StatusBadRequest, wantCode: "repository_required"},
		{name: "reconcile settings invalid", settings: invalid, req: apiRequest("/api/reconcile", "t", `{"owner":"o","repo":"r","dry_run":true}`), wantStatus: http.StatusInternalServerError, wantCode: "settings_invalid", wantLogged: true},
		{name: "check settings invalid", settings: invalid, req: apiRequest("/api/check", "t", `{"owner":"o","repo":"r"}`), wantStatus: http.StatusInternalServerError, wantCode: "settings_invalid", wantLogged: true},
		{name: "check settings unreadable", settings: broken, req: apiRequest("/api/check", "t", `{"owner":"o","repo":"r"}`), wantStatus: http.StatusInternalServerError, wantCode: "internal_error", wantLogged: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			s := apiServer(t, &logs, tt.settings)
			rr := httptest.NewRecorder()
			s.httpSrv.Handler.ServeHTTP(rr, tt.req)
			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rr.Code, tt.wantStatus, rr.Body.String())
			}
			body := decodeAPIError(t, rr)
			if body.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", body.Code, tt.wantCode)
			}
			if body.Help[catalog.English] == "" {
				t.Errorf("help = %v, want English text", body.Help)
			}
			if strings.Contains(rr.Body.String(), "ghs_leaky") {
				t.Errorf("the response carries the reason: %s", rr.Body.String())
			}
			if logged := strings.Contains(logs.String(), "ghs_leaky") && strings.Contains(logs.String(), body.TraceID); logged != tt.wantLogged {
				t.Errorf("reason and trace_id in the log = %v, want %v: %s", logged, tt.wantLogged, logs.String())
			}
		})
	}
}

// The refusals that depend on a workflow token: whose repository it names,
// which event minted it, on which ref, and whether GitHub confirms it.
func TestAPIErrors_OIDCRefusalsCarryTheirCode(t *testing.T) {
	fi := newFakeIssuer(t)
	tests := []struct {
		name           string
		repo           string
		claims         jwt.MapClaims
		metadataStatus int
		wantStatus     int
		wantCode       string
	}{
		{name: "another repository", repo: "other", wantStatus: http.StatusForbidden, wantCode: "repository_out_of_scope"},
		{name: "pull request event", repo: "app", claims: jwt.MapClaims{"event_name": "pull_request"}, wantStatus: http.StatusForbidden, wantCode: "apply_event_not_allowed"},
		{name: "feature branch", repo: "app", claims: jwt.MapClaims{"ref": "refs/heads/feature/unsafe"}, wantStatus: http.StatusForbidden, wantCode: "apply_ref_not_allowed"},
		{name: "metadata unavailable", repo: "app", metadataStatus: http.StatusNotFound, wantStatus: http.StatusBadGateway, wantCode: "repository_unverifiable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.metadataStatus != 0 {
					w.WriteHeader(tt.metadataStatus)
					return
				}
				_, _ = w.Write([]byte(`{"id":42,"owner":{"id":7},"default_branch":"main"}`))
			}))
			t.Cleanup(upstream.Close)
			rl := ghclient.NewRateLimiter(logger.Discard(), ghclient.Options{Concurrency: 2})
			t.Cleanup(rl.Stop)
			s := New(":0", Deps{
				Logger:     logger.Discard(),
				Client:     ghclient.New(ghclient.Config{APIURL: upstream.URL, Limiter: rl, Logger: logger.Discard()}),
				Reconciler: reconciler.New(logger.Discard()),
				OIDC:       fi.verifier(t),
				Settings: func(context.Context, config.Repo, string) (*config.Resolution, error) {
					return config.RepoOnly(nil), nil
				},
			})
			req := apiRequest("/api/reconcile", fi.tokenWithClaims(t, "acme", "app", tt.claims), `{"owner":"acme","repo":"`+tt.repo+`"}`)
			req.Header.Set("Accept-Language", "en, fr")
			rr := httptest.NewRecorder()
			s.httpSrv.Handler.ServeHTTP(rr, req)
			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rr.Code, tt.wantStatus, rr.Body.String())
			}
			body := decodeAPIError(t, rr)
			if body.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", body.Code, tt.wantCode)
			}
			if body.Help[catalog.English] == "" || body.Help[catalog.French] == "" {
				t.Errorf("help = %v, want English and French", body.Help)
			}
			if tt.wantCode == "repository_out_of_scope" {
				for lang, text := range body.Help {
					if !strings.Contains(text, "`acme/app`") {
						t.Errorf("help[%s] = %q, want it to name the credential's scope", lang, text)
					}
				}
			}
		})
	}
}

// help follows Accept-Language, falls back to the operator's default, and
// the response says which languages it holds and that they vary.
func TestAPIErrors_HelpFollowsAcceptLanguage(t *testing.T) {
	tests := []struct {
		name           string
		acceptLanguage string
		defaultLang    catalog.Language
		want           []catalog.Language
	}{
		{name: "no header and no default", want: []catalog.Language{catalog.English}},
		{name: "no header with a French default", defaultLang: catalog.French, want: []catalog.Language{catalog.French}},
		{name: "unsupported language", acceptLanguage: "de", want: []catalog.Language{catalog.English}},
		{name: "unsupported language with a French default", acceptLanguage: "de", defaultLang: catalog.French, want: []catalog.Language{catalog.French}},
		{name: "wildcard", acceptLanguage: "*", defaultLang: catalog.French, want: []catalog.Language{catalog.French}},
		{name: "French with a region", acceptLanguage: "fr-CA", want: []catalog.Language{catalog.French}},
		{name: "English over a French default", acceptLanguage: "en", defaultLang: catalog.French, want: []catalog.Language{catalog.English}},
		{name: "both at the same weight", acceptLanguage: "en, fr", want: []catalog.Language{catalog.English, catalog.French}},
		{name: "French preferred", acceptLanguage: "fr, en;q=0.9", want: []catalog.Language{catalog.French}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(":0", Deps{Logger: logger.Discard(), Language: tt.defaultLang})
			req := apiRequest("/api/validate", "", "{")
			if tt.acceptLanguage != "" {
				req.Header.Set("Accept-Language", tt.acceptLanguage)
			}
			rr := httptest.NewRecorder()
			s.httpSrv.Handler.ServeHTTP(rr, req)
			body := decodeAPIError(t, rr)
			if got := slices.Sorted(maps.Keys(body.Help)); !slices.Equal(got, tt.want) {
				t.Fatalf("help languages = %v, want %v", got, tt.want)
			}
			for _, lang := range tt.want {
				if want := lang.Text(catalog.HelpBodyMalformed); body.Help[lang] != want {
					t.Errorf("help[%s] = %q, want %q", lang, body.Help[lang], want)
				}
			}
			if got, want := rr.Header().Get("Content-Language"), catalog.ContentLanguage(tt.want); got != want {
				t.Errorf("Content-Language = %q, want %q", got, want)
			}
			if got := rr.Header().Get("Vary"); got != "Accept-Language" {
				t.Errorf("Vary = %q, want Accept-Language", got)
			}
		})
	}
}
