package server

import (
	"log/slog"
	"net/http"

	"github.com/Depthmark/repositories-settings/internal/catalog"
)

// apiError is how an /api route refuses or fails a request: its status, the
// stable code a caller branches on, and the catalog entry that tells the
// caller what to do about it (http/5, ADR 0003).
type apiError struct {
	status int
	code   string
	help   catalog.Key
}

// The /api errors. A code never changes once released: callers branch on it.
var (
	errBodyMalformed          = apiError{http.StatusBadRequest, "body_malformed", catalog.HelpBodyMalformed}
	errRepositoryRequired     = apiError{http.StatusBadRequest, "repository_required", catalog.HelpRepositoryRequired}
	errUnauthenticated        = apiError{http.StatusUnauthorized, "unauthenticated", catalog.HelpUnauthenticated}
	errRepositoryOutOfScope   = apiError{http.StatusForbidden, "repository_out_of_scope", catalog.HelpRepositoryOutOfScope}
	errApplyEventNotAllowed   = apiError{http.StatusForbidden, "apply_event_not_allowed", catalog.HelpApplyEventNotAllowed}
	errApplyRefNotAllowed     = apiError{http.StatusForbidden, "apply_ref_not_allowed", catalog.HelpApplyRefNotAllowed}
	errRepositoryUnverifiable = apiError{http.StatusBadGateway, "repository_unverifiable", catalog.HelpRepositoryUnverifiable}
	errSettingsInvalid        = apiError{http.StatusInternalServerError, "settings_invalid", catalog.HelpSettingsInvalid}
	errInternal               = apiError{http.StatusInternalServerError, "internal_error", catalog.HelpInternalError}
	errMetricsUnauthenticated = apiError{http.StatusUnauthorized, "metrics_unauthenticated", catalog.HelpMetricsUnauthenticated}
)

// apiErrorResponse is the body of every /api error. Help holds one text per
// language the request picked, such as {"en": "...", "fr": "..."}.
type apiErrorResponse struct {
	Error   string                      `json:"error"`
	Code    string                      `json:"code"`
	TraceID string                      `json:"trace_id"`
	Help    map[catalog.Language]string `json:"help"`
}

// writeAPIError answers e as JSON, with help in the languages the request's
// Accept-Language picks, or in the operator's default language when it picks
// none the catalog carries. cause, the reason, goes to the log only, because
// the body would hand internal detail to the caller (http/5); a nil cause
// logs nothing, for refusals their caller already logs. args fill in the
// help text.
func writeAPIError(w http.ResponseWriter, r *http.Request, d Deps, e apiError, cause error, args ...any) {
	traceID := TraceIDFromContext(r.Context())
	if cause != nil && d.Logger != nil {
		level := slog.LevelWarn
		if e.status >= http.StatusInternalServerError {
			level = slog.LevelError
		}
		d.Logger.Log(r.Context(), level, "api request not handled",
			"status", e.status, "code", e.code, "trace_id", traceID, "error", cause)
	}
	langs := catalog.Negotiate(r.Header.Get("Accept-Language"), d.Language)
	w.Header().Set("Content-Language", catalog.ContentLanguage(langs))
	w.Header().Add("Vary", "Accept-Language")
	writeJSON(w, e.status, apiErrorResponse{
		Error:   http.StatusText(e.status),
		Code:    e.code,
		TraceID: traceID,
		Help:    catalog.Texts(e.help, langs, args...),
	})
}

// settingsError names a settings load that failed: the repository's own
// files, which the caller can fix, or the service.
func settingsError(err error) apiError {
	if isConfigError(err) {
		return errSettingsInvalid
	}
	return errInternal
}
