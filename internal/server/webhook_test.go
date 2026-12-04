package server

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // only to prove an HMAC-SHA1 signature is refused
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/logger"
	"github.com/depthmark/go-ghkit/webhook"
)

// testWebhookSecret signs the deliveries tests send; testNextSecret is the
// secret a rotation brings in.
var (
	testWebhookSecret = []byte("current-secret")
	testNextSecret    = []byte("next-secret")
)

// testVerifier is the verifier main builds, with both secrets set.
func testVerifier(t *testing.T) *webhook.Verifier {
	t.Helper()
	v, err := webhook.NewVerifier(MaxWebhookBody, testWebhookSecret, testNextSecret)
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}
	return v
}

// newWebhookRequest builds a delivery as GitHub sends it, signed with
// HMAC-SHA256 over body under secret.
func newWebhookRequest(event, body string, secret []byte) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Event", event)
	req.Header.Set("X-GitHub-Delivery", "72d3162e-cc78-11e3-81ab-4c9367dc0958")
	req.Header.Set("X-Hub-Signature-256", "sha256="+hexMAC(sha256.New, secret, body))
	return req
}

func hexMAC(h func() hash.Hash, secret []byte, body string) string {
	mac := hmac.New(h, secret)
	mac.Write([]byte(body))
	return hex.EncodeToString(mac.Sum(nil))
}

// A push off the default branch is answered without loading settings, so
// it shows a delivery got through without needing a GitHub stub.
const skippedPush = `{"ref":"refs/heads/feature","repository":{"owner":{"login":"o"},"name":"r","default_branch":"main"}}`

func TestWebhook_AcceptsTheCurrentAndTheNextSecret(t *testing.T) {
	tests := []struct {
		name   string
		secret []byte
	}{
		{name: "current secret", secret: testWebhookSecret},
		{name: "next secret", secret: testNextSecret},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(":0", Deps{Logger: logger.Discard(), WebhookVerifier: testVerifier(t)})
			rr := httptest.NewRecorder()
			s.httpSrv.Handler.ServeHTTP(rr, newWebhookRequest("push", skippedPush, tt.secret))
			if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"skipped"`) {
				t.Fatalf("got %d %s, want 200 and a skipped push", rr.Code, rr.Body.String())
			}
		})
	}
}

// Each refusal answers JSON with a stable code and the trace ID, and the
// delivery never reaches the settings loader.
func TestWebhook_Refused(t *testing.T) {
	oversize := `{"pad":"` + strings.Repeat("a", MaxWebhookBody) + `"}`
	tests := []struct {
		name       string
		verifier   bool
		request    func() *http.Request
		wantStatus int
		wantCode   string
	}{
		{
			name: "wrong secret", verifier: true, wantStatus: http.StatusUnauthorized, wantCode: "signature_invalid",
			request: func() *http.Request { return newWebhookRequest("push", skippedPush, []byte("wrong")) },
		},
		{
			name: "HMAC-SHA1 signature", verifier: true, wantStatus: http.StatusUnauthorized, wantCode: "signature_invalid",
			request: func() *http.Request {
				req := newWebhookRequest("push", skippedPush, testWebhookSecret)
				req.Header.Set("X-Hub-Signature-256", "sha1="+hexMAC(sha1.New, testWebhookSecret, skippedPush))
				return req
			},
		},
		{
			name: "SHA-1 header alone", verifier: true, wantStatus: http.StatusUnauthorized, wantCode: "signature_invalid",
			request: func() *http.Request {
				req := newWebhookRequest("push", skippedPush, testWebhookSecret)
				req.Header.Del("X-Hub-Signature-256")
				req.Header.Set("X-Hub-Signature", "sha1="+hexMAC(sha1.New, testWebhookSecret, skippedPush))
				return req
			},
		},
		{
			name: "body over 5 MiB", verifier: true, wantStatus: http.StatusRequestEntityTooLarge, wantCode: "body_too_large",
			request: func() *http.Request { return newWebhookRequest("push", oversize, testWebhookSecret) },
		},
		{
			name: "form-encoded body", verifier: true, wantStatus: http.StatusUnsupportedMediaType, wantCode: "content_type_unsupported",
			request: func() *http.Request {
				req := newWebhookRequest("push", skippedPush, testWebhookSecret)
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				return req
			},
		},
		{
			name: "no verifier, even signed", verifier: false, wantStatus: http.StatusUnauthorized, wantCode: "webhook_unconfigured",
			request: func() *http.Request { return newWebhookRequest("push", skippedPush, testWebhookSecret) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Deps{
				Logger:               logger.Discard(),
				AllowUnauthenticated: true, // must not open /webhook
				Settings: func(context.Context, config.Repo, string) (*config.Resolution, error) {
					t.Error("a refused delivery reached the settings loader")
					return nil, errors.New("unreachable")
				},
			}
			if tt.verifier {
				d.WebhookVerifier = testVerifier(t)
			}
			rr := httptest.NewRecorder()
			New(":0", d).httpSrv.Handler.ServeHTTP(rr, tt.request())

			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rr.Code, tt.wantStatus, rr.Body.String())
			}
			body := decodeErrorBody(t, rr)
			if body["code"] != tt.wantCode {
				t.Fatalf("code = %q, want %q", body["code"], tt.wantCode)
			}
			if body["trace_id"] == "" || body["trace_id"] != rr.Header().Get("X-Request-ID") {
				t.Fatalf("trace_id = %q, want the request's %q", body["trace_id"], rr.Header().Get("X-Request-ID"))
			}
		})
	}
}

// A reconcile that fails answers 500 with a generic body; only the log
// holds the reason, under the same trace ID.
func TestWebhook_FailureKeepsTheReasonInTheLog(t *testing.T) {
	const reason = "settings store said: token ghs_leaky"
	var logs bytes.Buffer
	s := New(":0", Deps{
		Logger:          slog.New(slog.NewTextHandler(&logs, nil)),
		WebhookVerifier: testVerifier(t),
		Settings: func(context.Context, config.Repo, string) (*config.Resolution, error) {
			return nil, errors.New(reason)
		},
	})
	push := `{"ref":"refs/heads/main","repository":{"owner":{"login":"o"},"name":"r","default_branch":"main"}}`
	rr := httptest.NewRecorder()
	s.httpSrv.Handler.ServeHTTP(rr, newWebhookRequest("push", push, testWebhookSecret))

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
	if strings.Contains(rr.Body.String(), "ghs_leaky") {
		t.Fatalf("the response carries the reason: %s", rr.Body.String())
	}
	body := decodeErrorBody(t, rr)
	if body["code"] != "internal_error" {
		t.Fatalf("code = %q, want internal_error", body["code"])
	}
	if !strings.Contains(logs.String(), "ghs_leaky") || !strings.Contains(logs.String(), body["trace_id"]) {
		t.Fatalf("the log should hold the reason and trace_id %q: %s", body["trace_id"], logs.String())
	}
}

func TestWebhook_PingAnswered(t *testing.T) {
	s := New(":0", Deps{Logger: logger.Discard(), WebhookVerifier: testVerifier(t)})
	rr := httptest.NewRecorder()
	s.httpSrv.Handler.ServeHTTP(rr, newWebhookRequest("ping", `{"zen":"Keep it logically awesome."}`, testWebhookSecret))
	if rr.Code != http.StatusOK {
		t.Fatalf("ping status = %d, want 200", rr.Code)
	}
}

func decodeErrorBody(t *testing.T, rr *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding %q: %v", rr.Body.String(), err)
	}
	return body
}
