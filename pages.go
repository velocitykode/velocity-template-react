package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.vel.build/velocity/page"
	"go.vel.build/velocity/problem"
	"go.vel.build/velocity/web"
)

// errNotFound is the error for a page no route serves.
var errNotFound = problem.New(problem.NotFound, "app: no such page")

// notFound fails a page no route serves, so it renders the Error page.
func notFound(http.ResponseWriter, *http.Request) error { return errNotFound }

// favicon serves the site icon.
func favicon(w http.ResponseWriter, r *http.Request) error {
	http.ServeFile(w, r, "public/favicon.svg")

	return nil
}

// The page background until the scripts run, by theme; app.css has the same
// colours. The scripts set color-scheme on html, which ends these rules.
const (
	bootLight = `html:not([style*="color-scheme"]) { background-color: #faf7f0; color-scheme: light; }`
	bootDark  = `html:not([style*="color-scheme"]) { background-color: #0a0a0a; color-scheme: dark; }`
)

// themeCSS serves the first paint's background in the theme the appearance
// cookie names, or the system's, so a page never flashes the other one.
func themeCSS(w http.ResponseWriter, r *http.Request) error {
	// Take the theme the toggle saved.
	css := bootLight + "\n@media (prefers-color-scheme: dark) { " + bootDark + " }"
	if c, err := r.Cookie("appearance"); err == nil {
		switch c.Value {
		case "light":
			css = bootLight
		case "dark":
			css = bootDark
		}
	}

	// Never keep it: the next page may be in the other theme.
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, err := io.WriteString(w, css+"\n")

	return err
}

// errorPages returns middleware that answers a browser's failed request with
// the Error page. The error still goes on to the router, which logs it; any
// other client gets the router's JSON.
func errorPages(pages *page.Engine) web.Middleware {
	return func(next web.Handler) web.Handler {
		return func(w http.ResponseWriter, r *http.Request) (err error) {
			sw := &startWriter{ResponseWriter: w}

			// Show a panic as a 500, then let the router log it.
			defer func() {
				if p := recover(); p != nil {
					if p != http.ErrAbortHandler {
						_ = showError(sw, r, pages, http.StatusInternalServerError)
					}

					panic(p)
				}
			}()

			// Leave a success, and an error whose client is gone, alone.
			err = next(sw, r)
			if err == nil || errors.Is(err, context.Canceled) {
				return err
			}

			return errors.Join(err, showError(sw, r, pages, statusOf(err)))
		}
	}
}

// showError renders the Error page with status, unless the answer has
// started or the client does not read HTML.
func showError(w *startWriter, r *http.Request, pages *page.Engine, status int) error {
	if w.started || !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return nil
	}

	w.Header().Set("Cache-Control", "no-store")

	return pages.RenderStatus(w, r, status, "Error", page.Props{"status": status, "message": http.StatusText(status)})
}

// statusOf returns the status the router answers err with.
func statusOf(err error) int {
	if errors.Is(err, context.DeadlineExceeded) {
		return http.StatusGatewayTimeout
	}

	if c, ok := errors.AsType[*problem.Class](err); ok {
		return c.Status()
	}

	return http.StatusInternalServerError
}

// startWriter is a ResponseWriter that knows whether the answer has started.
type startWriter struct {
	http.ResponseWriter
	started bool
}

// WriteHeader writes the status and marks the answer started.
func (w *startWriter) WriteHeader(status int) {
	w.started = true
	w.ResponseWriter.WriteHeader(status)
}

// Write writes b and marks the answer started.
func (w *startWriter) Write(b []byte) (int, error) {
	w.started = true

	return w.ResponseWriter.Write(b)
}

// Unwrap returns the writer under w, for http.ResponseController.
func (w *startWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
