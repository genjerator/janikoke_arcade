// Package middleware provides small, composable net/http middleware: request
// logging, panic recovery and baseline security headers.
package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// Chain applies middleware in order, so Chain(h, a, b) runs a(b(h)).
func Chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wrote {
		r.status = code
		r.wrote = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wrote {
		r.status = http.StatusOK
		r.wrote = true
	}
	return r.ResponseWriter.Write(b)
}

// Logger logs each request's method, path, status and duration.
func Logger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration", time.Since(start).String(),
			)
		})
	}
}

// Recoverer converts panics into a 500 response instead of crashing the server.
func Recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("panic recovered", "error", rec, "stack", string(debug.Stack()))
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders sets conservative baseline security headers. The CSP permits
// only same-origin resources (htmx and app.js are vendored locally); inline
// styles are allowed because a few decorative elements use style attributes.
//
// When analytics is true, the CSP is widened by exactly the origins Google
// Analytics 4 needs — the gtag.js loader on googletagmanager.com and the
// collect beacons on *.google-analytics.com / *.analytics.google.com — and no
// more. No 'unsafe-inline' for scripts: GA is initialised from app.js.
func SecurityHeaders(analytics bool) func(http.Handler) http.Handler {
	script := "script-src 'self'"
	img := "img-src 'self' data:"
	connect := "connect-src 'self'"
	if analytics {
		script += " https://www.googletagmanager.com"
		img += " https://www.googletagmanager.com https://*.google-analytics.com"
		connect += " https://www.googletagmanager.com https://*.google-analytics.com https://*.analytics.google.com"
	}
	csp := "default-src 'self'; " + img + "; style-src 'self' 'unsafe-inline'; " +
		script + "; " + connect + "; font-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Content-Security-Policy", csp)
			next.ServeHTTP(w, r)
		})
	}
}
