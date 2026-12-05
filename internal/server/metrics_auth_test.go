package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

const testMetricsToken = "s3cret-metrics-token"

// metricsServer serves /metrics from a registry holding one counter, so a
// response that carries the series is recognisable, and writes its log to
// logs.
func metricsServer(t *testing.T, token string, logs *bytes.Buffer) *Server {
	t.Helper()
	registry := prometheus.NewRegistry()
	scrapes := prometheus.NewCounter(prometheus.CounterOpts{Name: "test_scrapes_total", Help: "Test series."})
	registry.MustRegister(scrapes)
	scrapes.Inc()
	return New(":0", Deps{
		Logger:       slog.New(slog.NewTextHandler(logs, nil)),
		Registry:     registry,
		MetricsToken: token,
	})
}

func getWithAuthorization(s *Server, path, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rr := httptest.NewRecorder()
	s.httpSrv.Handler.ServeHTTP(rr, req)
	return rr
}

// With METRICS_AUTH_TOKEN set, /metrics admits only that token sent as a
// Bearer token, and refuses everything else with a Bearer challenge and the
// ADR 0003 error body.
func TestMetrics_TokenSetAdmitsOnlyTheBearerToken(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
		want          int
	}{
		{name: "the token", authorization: "Bearer " + testMetricsToken, want: http.StatusOK},
		{name: "lower case scheme", authorization: "bearer " + testMetricsToken, want: http.StatusOK},
		{name: "no header", want: http.StatusUnauthorized},
		{name: "wrong token", authorization: "Bearer wrong-metrics-token!", want: http.StatusUnauthorized},
		{name: "token of another length", authorization: "Bearer " + testMetricsToken + "x", want: http.StatusUnauthorized},
		{name: "token prefix", authorization: "Bearer " + testMetricsToken[:5], want: http.StatusUnauthorized},
		{name: "another scheme", authorization: "Basic " + testMetricsToken, want: http.StatusUnauthorized},
		{name: "scheme without a token", authorization: "Bearer", want: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			s := metricsServer(t, testMetricsToken, &logs)
			rr := getWithAuthorization(s, "/metrics", tt.authorization)
			if rr.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rr.Code, tt.want, rr.Body.String())
			}
			if tt.want == http.StatusOK {
				if !strings.Contains(rr.Body.String(), "test_scrapes_total 1") {
					t.Fatalf("the response carries no series: %s", rr.Body.String())
				}
				return
			}
			if got := rr.Header().Get("WWW-Authenticate"); got != `Bearer realm="metrics"` {
				t.Errorf("WWW-Authenticate = %q, want a Bearer challenge", got)
			}
			body := decodeAPIError(t, rr)
			if body.Code != "metrics_unauthenticated" || body.Help["en"] == "" {
				t.Errorf("body = %+v, want code metrics_unauthenticated with help", body)
			}
			if strings.Contains(rr.Body.String(), "test_scrapes_total") {
				t.Errorf("a refused request got the series: %s", rr.Body.String())
			}
		})
	}
}

// The token never reaches a response or a log line, whether the request
// sent it, sent another, or sent none.
func TestMetrics_TokenNeverLeaves(t *testing.T) {
	var logs bytes.Buffer
	s := metricsServer(t, testMetricsToken, &logs)
	for _, authorization := range []string{"", "Bearer wrong", "Bearer " + testMetricsToken} {
		rr := getWithAuthorization(s, "/metrics", authorization)
		if strings.Contains(rr.Body.String(), testMetricsToken) {
			t.Errorf("Authorization %q: the response carries the token", authorization)
		}
		for name, values := range rr.Header() {
			if strings.Contains(strings.Join(values, " "), testMetricsToken) {
				t.Errorf("Authorization %q: header %s carries the token", authorization, name)
			}
		}
	}
	if strings.Contains(logs.String(), testMetricsToken) {
		t.Fatalf("the log carries the token: %s", logs.String())
	}
}

// Without METRICS_AUTH_TOKEN, /metrics answers as it did before, and the
// health routes stay open whether a token is set or not.
func TestMetrics_UnsetTokenAndHealthRoutesStayOpen(t *testing.T) {
	tests := []struct {
		name  string
		token string
		path  string
	}{
		{name: "metrics without a token", path: "/metrics"},
		{name: "healthz with a token", token: testMetricsToken, path: "/healthz"},
		{name: "readyz with a token", token: testMetricsToken, path: "/readyz"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			s := metricsServer(t, tt.token, &logs)
			if rr := getWithAuthorization(s, tt.path, ""); rr.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
		})
	}
}
