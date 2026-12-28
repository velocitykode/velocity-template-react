package main

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"time"

	velocity "go.vel.build/velocity"
	"go.vel.build/velocity/auth"
	"go.vel.build/velocity/hash"
	"go.vel.build/velocity/page"
	"go.vel.build/velocity/ratelimit"
	"go.vel.build/velocity/web"

	"example.com/velocity-app/internal/account"
	"example.com/velocity-app/internal/users"
	"example.com/velocity-app/resources"
)

// routes builds the page engine and the handlers, and adds the routes to
// app.Web.
func routes(cfg Config, app *velocity.App) error {
	// The pages need a database, sessions and a rate limit store.
	switch {
	case app.DB == nil:
		return errors.New("app: set DB_URL, such as sqlite://database/app.db")
	case app.Sessions == nil:
		return errors.New("app: set SESSION_DRIVER, such as file")
	case app.RateLimits == nil:
		return errors.New("app: set RATELIMIT_DRIVER, such as memory")
	}

	// Build the page engine on the root page and the frontend build.
	pc := page.Config{Root: resources.Root, AssetsURL: "/build", Shared: page.Props{"app": cfg.Name}}
	if cfg.AssetsManifest != "" {
		pc.Manifest, pc.Entry = cfg.AssetsManifest, "resources/js/app.tsx"
	}

	// Build the users store and the per-client sign in limit; failures per
	// email are counted in the cache.
	hasher, err := hash.New(hash.DefaultConfig())
	if err != nil {
		return err
	}

	store := users.New(app.DB, hasher)
	perClient, err := ratelimit.New(ratelimit.Config{Name: "login", Rate: 10, Per: time.Minute, Burst: 10}, app.RateLimits)
	if err != nil {
		return err
	}

	// Build the pages, with the props every page gets.
	var h *account.Handlers
	pc.PerRequest = func(r *http.Request) (page.Props, error) { return h.Props(r) }
	pages, err := page.New(pc)
	if err != nil {
		return err
	}

	h = account.New(pages, store, app.Cache.Space("login-failures"))

	// Serve the built frontend files, the icon and the first paint's theme.
	app.Web.Handle("GET /build/{file...}", builtFile(os.DirFS("public/build")))
	app.Web.Handle("GET /favicon.svg", favicon)
	app.Web.Handle("GET /theme.css", themeCSS)

	// A failed page shows the Error page, and so does a path no route has.
	site := app.Web.Group("/", pages.Middleware, errorPages(pages))
	site.Handle("GET /", notFound)

	// The pages run with the session and the signed-in user; a session that was
	// signed out has none, on every route of this group.
	g := site.Group("/", app.Sessions.Middleware, auth.Middleware(account.Driver(store)))
	throttle := web.Limit(perClient, ratelimit.ClientIP)
	g.Handle("GET /{$}", h.Home)
	g.Handle("GET /login", h.LoginPage)
	g.Handle("POST /login", h.Login, throttle)
	g.Handle("GET /register", h.RegisterPage)
	g.Handle("POST /register", h.Register, throttle)
	g.Handle("POST /logout", h.Logout)
	g.Handle("GET /dashboard", h.Dashboard, auth.RequireLogin("/login"))

	return nil
}

// builtFile serves a file of the frontend build from fsys: a regular file
// only, never a folder listing or the build's own meta.json.
func builtFile(fsys fs.FS) web.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		// Refuse the metafile, and any name that is not a regular file.
		name := r.PathValue("file")
		info, err := fs.Stat(fsys, name)
		if name == "meta.json" || err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return nil
		}

		http.ServeFileFS(w, r, fsys, name)

		return nil
	}
}
