package server

import (
	"net/http"
)

// requireMetricsToken guards /metrics with d.MetricsToken, as github-sts
// guards its own: an empty token leaves the route open, and a set one
// admits only a request that sends it as a Bearer token. The comparison
// runs in constant time, so a scraper cannot learn the token byte by byte,
// and the token never reaches a log line or a response.
func requireMetricsToken(d Deps, next http.Handler) http.Handler {
	if d.MetricsToken == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !constantTimeEqual(bearerToken(r), d.MetricsToken) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="metrics"`)
			writeAPIError(w, r, d, errMetricsUnauthenticated, nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}
