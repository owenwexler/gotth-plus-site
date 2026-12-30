// Package app builds the full HTTP handler (routes plus global middleware) so that
// cmd/server and the integration tests run exactly the same wiring.
package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"github.com/owenwexler/gotth-plus-site/internal/assets"
	"github.com/owenwexler/gotth-plus-site/internal/config"
	"github.com/owenwexler/gotth-plus-site/internal/csrf"
	"github.com/owenwexler/gotth-plus-site/internal/factory"
	"github.com/owenwexler/gotth-plus-site/internal/handler"
	"github.com/owenwexler/gotth-plus-site/internal/middleware"
	"github.com/owenwexler/gotth-plus-site/internal/repository"
	"github.com/owenwexler/gotth-plus-site/internal/requestid"
)

// NewHandler registers every route and wraps them in the global middleware. It fails when the static files
// cannot be found.
func NewHandler(env config.Env, db *gorm.DB) (http.Handler, error) {
	mux, err := newMux(env, db)
	if err != nil {
		return nil, err
	}

	return buildHandler(env, mux), nil
}

// newMux wires the dependencies and registers every route. Register new routes here.
//
// Every route that serves a page or changes something goes through web, which adds and checks the CSRF
// token. Static files and the health check do not: they need no token, and a cookie would keep a CDN from
// caching them.
func newMux(env config.Env, db *gorm.DB) (*http.ServeMux, error) {
	files := assets.Options{Private: []string{"input.css"}} // Tailwind's source
	if env.IsProduction() {
		files.MaxAge = staticMaxAge
	}
	static, err := assets.New("static", files)
	if err != nil {
		return nil, err
	}
	web := csrf.Middleware(env.IsProduction())

	validate := validator.New()

	voteRepo := repository.NewVoteRepository(db)
	healthHandler := handler.NewHealthHandler(db)

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", static))
	mux.HandleFunc("GET /healthz", healthHandler.Check)
	// {$} matches "/" only, so unknown paths 404 instead of rendering the home page
	mux.Handle("GET /{$}", web(factory.RenderHome()))
	// everything else: a 404, but only after the CSRF check, as for a route that exists
	mux.Handle("/", web(http.NotFoundHandler()))

	mux.Handle("GET /docs", web(factory.RenderDocsIndex()))
	mux.Handle("GET /docs/{slug}", web(factory.RenderDoc(voteRepo)))
	mux.Handle("POST /docs/{slug}/vote", web(factory.Vote(voteRepo, validate)))

	mux.Handle("POST /try/command", web(factory.Command(validate)))

	return mux, nil
}

// staticMaxAge is how long browsers and a CDN use a static file without asking again. The names carry no
// version, so a deploy takes this long to reach everybody (or purge the CDN).
const staticMaxAge = time.Hour

// MaxBodyBytes caps every request body; raise it for routes that accept uploads.
const MaxBodyBytes = 1 << 20

// buildHandler wraps the mux in the global middleware. Outermost runs first, so cheap rejections
// (host, rate limit, cross-origin, body size) happen before any handler work. The CSRF check is per route
// (web in newMux), so files and health checks carry no cookie.
func buildHandler(env config.Env, mux http.Handler) http.Handler {
	// Limits are per client IP. Development is far looser so test suites and live reload don't trip them.
	limits := middleware.RateLimits{
		All:       middleware.Limit{Rate: 20, Burst: 60},
		Mutations: middleware.Limit{Rate: 5, Burst: 20},
		// a page asks for all of its files at once
		Static: middleware.Limit{Rate: 100, Burst: 300},
	}
	if !env.IsProduction() {
		limits = middleware.RateLimits{
			All:       middleware.Limit{Rate: 1000, Burst: 2000},
			Mutations: middleware.Limit{Rate: 500, Burst: 1000},
			Static:    middleware.Limit{Rate: 1000, Burst: 2000},
		}
	}

	// Rejects cross-origin browser requests using Sec-Fetch-Site/Origin (defence in depth next to the CSRF token).
	// Requests without those headers (curl, tests) pass; they are covered by the CSRF token check.
	crossOrigin := http.NewCrossOriginProtection()
	if !env.IsProduction() {
		// templ's live-reload proxy serves the app from another port
		for _, origin := range []string{"http://localhost:7331", "http://127.0.0.1:7331"} {
			if err := crossOrigin.AddTrustedOrigin(origin); err != nil {
				slog.Error("trusting dev origin", "origin", origin, "err", err)
			}
		}
	}

	handler := middleware.MaxBodyBytes(MaxBodyBytes)(mux)
	handler = crossOrigin.Handler(handler)
	handler = middleware.RateLimit(limits)(handler)
	// inside compression and the headers, so the 500 for a panic is an ordinary response
	handler = middleware.Recover(handler)
	handler = middleware.Compress(handler)
	// inside the security headers, so a refusal carries them too; probes call /healthz by address
	handler = middleware.AllowedHosts(env.AllowedHosts, "/healthz")(handler)
	handler = middleware.SecurityHeaders(env.IsProduction())(handler)
	handler = requestid.Middleware(handler)
	// outermost, so the request ID, logs and the rate limit all see the real client address
	handler = middleware.TrustedProxy(env.TrustedProxies)(handler)

	return handler
}
