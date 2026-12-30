package docs

// groups is the whole documentation, in navigation order. Facts come from the GOTTH+ template
// (github.com/owenwexler/gotth-plus) and the project generator (github.com/owenwexler/create-gotth-plus-app).
var groups = []Group{
	{
		Title: "Get started",
		Docs: []Doc{
			{
				Slug:    "getting-started",
				Title:   "Getting started",
				Summary: "Create a GOTTH+ project, run it locally and make your first change.",
				Sections: []Section{
					{Title: "What you need", Blocks: []Block{
						UL(
							"Go 1.27.5 or newer (the template's go.mod sets the version).",
							"templ, at the same version as the template's go.mod. Install it with go install github.com/a-h/templ/cmd/templ@<version>.",
							"The Tailwind CSS v4 standalone CLI on your PATH as tailwindcss. No Node and no npm are needed.",
							"git, curl and make. Optional: air, for live reload instead of templ's proxy.",
						),
						P("create-gotth-plus-app checks these tools before it writes anything. A missing or wrong version is a warning with install steps, and the project is still created."),
					}},
					{Title: "Create a project", Blocks: []Block{
						P("The generator asks for anything you don't pass as a flag, shows a summary, and writes nothing if you cancel."),
						Code("go run github.com/owenwexler/create-gotth-plus-app@latest my-app\ncd my-app"),
						P("It then runs make setup for you: Go modules, the JavaScript libraries, Chromium and Firefox for the browser tests, and a first build. Pass --setup=false to skip that."),
					}},
					{Title: "Run it", Blocks: []Block{
						Code("make dev    # live reload, open http://localhost:7331\nmake run    # no live reload, on the Port in .env (3000 by default)"),
						P("make dev runs the Tailwind watcher and templ's watcher, which starts the server and reloads the browser. make help lists every target."),
					}},
					{Title: "Make your first change", Blocks: []Block{
						P("The splash page is internal/view/pages.templ. Edit it, save, and the browser reloads. Components live beside it in internal/view, and Tailwind picks up any class you write there, as long as it is a complete literal string."),
						P("When you're ready for your own data, read Data: SQLite, Postgres or MySQL, and remove the example pieces the README lists under \"Removing the example app\"."),
					}},
					{Title: "Official sites and documentation", Blocks: []Block{
						P("These docs cover how GOTTH+ uses each part of the stack. For everything else, go to the source:"),
						Links(
							Link{"Go", "https://go.dev/", "the language, downloads and the standard library"},
							Link{"Go documentation", "https://go.dev/doc/", "the tour, Effective Go, the language spec and tutorials"},
							Link{"templ", "https://templ.guide/", "the templ guide: syntax, components and the CLI"},
							Link{"htmx", "https://htmx.org/", "the htmx home page, essays and examples"},
							Link{"htmx documentation", "https://htmx.org/docs/", "attributes, events, configuration and the reference"},
							Link{"htmx preload extension", "https://htmx.org/extensions/preload/", "preloading links and fragments on mousedown or hover"},
							Link{"hx-optimistic", "https://github.com/lorenseanstewart/hx-optimistic", "the optimistic-update extension: its README documents the data-optimistic config"},
							Link{"Alpine.js", "https://alpinejs.dev/", "directives, magics and the global store"},
							Link{"Alpine.js CSP build", "https://alpinejs.dev/advanced/csp", "the build GOTTH+ uses, and what it can't evaluate"},
							Link{"Tailwind CSS", "https://tailwindcss.com/", "the Tailwind home page and the full class reference"},
							Link{"Tailwind CSS standalone CLI", "https://tailwindcss.com/blog/standalone-cli", "the single binary GOTTH+ uses instead of Node and npm"},
							Link{"Tailwind CSS: styling with utility classes", "https://tailwindcss.com/docs/styling-with-utility-classes", "the core concepts: utilities, variants such as hover: and data-*, and theme values"},
							Link{"GORM", "https://gorm.io/", "the Go ORM GOTTH+ uses for every database"},
							Link{"GORM documentation", "https://gorm.io/docs/", "models, queries, associations, migrations and the database drivers"},
							Link{"SQLite", "https://www.sqlite.org/", "the default database: a single file, no server"},
							Link{"SQLite documentation", "https://www.sqlite.org/docs.html", "SQL syntax, pragmas such as WAL mode, and limits"},
							Link{"PostgreSQL", "https://www.postgresql.org/", "the Postgres project, downloads and news"},
							Link{"PostgreSQL documentation", "https://www.postgresql.org/docs/", "the manual for every supported version"},
							Link{"MySQL", "https://www.mysql.com/", "the MySQL home page and downloads"},
							Link{"MySQL documentation", "https://dev.mysql.com/doc/", "the reference manual and connector guides"},
							Link{"Redis", "https://redis.io/", "the Redis home page and downloads"},
							Link{"Redis documentation", "https://redis.io/docs/latest/", "commands, data types, ACLs and TLS"},
							Link{"Memcached", "https://memcached.org/", "the Memcached home page and downloads"},
							Link{"Memcached documentation", "https://docs.memcached.org/", "configuration, the protocol and running it safely"},
							Link{"go-redis", "https://redis.uptrace.dev/", "the Redis client a --cache=redis project uses (github.com/redis/go-redis/v9)"},
							Link{"gomemcache", "https://github.com/bradfitz/gomemcache", "the Memcached client a --cache=memcached project uses (github.com/bradfitz/gomemcache)"},
						),
					}},
				},
			},
			{
				Slug:    "cli",
				Title:   "The project generator",
				Summary: "What create-gotth-plus-app asks, what it writes, and every flag it accepts.",
				Sections: []Section{
					{Title: "How it works", Blocks: []Block{
						P("The gotth-plus template is embedded in the create-gotth-plus-app binary, so the generator works offline and each version of the CLI always writes the same project. Database, sign-in and cache choices add or replace files from fixed variants, and the dependency files come from pre-computed go.mod and go.sum sets, so a new project is tidy without network access."),
						P("Every edit to the template text must match exactly once. When the template changes in a way the generator doesn't expect, generation fails and the tests say which edit broke, instead of quietly writing a wrong project."),
					}},
					{Title: "Flags", Blocks: []Block{
						Table([]string{"Flag", "Default", "What it does"},
							[]string{"[name]", "asked", "Project directory. . writes into the current directory."},
							[]string{"--module", "github.com/<user>/<name>", "Go module path."},
							[]string{"--port", "3000", "Development port, written to .env."},
							[]string{"--auth", "none", "none, supabase, oidc or builtin (advanced, experimental). All but none use the app's own server-side sessions. See Sign-in."},
							[]string{"--oidc-preset", "other", "With --auth=oidc: workos, logto, kinde, auth0, zitadel, keycloak or other."},
							[]string{"--auth-methods", "password", "With --auth=builtin: any of password, google, github, apple."},
							[]string{"--db", "sqlite", "sqlite, postgres or mysql. Postgres and MySQL need a server; the tests create a throwaway database on it."},
							[]string{"--sqlite-driver", "purego", "purego (no C compiler, CGO_ENABLED=0 works) or cgo."},
							[]string{"--cache", "none", "Server-side cache: none, redis (Redis or Redis-compatible: Valkey, KeyDB, Dragonfly, managed Redis) or memcached (Memcached or Memcached-compatible). See Server-side cache."},
							[]string{"--e2e", "true", "Playwright browser tests. --e2e=false removes them."},
							[]string{"--live-reload", "templ", "templ (its proxy) or air. Both reload the browser on port 7331."},
							[]string{"--docker", "true", "Production Dockerfile (distroless, non-root) and .dockerignore."},
							[]string{"--ci", "true", "GitHub Actions workflow."},
							[]string{"--js", "true", "Download and commit htmx, its preload extension, Alpine (CSP) and hx-optimistic, with their SHA-384 hashes."},
							[]string{"--axe", "true", "Download axe-core (sha512-verified) for the accessibility test."},
							[]string{"--git", "true", "git init and a first commit."},
							[]string{"--setup", "true", "Run make setup."},
							[]string{"--yes, -y", "", "Ask nothing: flags, then defaults. For scripts and AI agents."},
							[]string{"--force", "", "Write into a directory that is not empty."},
						),
					}},
					{Title: "Sign-in", Blocks: []Block{
						P("The default is no sign-in, which suits learning and prototypes. For production the generator recommends a hosted service: Supabase Auth (--auth=supabase, which moves the database to Postgres) or any OpenID Connect provider (--auth=oidc). The built-in option (--auth=builtin) is labelled experimental and only for advanced use, and the generated SECURITY.md says so. Sign-in covers what each option sets up."),
					}},
					{Title: "Live reload", Blocks: []Block{
						P("make dev reloads the browser at http://localhost:7331 after every change, and runs the Tailwind watcher beside the reloader. --live-reload picks the reloader."),
						UL(
							"templ (the default): templ's own watcher regenerates the views, rebuilds and restarts the server, and its proxy reloads the browser. Nothing else to install.",
							"air: air rebuilds on every .go or .templ change, running templ generate first so the build never uses stale generated files, and its proxy reloads the browser on the same port. Install it with go install github.com/air-verse/air@latest. Its settings are in air.toml.",
						),
					}},
					{Title: "Browser tests", Blocks: []Block{
						P("--e2e (on by default) keeps the Playwright-Go browser tests, and make setup downloads the Chromium and Firefox they drive. In CI they also run in WebKit; Testing explains how to choose the browsers. Besides the example app, they check things any app needs: visible focus rings, accessible toasts, no third-party requests, no sideways scrolling on a phone, and pages that load without JavaScript."),
						P("--axe (on by default with --e2e) downloads axe-core from the npm registry, checked against its sha512 hash, for an accessibility scan. Without it, that scan is skipped."),
						P("--e2e=false removes the browser tests, their make targets and the browser downloads, so make test needs no browser. Nothing then catches a CDN script or font sneaking past the Content-Security-Policy, so the README suggests adding the generic checks back from the gotth-plus repository before production."),
					}},
					{Title: "JavaScript libraries", Blocks: []Block{
						P("htmx, its preload extension, Alpine's CSP build and hx-optimistic are plain files in static/js, downloaded by make js. --js (on by default) downloads them during setup, records each version and SHA-384 hash in the README, and commits them, so production serves copies you have pinned and reviewed. A download is refused when its version is listed in js-checksums.txt with another hash."),
						P("With --js=false, the files are git-ignored and downloaded later with make js. Commit them before you deploy: the Dockerfile refuses to build without them, and a production build must never download them, because make js fetches the latest versions."),
					}},
					{Title: "Docker and CI", Blocks: []Block{
						P("--docker (on by default) adds a Dockerfile, a .dockerignore and make docker. The image builds the CSS with a pinned, checksum-verified Tailwind CLI and builds the server, then copies both into a distroless image that runs as a non-root user with GoEnv=production on port 8080, listening on every interface. Pass AllowedHosts, the hostnames the app is served on, when you run it. On SQLite, the database file lives on a volume at /data. On Postgres and MySQL, pass DatabaseURL at runtime from the platform's secret store: it is never baked into the image. The CGO SQLite driver needs glibc, so that one choice uses a slightly larger distroless base."),
						P("--ci (on by default) adds a GitHub Actions workflow, with actions pinned by commit. It runs go mod verify, checks that templ generate, templ fmt and gofmt change nothing, then runs make vet, make test (with the browser tests in Chromium, Firefox and WebKit) and make vuln. On Postgres or MySQL it starts a database server for the tests. With --docker, it also checks that the production image builds."),
					}},
					{Title: "Git and setup", Blocks: []Block{
						UL(
							"--git (on by default) runs git init and makes a first commit, so the project starts from a clean, committed state.",
							"--setup (on by default) runs make setup: the Go modules, the JavaScript libraries, Chromium and Firefox for the browser tests, and a first build. With --setup=false, run make setup yourself.",
							"--yes asks nothing: flags first, then defaults. With --yes, the project name is required.",
						),
					}},
				},
			},
			{
				Slug:    "project-structure",
				Title:   "Project structure",
				Summary: "Where each part of a GOTTH+ project lives, and what it is for.",
				Sections: []Section{
					{Title: "Layout", Blocks: []Block{
						Code(`cmd/server/         entry point: config, database, cache, server start, graceful shutdown
internal/
  app/              routes (newMux) and middleware chain (buildHandler), shared by main and the tests
  apperr/           the expected errors and their HTTP statuses (apperr.Status)
  assets/           serves static/: compressed once, with ETags, never a listing or a private file
  auth/             with sign-in: sessions, the signed-in user, providers, per-account limits
  background/       work that outlives a request, stopped before the database closes
  cache/            with --cache: the Redis or Memcached cache and CheckCache
  compress/         Brotli and gzip: negotiation and pooled writers
  config/           environment loading and validation
  csrf/             double-submit-cookie CSRF protection
  database/         database connection (GORM: SQLite, Postgres or MySQL) and the query log
  dto/              validated request shapes
  escaper/          SQL LIKE wildcard escaping
  factory/          handler constructors (closures over dependencies)
  flight/           one call for many concurrent requests for the same thing
  handler/          struct-based handlers (the health check)
  helper/           generic helpers
  logsafe/          shortens text from a request before it is logged
  mail/             with password sign-in: emails, by SMTP in production and to the log in development
  middleware/       security headers, allowed hosts, rate limit, compression, panic recovery, body limit, admin key
  model/            domain types
  optimistic/       hx-optimistic config builders
  repository/       data access behind interfaces, sentinel errors, pagination
  requestid/        request IDs in headers and logs
  seed/             the dev-only /seed route: creates the tables and loads sample data
  service/          business rules
  styles/           shared Tailwind class strings
  view/             .templ components and their generated *_templ.go
static/
  input.css         Tailwind entry point
  js/app.js         Alpine components and htmx hooks
  js/*.min.js       htmx, its preload extension, Alpine (CSP) and hx-optimistic
  font/  icon/      your self-hosted fonts and icons
download-js.sh      downloads the JavaScript libraries (make js)
js-checksums.txt    their reviewed versions and hashes
seed.sh             runs POST /seed with a CSRF token (make seed)
seedData.json       sample data
Makefile            every command, run make help
Dockerfile          with --docker: the production image`),
					}},
					{Title: "Where to start", Blocks: []Block{
						UL(
							"Pages and components: internal/view. Full pages wrap themselves in Layout; fragments never do.",
							"Routes: newMux in internal/app/app.go. Register new routes there, and wrap each page and each route that changes something in web(...).",
							"Handlers: internal/factory. They parse, validate, call a service or repository, then render.",
							"Client behaviour: static/js/app.js, registered by name, because Alpine runs its CSP build.",
						),
					}},
				},
			},
		},
	},
	{
		Title: "Building",
		Docs: []Doc{
			{
				Slug:    "request-lifecycle",
				Title:   "Request lifecycle",
				Summary: "The middleware chain every request passes through, and the layers a handler uses.",
				Sections: []Section{
					{Title: "Middleware order", Blocks: []Block{
						P("buildHandler in internal/app/app.go wraps the router. Outermost runs first, so cheap rejections happen before any handler work:"),
						UL(
							"Request ID: reads or creates X-Request-ID and puts it on every log line.",
							"Security headers: Content-Security-Policy, nosniff, Referrer-Policy, Permissions-Policy, Cross-Origin-Opener-Policy, and HSTS in production.",
							"Allowed hosts: a request for a hostname that isn't in AllowedHosts gets a 421. /healthz is exempt, because probes call it by address.",
							"Compression: Brotli and gzip, for bodies of 1 KiB and up.",
							"Recover: a panic in a handler becomes the error page or a toast, with status 500, and is logged with its stack.",
							"Rate limit: per client address, with separate buckets for mutations and for static files.",
							"Cross-origin protection: Go's http.CrossOriginProtection, using Sec-Fetch-Site and Origin.",
							"Body limit: 1 MiB on every request.",
						),
					}},
					{Title: "Per route: web", Blocks: []Block{
						P("The CSRF check is added route by route, because static files and the health check need no token, and a cookie would keep a CDN from caching them. In newMux, web wraps every route that serves a page or changes something:"),
						Code("mux.Handle(\"GET /tasks\", web(factory.Tasks(repo)))\nmux.Handle(\"POST /tasks\", web(factory.CreateTask(repo, validate)))"),
						P("web issues the token cookie, checks the header on every non-safe method, and sends Cache-Control: no-store, because a page holds one visitor's token. With sign-in, it also loads the session and the signed-in user (auth.Middleware). A route you forget to wrap has no token check, and its page has no token to render, so wrap routes unless you have a reason not to."),
					}},
					{Title: "Layers", Blocks: []Block{
						P("Dependencies point inward: model, then repository, service, and dto, then factory and handler, then view. A handler parses the request, validates it, calls a service or repository, and renders a fragment or a page. It contains no SQL and no business rules."),
						UL(
							"Repositories are interfaces defined next to their implementation, so handlers can be tested with fakes.",
							"Services contain rules and have no HTTP and no SQL.",
							"Factories are closures over their dependencies, so routes are wired in one place.",
						),
					}},
					{Title: "Errors", Blocks: []Block{
						P("Clients never see internal errors. The handler logs the detail with its request ID and sends a generic message. For htmx requests that is a toast (respondWithToast) with HX-Reswap: none, which leaves the page as it was. Full page loads get the error page."),
						P("The errors you expect are in internal/apperr: ErrNotFound, ErrInvalidInput, ErrConflict and ErrForbidden. Repositories and services wrap them, and apperr.Status(err) turns any error into its HTTP status, 500 for the ones nobody expected."),
					}},
				},
			},
			{
				Slug:    "building-blocks",
				Title:   "Building blocks",
				Summary: "The small packages a project starts with: background work, shared calls, static files, errors and safe logging.",
				Sections: []Section{
					{Title: "What is there", Blocks: []Block{
						P("Some packages are there for the app you build, and little in a new project calls them yet. Keep the ones you use and delete the rest. Each has its own tests."),
						Table([]string{"Package", "Use it when"},
							[]string{"internal/background", "A request starts work it doesn't wait for, such as sending an email."},
							[]string{"internal/flight", "Many requests ask for the same slow thing at once."},
							[]string{"internal/escaper", "A search uses LIKE."},
							[]string{"internal/optimistic", "An htmx element updates before the server answers. See htmx."},
							[]string{"repository.Paginate", "A query returns a list."},
							[]string{"internal/apperr", "A handler answers an error from a repository or a service."},
							[]string{"internal/logsafe", "You log something a client chose: a path, a header, a parameter."},
							[]string{"internal/assets", "Always: it serves static/."},
						),
					}},
					{Title: "Work after the response", Blocks: []Block{
						P("A goroutine started with a bare go statement is cut off at shutdown, maybe in the middle of a write, and a panic in it stops the whole server. background.Group cancels its tasks at shutdown and waits for them before the database closes, and a panic only ends its own task. main.go creates the group and newMux gets it as d.Background:"),
						Code(`err := d.Background.Go(r.Context(), "welcome email", func(ctx context.Context) {
	if err := mailer.Send(ctx, msg); err != nil {
		slog.ErrorContext(ctx, "welcome email", "err", err)
	}
})`),
						P("The task keeps the request's values, so its log lines carry the request ID, but not its cancellation. Once the server is shutting down, Go starts nothing and returns background.ErrStopped."),
					}},
					{Title: "One call for many requests", Blocks: []Block{
						P("When a popular page's data expires, every visitor asks for it at the same moment. flight.Do runs the function once and gives everyone the result. A caller who hangs up doesn't cancel it for the others."),
						Code(`var popular flight.Group

posts, err := flight.Do(ctx, &popular, "posts", 5*time.Second,
	func(ctx context.Context) ([]model.Post, error) { return repo.Popular(ctx) })`),
						P("The result is shared, so treat it as read-only. flight.Held goes one step further and keeps a value in memory: when it expires, one caller refreshes it while the others go on with the old one."),
					}},
					{Title: "Static files", Blocks: []Block{
						P("internal/assets reads static/ through one handler. It compresses each file once and keeps the result, sends an ETag, answers 304 when the browser already has the file, and never serves a directory listing, a dotfile or input.css. In production, browsers and CDNs keep a file for an hour (staticMaxAge in internal/app/app.go), so a deploy takes that long to reach everybody unless you purge the CDN. In development, every file is checked on each request."),
					}},
				},
			},
			{
				Slug:    "views",
				Title:   "Views and fragments",
				Summary: "Templ components, the difference between pages and fragments, and how escaping works.",
				Sections: []Section{
					{Title: "Components", Blocks: []Block{
						P("A component is a Go function that returns a templ.Component. Write it in a .templ file, then run templ generate, which writes a *_templ.go file. Never edit the generated file: when a page looks stale, the generated file is almost always out of date."),
						Code("templ Greeting(text string) {\n    <h2 id=\"greeting\">{ text }</h2>\n}"),
						P("Templ escapes text, attributes and URLs by their context. Hostile input such as <script> is shown as text. Avoid templ.Raw, templ.SafeURL and inline scripts that carry user data."),
					}},
					{Title: "Pages and fragments", Blocks: []Block{
						P("A page wraps itself in Layout, which holds the document head, the scripts, the CSRF token for htmx, and the toast container. A fragment is what htmx swaps into the page, so it never renders the layout. Keep a stable id on every swap target."),
						P("Out-of-band toasts are the one place a response changes something other than its target: a toast carries hx-swap-oob=\"beforeend:#toasts\", and the layout's container receives it."),
					}},
				},
			},
			{
				Slug:    "htmx",
				Title:   "htmx",
				Summary: "The htmx version, its extensions, and the error handling this template commits to.",
				Sections: []Section{
					{Title: "Versions", Blocks: []Block{
						P("A project self-hosts four libraries in static/js. make js downloads the latest release of each, and htmx stays on its 2.x line. js-checksums.txt lists the versions that were reviewed: a download that claims to be one of them and has another hash is refused, and a newer version prints a warning. Pin a version with the variable beside it, for example HTMX_VERSION=2.0.11 make js. Production serves the committed copies and never downloads anything at build time."),
						Table([]string{"File", "Library", "Pin with"},
							[]string{"htmx.min.js", "htmx", "HTMX_VERSION"},
							[]string{"htmx-ext-preload.min.js", "htmx preload extension", "PRELOAD_VERSION"},
							[]string{"alpine-csp.min.js", "Alpine.js (CSP build)", "ALPINE_VERSION"},
							[]string{"hx-optimistic.min.js", "hx-optimistic", "HX_OPTIMISTIC_VERSION"},
						),
						P("download-js.sh prints each file's SHA-384 hash. When you upgrade, compare it with the upstream release, review the file, and add its line to js-checksums.txt."),
					}},
					{Title: "Configuration", Blocks: []Block{
						P("The layout sets htmx's configuration with a meta tag: selfRequestsOnly on, allowEval off, and includeIndicatorStyles off, so the strict CSP needs no inline styles. The body sets hx-ext=\"optimistic, preload\" and the CSRF token in hx-headers."),
					}},
					{Title: "Errors", Blocks: []Block{
						P("htmx ignores 4xx and 5xx responses by default, so a failure would be silent. app.js changes that: a response with an HX-Reswap header is swapped as the server asked, and network failures or unlabelled errors show a generic toast. Check xhr.status before you reset a form or close a dialog on success."),
					}},
					{Title: "Preloading and boosting", Blocks: []Block{
						P("Add preload to a link or an hx-get element to fetch it on mousedown, or preload=\"mouseover\" to fetch it after a short hover. A preload is a real request, sent with an HX-Preloaded: true header, so only use it for cheap GETs that change nothing. The extension is loaded on every page, but a new project doesn't use it anywhere yet. Good places are navigation, tabs and pagination."),
						P("Preloading works through the browser's cache. Pages are sent with Cache-Control: no-store, with one exception: the answer to a preload may be kept by that visitor's own browser for five seconds, long enough for the click that follows. A route outside web(...) has to set its own Cache-Control, or its preloads are fetched twice."),
						Code("<nav hx-boost=\"true\" preload=\"mouseover\">\n  <a href=\"/docs/cli\">The project generator</a>\n</nav>"),
					}},
					{Title: "Optimistic updates", Blocks: []Block{
						P("hx-optimistic makes the page change the moment someone clicks, before the server answers, and undoes the change if the request fails. A toggle such as a done checkbox or a like button feels instant even on a slow connection, while the server stays the source of truth: its response still replaces the target when it arrives. The extension is loaded on every page, and an element opts in with a data-optimistic attribute that holds a JSON config saying what to change on its hx-target."),
						P("For toggles, optimistic.Flip builds that config (its old name, OptimisticFlip, is deprecated: it still works in 1.1 and will be removed in a future version). The target carries its state as a data attribute, and flipping that attribute is the whole optimistic update, so style the target from it with Tailwind's data-[done=true]: variants. If the request fails on the network, the extension rolls the change back. If the server answers with an error toast, app.js restores the old value instead, because htmx then treats the response as a swap rather than an error, and the extension's own rollback never runs. A native checkbox flips itself on click, so app.js also sets a checkbox inside the target back from its data-done attribute. Use done as the key for checkbox toggles, or extend that line in app.js."),
						Code("<li id=\"task-1\" data-done=\"false\" class=\"data-[done=true]:line-through\">\n  <input type=\"checkbox\" hx-post=\"/tasks/1/toggle\" hx-target=\"#task-1\" hx-swap=\"outerHTML\"\n         data-optimistic={ optimistic.Flip(\"done\", false) }/>\n  Write the docs\n</li>"),
						P("Only use it where the server almost always agrees, and where a brief flicker back on failure is acceptable. Never use it for anything the user must not see succeed before it really has, such as a payment."),
					}},
				},
			},
			{
				Slug:    "alpine",
				Title:   "Alpine.js without eval",
				Summary: "Client-only state with Alpine's CSP build, and why components are registered by name.",
				Sections: []Section{
					{Title: "Why the CSP build", Blocks: []Block{
						P("The strict Content-Security-Policy forbids 'unsafe-eval', and Alpine's standard build evaluates expressions with it. The CSP build can't evaluate inline objects or statements, so every component is registered in static/js/app.js with Alpine.data and referenced by name."),
						Code("Alpine.data('copyText', () => ({\n    copied: false,\n    async copy() { /* ... */ },\n}))\n\n<div x-data=\"copyText\">\n  <button type=\"button\" @click=\"copy\">Copy</button>\n</div>"),
						P("The CSP build reads property names and method references, not arbitrary expressions. Use a getter for a negation, such as idle, instead of writing !copied in the template."),
					}},
					{Title: "Shared state", Blocks: []Block{
						P("The globalState store is shared by every component, and the htmx hooks in app.js keep its pendingRequests count and online flag current. Read it with $store.globalState."),
					}},
					{Title: "What Alpine is for", Blocks: []Block{
						P("Keep Alpine for state that never needs the server: a copy button, a disclosure, a menu. Anything that changes data goes through htmx, so the server stays the source of truth."),
					}},
				},
			},
			{
				Slug:    "tailwind",
				Title:   "Tailwind CSS v4",
				Summary: "The standalone Tailwind CLI, how it finds classes, and how to add your own font.",
				Sections: []Section{
					{Title: "Building the CSS", Blocks: []Block{
						P("There is no Node and no bundler. The Tailwind v4 standalone CLI builds static/output.css from static/input.css. make css builds it once, and make dev keeps it watching."),
						Code("make css        # minified static/output.css\nmake dev-css    # watch mode (also run by make dev)"),
						P("The production image (--docker) builds the CSS itself, with a pinned, checksum-verified Tailwind CLI, so a stale local output.css never reaches production."),
					}},
					{Title: "Finding classes", Blocks: []Block{
						P("Tailwind only generates classes it can find as complete literal strings. input.css lists the view and styles directories as sources, so a class written in a .templ file or in internal/styles is included. Never build a class by concatenation such as \"bg-\" + color."),
						P("Repeated class lists belong in internal/styles as functions, which keeps a component's markup short and the class strings in one place."),
					}},
					{Title: "Fonts and focus", Blocks: []Block{
						P("To self-host a font, put the .woff2 file in static/font, declare the @font-face in input.css and register it in @theme. Preload it in the layout. Don't use a third-party font CDN: the Content-Security-Policy only allows fonts from the app itself, and self-hosting keeps requests private and fast."),
						P("Keep a visible focus ring. Use the focus-visible: classes alone: adding focus:outline-none beside a focus-visible:outline-* ring hides the ring in Tailwind v4."),
					}},
				},
			},
			{
				Slug:    "data",
				Title:   "Data: SQLite, Postgres or MySQL",
				Summary: "Choosing a database, connecting to it, the migrations that create its tables, and the safe patterns for queries.",
				Sections: []Section{
					{Title: "Choosing a database", Blocks: []Block{
						P("Every project talks to its database through GORM, so models, repositories and queries are the same code whichever database you pick. Choose one with --db when you create the project. Only the connection code, the configuration and the test setup change. With Postgres or MySQL, the generator names the database after the project, with each character that isn't a letter, digit or underscore turned into an underscore, and prints the command that creates it."),
						Table([]string{"--db", "Driver", "Connection", "Good for"},
							[]string{"sqlite (default)", "glebarez/sqlite, pure Go (or mattn/go-sqlite3 with --sqlite-driver=cgo)", "DatabasePath, a file. Defaults to app.db.", "Learning, prototypes and single-server apps. Nothing else to run."},
							[]string{"postgres", "gorm.io/driver/postgres, pure Go", "DatabaseURL, required. For example postgres://localhost:5432/my_app?sslmode=disable", "Most production apps, managed cloud databases, and Supabase Auth, which always uses Postgres."},
							[]string{"mysql", "gorm.io/driver/mysql, pure Go", "DatabaseURL, required, in go-sql-driver/mysql's DSN format. For example root@tcp(localhost:3306)/my_app?parseTime=true&charset=utf8mb4&loc=UTC", "Teams and hosts already running MySQL or a MySQL-compatible server."},
						),
						Code("go run github.com/owenwexler/create-gotth-plus-app@latest my-app --db=postgres\ncreatedb my_app    # Postgres: create the database before the first run\n\ngo run github.com/owenwexler/create-gotth-plus-app@latest my-app --db=mysql\nmysql -u root -e 'CREATE DATABASE my_app CHARACTER SET utf8mb4'"),
					}},
					{Title: "Connecting", Blocks: []Block{
						P("SQLite needs no server. DatabasePath sets the file, and the file is created on first use, readable only by the app's user. In production, put it on a volume that survives redeploys; if the file was made before 1.1, run chmod 600 on it. A new project opens SQLite with GORM's defaults. If reads and writes start waiting on each other, turn on WAL mode and a busy timeout, so a read never blocks a write and a short lock wait is retried instead of failing. With the pure-Go driver, add them to the path in ConnectDb:"),
						Code("dsn := fmt.Sprintf(\"file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)\", path)"),
						P("Postgres and MySQL read DatabaseURL, and the app refuses to start without it. Point it at a local server or a cloud database. internal/database opens a pool of up to 25 connections, well below the server's default connection limit so more than one instance fits, and recycles each connection after 30 minutes, or 5 idle, so failovers and server-side timeouts are picked up."),
						UL(
							"Connect over TLS to any server that isn't localhost: sslmode=verify-full on Postgres, tls=true on MySQL.",
							"Log in as the app's own user with only the privileges it needs, never as a superuser or root.",
							"MySQL needs parseTime=true in the DSN, because the models use time.Time.",
							"IDs are stored as a uuid column on Postgres and char(36) on MySQL. SQLite takes the value as it is.",
						),
						P("Failed queries, and any that take longer than 200 ms, are logged through slog with the request ID. The SQL keeps its placeholders, so no parameter value reaches the log. Statements stay prepared on their connection, which saves work on every query: GORM does it on SQLite and MySQL, and the driver does it on Postgres."),
					}},
					{Title: "Migrations", Blocks: []Block{
						P("A new project creates its tables in development. make seed calls the /seed route, which runs GORM's AutoMigrate for the example model and then loads seedData.json. It is safe to run more than once. The route only exists in development: GoEnv=production unregisters it, so nothing changes the schema in production until you decide how it should."),
						Code("make seed    # development: create the tables, then load seedData.json"),
						P("Before the first deploy, add an explicit migration step. Run it before each new server starts, never from inside the server, so a schema change happens once and not on every instance. AutoMigrate creates missing tables, columns and indexes, and can change a column's type, but it never drops or renames a column. Review what it will do, or switch to a versioned migration tool such as goose, golang-migrate or Atlas. All three work with SQLite, Postgres and MySQL."),
						P("If AutoMigrate is enough for your schema, a small command is all it takes: a cmd/migrate whose main connects with database.ConnectDb and calls AutoMigrate with every model the app stores, built into the image beside the server and run by each deploy before the new server starts. With sign-in, model.All() already lists every model."),
					}},
					{Title: "Safe queries", Blocks: []Block{
						UL(
							"Use bound parameters: Where(\"slug = ?\", slug). Never concatenate user input into SQL.",
							"Map user-chosen sort columns through an allow-list before they reach Order.",
							"Map a form into a DTO, validate it, then copy the allowed fields. Never bind a request straight into a model: that lets a client set its own id or timestamps.",
							"Escape LIKE wildcards with escaper.Like, and cap the length of any search. On SQLite and Postgres, add ESCAPE '\\' to the query. MySQL already uses \\ as its escape character, so MySQL queries need no ESCAPE clause.",
							"Paginate every list. repository.Paginate clamps the page size to 100.",
						),
					}},
					{Title: "Testing", Blocks: []Block{
						P("On SQLite, each test opens its own temporary file, so the tests need nothing installed. On Postgres and MySQL, the tests need a running server: internal/database/dbtest creates a fresh database for each test and drops it when the test ends. It uses TestDatabaseURL, or DatabaseURL when that is empty, so that user needs CREATEDB on Postgres, or CREATE and DROP on MySQL. dbtest.Open(t) gives a test its connection, and dbtest.URL(t) the address of an empty database for code that opens its own. Never point either at a production server."),
					}},
					{Title: "Concurrent updates", Blocks: []Block{
						P("Let the database do the arithmetic. Reading a value, changing it in Go and writing it back loses one of two updates that arrive at the same moment. Use a single UPDATE with gorm.Expr, or an upsert with clause.OnConflict, which all three databases support, then read the result back in the same request rather than trusting the number the client already has."),
						Code("db.Model(&model.Post{}).Where(\"id = ?\", id).Update(\"likes\", gorm.Expr(\"likes + ?\", 1))"),
					}},
				},
			},
			{
				Slug:    "auth",
				Title:   "Sign-in",
				Summary: "The four sign-in options, what they set up, and the settings each one needs.",
				Sections: []Section{
					{Title: "Choosing a sign-in option", Blocks: []Block{
						P("Pick one with --auth when you create the project. Every option except none adds the same server-side sessions, and only the code for the methods you choose is written into the project."),
						Table([]string{"--auth", "Where users live", "Good for"},
							[]string{"none (default)", "Nowhere: no users and no sessions. Every route is public.", "Learning, prototypes and public sites."},
							[]string{"supabase", "Supabase Auth: email and password, plus any provider you enable in Supabase. The database is Supabase's Postgres, so --db is set to postgres.", "Production apps that want accounts, MFA and recovery handled by a hosted service."},
							[]string{"oidc", "A hosted OpenID Connect provider: WorkOS, Logto, Kinde, Auth0, Zitadel, Keycloak or any other with discovery.", "Production apps, single sign-on, and teams that already have a provider."},
							[]string{"builtin", "The app's own database: email and password, Google, GitHub and Apple. Experimental and only for advanced use.", "Teams ready to own password storage, email delivery and provider sign-in themselves."},
						),
						Code("go run github.com/owenwexler/create-gotth-plus-app@latest my-app --auth=supabase\ngo run github.com/owenwexler/create-gotth-plus-app@latest my-app --auth=oidc --oidc-preset=workos\ngo run github.com/owenwexler/create-gotth-plus-app@latest my-app --auth=builtin --auth-methods=password,github"),
					}},
					{Title: "What every option sets up", Blocks: []Block{
						UL(
							"Server-side sessions (alexedwards/scs) in a sessions table, so they can be revoked. The cookie is __Host-session in production: HttpOnly, Secure and SameSite=Lax, lasting 7 days at most and 24 hours idle.",
							"Every sign-in issues a new session token and a new CSRF token (csrf.Rotate), so a token planted or seen earlier stops working.",
							"auth.CurrentUser(ctx) is the signed-in user. Every route wrapped in web(...) has it. Wrap routes that need one in auth.RequireUser as well, web(auth.RequireUser(handler)), and authorise every object by fetching it with both its id and its owner's id.",
							"Sign out, and Sign out everywhere, which raises User.SessionVersion and so ends every session the user has.",
							"?next= after sign-in only accepts paths on the same site (auth.SafeNext), so it can't send anyone elsewhere.",
							"Routes: GET /login, GET /account, POST /logout and POST /logout-everywhere, plus the routes of the chosen methods.",
							"BaseURL, the app's public address. Emailed links and the providers' redirect URLs are built from it, never from the request's Host header, which the client controls. It must be https in production, and defaults to http://localhost:7331 in development.",
						),
						P("In development, a method whose keys are empty is left off the sign-in page, so the project runs before you register anything. In production, the app refuses to start without them."),
					}},
					{Title: "Supabase Auth", Blocks: []Block{
						Table([]string{"Setting", "What it is"},
							[]string{"SupabaseURL", "The project URL, from Project Settings > API."},
							[]string{"SupabasePublishableKey", "The publishable (anon) key. Never the secret or service_role key: it bypasses Supabase's row-level security."},
							[]string{"SupabaseProviders", "Optional. The providers enabled in Supabase that get a Continue with button, such as google,github. Empty means email and password only."},
							[]string{"DatabaseURL", "The project's Postgres, from Connect > Session pooler, with sslmode=require."},
						),
						P("In Supabase, under Authentication > URL Configuration, set the Site URL to BaseURL and allow <BaseURL>/auth/supabase/callback and <BaseURL>/reset-password as redirect URLs."),
						UL(
							"Users and passwords live in Supabase. The app keeps its own users row, linked by Supabase's user ID, and its own session. Supabase's tokens are checked with Supabase, used once and never stored.",
							"Every flow, including provider sign-in and the confirmation and reset links, uses PKCE. The verifier stays in this browser's __Host-supabase-flow cookie, so a reset link only works in the browser that asked for it.",
							"Passwords are 15 to 72 characters. Set Supabase's own minimum no higher.",
							"A user banned or deleted in Supabase stays signed in to the app until their session ends, or until you raise their SessionVersion.",
						),
					}},
					{Title: "OpenID Connect", Blocks: []Block{
						P("--oidc-preset fills .env.example with the right hints for a known provider. The app reads everything else from the issuer's discovery document."),
						Table([]string{"--oidc-preset", "Create the client as", "Issuer looks like"},
							[]string{"workos", "An OAuth application under Connect", "https://<your-subdomain>.authkit.app"},
							[]string{"logto", "A Traditional web application", "https://<tenant-id>.logto.app/oidc"},
							[]string{"kinde", "A back-end web application", "https://<your-business>.kinde.com"},
							[]string{"auth0", "A Regular Web Application", "https://<tenant>.<region>.auth0.com/"},
							[]string{"zitadel", "A web application with code flow", "https://<instance>.zitadel.cloud"},
							[]string{"keycloak", "A confidential OpenID Connect client in the realm", "https://<host>/realms/<realm>"},
							[]string{"other (default)", "Any provider with /.well-known/openid-configuration", "https://issuer.example.com"},
						),
						P("Set OIDCIssuerURL, OIDCClientID and OIDCClientSecret, and optionally OIDCLabel, the button's text after Continue with. At the provider, allow <BaseURL>/auth/oidc/callback as the redirect URI and <BaseURL>/ as the post-logout redirect URI."),
						UL(
							"Sign-in checks a random state, uses PKCE, and checks the ID token's signature, audience, expiry, nonce and issuer, which must be exactly OIDCIssuerURL.",
							"The provider must send email_verified. Accounts are only made for verified emails, and users are matched by the provider's subject, never by email alone.",
							"Signing out also ends the session at the provider when its discovery document has an end_session_endpoint. Some providers, such as WorkOS, don't have one.",
						),
					}},
					{Title: "Built-in sign-in", Blocks: []Block{
						P("Built-in sign-in follows current guidance (OWASP, NIST SP 800-63B-4) and is covered by tests, but it hasn't been independently audited, and keeping passwords, sessions and provider sign-in safe becomes your job. A hosted service also takes care of MFA, breach protection and account recovery. Choose the methods with --auth-methods: any of password, google, github and apple."),
						Table([]string{"Method", "Settings", "Notes"},
							[]string{"password", "SMTPHost, SMTPPort (587), SMTPUsername, SMTPPassword, MailFrom", "Confirmation and reset emails. In development, with SMTPHost empty, emails and their links go to the server log."},
							[]string{"google", "GoogleClientID, GoogleClientSecret", "An OAuth client in the Google Cloud console."},
							[]string{"github", "GitHubClientID, GitHubClientSecret", "An OAuth app in GitHub's developer settings."},
							[]string{"apple", "AppleClientID, AppleTeamID, AppleKeyID, ApplePrivateKeyFile", "A Services ID and a .p8 key. Apple only allows https redirect URLs, so trying it locally needs an https tunnel."},
						),
						P("Each provider's redirect URL is <BaseURL>/auth/<provider>/callback."),
						UL(
							"Passwords are hashed with argon2id, 15 to 256 characters, with no rules about kinds of characters. An unknown email costs the same time as a wrong password, and sign-in, sign-up and reset answer the same whether or not an account exists.",
							"Emailed links carry single-use, expiring tokens stored only as SHA-256. They open a page that changes nothing until its button posts.",
							"Sign-in, sign-up and reset emails are rate-limited per email address as well as per client address. The table of addresses is capped, so made-up ones can't use up memory.",
							"Provider sign-in checks a random state, uses PKCE where the provider supports it (Apple doesn't), and checks the ID token's nonce for Google and Apple. An email links to an existing account only when the provider has verified it and the account's email is confirmed too, so nobody can take over an account by signing in elsewhere with someone else's address.",
							"Apple comes back with a cross-site POST, so POST /auth/apple/callback alone skips the CSRF and cross-origin checks. Its state and nonce protect it. Keep the .p8 file out of the repository and the image.",
							"make seed also creates dev@example.com, confirmed, with the password in SeedUserPassword, which the generator fills with a random value in .env.",
						),
					}},
					{Title: "Known limits", Blocks: []Block{
						UL(
							"There is no second factor (TOTP or passkeys) yet.",
							"Authorisation is yours: auth.RequireUser only checks that someone is signed in.",
							"The CSRF token is replaced at sign-in and sign-out but not bound to the session.",
							"Password sign-in, built-in or Supabase, needs JavaScript: the forms rely on htmx sending the CSRF header.",
						),
					}},
				},
			},
			{
				Slug:    "caching",
				Title:   "Server-side cache",
				Summary: "The optional Redis or Memcached cache, CheckCache, and how to key, invalidate and secure what you cache.",
				Sections: []Section{
					{Title: "Choosing a cache", Blocks: []Block{
						P("A GOTTH+ project can keep the results of slow or frequent database queries in a cache server, so most requests skip the database. Pick one when you create the project:"),
						Table([]string{"--cache", "Server", "CacheURL"},
							[]string{"none (default)", "No cache. The project has no internal/cache package and no CacheURL.", ""},
							[]string{"redis", "Redis, or anything that speaks its protocol: Valkey, KeyDB, Dragonfly, a managed Redis. Uses go-redis.", "redis://localhost:6379/0, or rediss://user:password@host:6380/0 for TLS"},
							[]string{"memcached", "Memcached, or anything that speaks its text protocol. Uses gomemcache.", "memcached://localhost:11211, or several servers: memcached://host1:11211,host2:11211"},
						),
						Code("go run github.com/owenwexler/create-gotth-plus-app@latest my-app --cache=redis"),
						P("The gotth-plus template itself ships the Redis version. A project whose pages read little from the database doesn't need a cache at all."),
					}},
					{Title: "Turning it on", Blocks: []Block{
						P("The cache is off until CacheURL is set in .env, so a new project runs, and its tests pass, without a cache server. CacheKeyPrefix is optional: every key becomes <prefix>:<key>, which keeps apps or environments apart on a shared server, and changing it drops everything cached at once."),
						Code("CacheURL=redis://localhost:6379/0\nCacheKeyPrefix=myapp"),
						P("main.go connects at startup with cache.Connect and passes the cache to app.NewHandler in app.Deps. Hand it (d.Cache) from newMux to the repositories or services that need it. A CacheURL that can't be parsed stops the app at startup; a cache server that doesn't answer is only a warning in the log. With no CacheURL, the cache is cache.Disabled(), which stores nothing."),
						P("For a local server, install Redis, Valkey or Memcached from your package manager, or run one in Docker: docker run --rm -p 6379:6379 valkey/valkey, or docker run --rm -p 127.0.0.1:11211:11211 memcached."),
					}},
					{Title: "CheckCache", Blocks: []Block{
						P("cache.CheckCache is a read-through helper. It returns the value cached under a key. On a miss it calls your function, usually a repository query, stores the result as JSON for the given time, and returns it."),
						Code(`cities, err := cache.CheckCache(ctx, c, "cities", 7*24*time.Hour,
	func(ctx context.Context) ([]model.City, error) { return repo.Cities(ctx) })`),
						UL(
							"An error from your function is returned as it is, so errors.Is still works, and it is never cached.",
							"The cache failing never fails the request. A read error counts as a miss, and a write error is only logged, so with the cache server down every call goes to the database. Calls time out after 500 ms, and after three failures in a row a circuit breaker skips the server altogether, trying it again every five seconds.",
							"Values go through encoding/json, so cache types with exported fields. An entry that no longer decodes, because the type changed, is fetched again and overwritten.",
							"The time to live must be positive. Nothing is cached forever.",
							"Hits and misses are logged at debug level with the key.",
						),
						P("cache.CheckCacheBytes does the same for a value that already is bytes, such as JSON you send on as it is or a rendered page. It stores and returns the bytes themselves, with no decoding on a hit."),
					}},
					{Title: "Keys and invalidation", Blocks: []Block{
						UL(
							"Put everything the value depends on in the key: the page, the filter and, above all, the user or owner for per-user data, such as tasks:owner:<id>:page:2. A key without the owner serves one user's data to another.",
							"Check authorisation before reading the cache, exactly as you would before querying the database.",
							"When the data changes, delete the keys it affects with c.Delete(ctx, keys...), or keep the time to live short enough that stale data doesn't matter.",
							"Read through the cache in repositories or services, never in handlers.",
							"Memcached keys must be at most 250 bytes, prefix included, with no spaces or control characters, and values at most 1 MB by default.",
						),
					}},
					{Title: "Security", Blocks: []Block{
						UL(
							"Never expose the cache server to the internet. Anyone who reaches it can read every entry, plant poisoned ones, or flush it all. Keep it on localhost or a private network, behind a firewall.",
							"Redis: set a password or an ACL user, and use rediss:// (TLS) for anything that isn't on the same host. CacheURL then carries a password, so it belongs in the secret store, and the app never repeats it in an error. Give the server a maxmemory that fits the host, and the policy allkeys-lru.",
							"Memcached: the client has no passwords and no TLS, so the network is the only protection. Keep UDP off on the servers (-U 0).",
							"Don't cache secrets such as password hashes, session data or tokens, and don't put secrets in keys, which are logged.",
							"/healthz doesn't check the cache, because the app works without it. Watch the log for cache read failed warnings instead.",
						),
					}},
					{Title: "Testing", Blocks: []Block{
						P("The cache tests need no server: the Redis client is tested against an in-memory Redis (miniredis), and the Memcached client against a small fake Memcached server in memcached_test.go. Both pass the same contract, testContract in internal/cache/cache_test.go, which covers misses, overwrites, expiry, deletes and CheckCache. Integration tests build the app with cache.Disabled()."),
					}},
				},
			},
		},
	},
	{
		Title: "Operating",
		Docs: []Doc{
			{
				Slug:    "security",
				Title:   "Security",
				Summary: "What the template protects against, and the checklist to run before production.",
				Sections: []Section{
					{Title: "What the template does", Blocks: []Block{
						Table([]string{"Protection", "How"},
							[]string{"Content-Security-Policy", "script-src 'self' with no inline script and no 'unsafe-eval'; frame-ancestors 'none'; form-action 'self'; object-src 'none'."},
							[]string{"Other headers", "nosniff, Referrer-Policy, Permissions-Policy, Cross-Origin-Opener-Policy. HSTS with includeSubDomains in production only."},
							[]string{"CSRF", "A 32-byte random token in an HttpOnly, SameSite=Lax cookie, echoed in X-CSRF-Token and compared in constant time on every non-safe request. Added per route with web(...), so static files and /healthz set no cookie, and pages are never kept by a shared cache."},
							[]string{"Cross-origin requests", "Go's CrossOriginProtection rejects cross-site browser requests, as defence in depth."},
							[]string{"Rate limits", "Per client, strict in production: 20 requests a second with a burst of 60, 5 mutations a second with a burst of 20, and 100 static files a second with a burst of 300. IPv6 clients are counted per /64, and the table of clients is capped, so a flood of addresses can't use up memory."},
							[]string{"Hostnames", "Only the names in AllowedHosts are answered; any other gets a 421. Production doesn't start without the setting."},
							[]string{"Listen address", "127.0.0.1 unless ListenHost says otherwise, so a server nobody configured is not on the network."},
							[]string{"Panics", "Caught, logged with their stack, and answered with the generic error page or toast."},
							[]string{"Body size", "1 MiB on every request."},
							[]string{"Timeouts", "Read, write, idle and header timeouts on the server, and graceful shutdown."},
							[]string{"Errors", "Clients get a generic message. The details go to the server log with the request ID, and logged queries never hold their parameter values."},
							[]string{"Config", "An unknown GoEnv refuses to start instead of acting like development. Every problem is reported at once, and no message repeats a secret."},
							[]string{"Files", "A new .env and a new SQLite database are readable only by their owner. static/ never serves a listing, a dotfile or input.css."},
						),
					}},
					{Title: "Behind a proxy", Blocks: []Block{
						P("The rate limiter counts per TCP peer address, and it ignores X-Forwarded-For, because a client can forge that header. Behind a reverse proxy or load balancer every visitor would then share the proxy's one bucket, and one busy user could lock everyone out. Choose one fix:"),
						UL(
							"Rate-limit at the proxy (nginx limit_req, Caddy, your CDN or load balancer), and loosen or remove the in-app limits.",
							"Or trust the forwarded address only from your proxy: add middleware in front of the rate limiter that replaces r.RemoteAddr with the client address from X-Forwarded-For, only when the request really comes from your proxy. Take the right-most address your proxy appended, never the left-most one the client sent. A header can also arrive as several lines: read them all, in order.",
						),
						P("The server listens on 127.0.0.1, which suits a proxy or a tunnel on the same machine. Set ListenHost=0.0.0.0 in a container, or when the proxy is another machine and a firewall keeps everyone else from the port."),
					}},
					{Title: "Known limits", Blocks: []Block{
						UL(
							"Without --auth there is no sign-in. Every route is public, and nothing is tied to a user. With sign-in, authorisation is still yours: auth.RequireUser only checks that someone is signed in.",
							"There is no second factor (TOTP or passkeys) yet.",
							"The CSRF token is a double-submit cookie. With sign-in it is replaced at sign-in and sign-out, but it is not bound to the session.",
							"The token is printed in the page as it is, and pages are compressed. If a page also repeats something from the request, mask the token for each response, or an attacker could guess it from response sizes (BREACH).",
							"Rate limits live in memory, per process. Several instances each keep their own counters, so use the proxy or a shared store for a global limit.",
							"The app does not terminate TLS. Put a TLS-terminating proxy or platform in front of it.",
						),
					}},
				},
			},
			{
				Slug:    "testing",
				Title:   "Testing",
				Summary: "Unit, integration and browser tests, and the commands that run them.",
				Sections: []Section{
					{Title: "Commands", Blocks: []Block{
						Code("make test     # everything: unit, integration and browser tests\nmake check    # generate, format, vet and test\nmake e2e-install   # once: Chromium and Firefox, or what E2E_BROWSERS selects"),
					}},
					{Title: "Layers", Blocks: []Block{
						UL(
							"Unit tests sit next to their packages: services, validators, helpers, the CSRF middleware.",
							"Integration tests call the real routes and middleware through httptest on a throwaway database: a temporary SQLite file, or a fresh database on your Postgres or MySQL server.",
							"Browser tests (build tag e2e) drive Chromium and Firefox with Playwright-Go, or the browsers you choose: each browser starts once, and each test gets a fresh context. They check focus rings, the toast region, that no third-party request is made, that nothing scrolls sideways, that the page loads without JavaScript, and an axe accessibility scan when axe-core is available.",
						),
						P("A plain go test ./... runs only the unit and integration tests and needs no browser. Projects created with --e2e=false have no browser tests at all. Point the generic checks in e2e_generic_test.go at your own pages as the app grows: they only load the home page at first."),
					}},
					{Title: "Choosing the browsers", Blocks: []Block{
						P("One environment variable, E2E_BROWSERS, picks the browsers. Every browser test runs once in each, as a subtest named after it. Leaving the variable out is never an error."),
						Table([]string{"E2E_BROWSERS", "Runs in"},
							[]string{"not set, or chromium+firefox", "Chromium and Firefox. Both work on every Linux distribution Playwright runs on."},
							[]string{"chromium, firefox or webkit", "That engine alone."},
							[]string{"chromium+firefox+webkit, or all", "All three engines."},
							[]string{"blood", "A Blood Browser that is already running. The quickest, but none of the engines your visitors use."},
						),
						Code("make e2e-install E2E_BROWSERS=all   # once per setting: downloads what it needs\nmake test E2E_BROWSERS=all\n\n# one test in one browser\ngo test -tags e2e -run 'TestE2ESplashPage/firefox' ./cmd/server/"),
						P("In CI, where the CI variable is set, the tests always run in Chromium, Firefox and WebKit. Leave E2E_BROWSERS out of the workflow: any setting that asks for less stops the run, so a job can't pass in fewer browsers than you think. Install the browsers there with make e2e-install WITH_DEPS=1, which adds the system packages they need."),
						P("Playwright builds its WebKit for Ubuntu and Debian. Other distributions may lack libraries it needs, so WebKit is not part of the default."),
					}},
					{Title: "Blood Browser", Blocks: []Block{
						P("E2E_BROWSERS=blood attaches to a running Blood Browser over the DevTools protocol instead of launching a browser. It needs blood-browser on your PATH."),
						Code("make e2e-blood                 # in a terminal of its own, on port 9222\nmake test E2E_BROWSERS=blood   # in another"),
						P("For another port, use make e2e-blood BLOOD_PORT=9333 and set E2E_BLOOD_URL=http://127.0.0.1:9333 for the tests. Keep it on localhost: whoever reaches the DevTools port controls the browser. Run the real engines before you merge."),
					}},
					{Title: "Writing a browser test", Blocks: []Block{
						Code(`func TestE2ETasks(t *testing.T) {
	inEachBrowser(t, func(t *testing.T, b engine) {
		a := newE2EApp(t, b)
		a.open(t, "/tasks")
		// ...
	})
}`),
						P("inEachBrowser runs the body once per browser, and newE2EApp starts the app and a fresh page in it. When an engine can't make a check, skip it there and say why: skipIn(t, b, \"why\", webkit)."),
					}},
				},
			},
			{
				Slug:    "deployment",
				Title:   "Deployment",
				Summary: "How to deploy a GOTTH+ project: the image, the database, and what to set before the first deploy.",
				Sections: []Section{
					{Title: "The short version", Blocks: []Block{
						P("make docker builds the production image from the Dockerfile (--docker). It is distroless and runs as a non-root user with GoEnv=production and ListenHost=0.0.0.0 on port 8080. Fly.io, Railway, Render and most container platforms build that Dockerfile as it is."),
						Code("make docker\n\n# SQLite\ndocker run --rm -p 8080:8080 -e AllowedHosts=localhost -v my-app-data:/data my-app\n\n# Postgres or MySQL\ndocker run --rm -p 8080:8080 -e AllowedHosts=localhost -e DatabaseURL='...' my-app"),
						P("Put a TLS-terminating proxy or platform in front of it, and point its health check at /healthz, which pings the database. Behind a proxy, read Security: Behind a proxy, or every visitor shares one rate-limit bucket."),
					}},
					{Title: "The database", Blocks: []Block{
						P("The image creates no tables: AutoMigrate only runs in the development seed route. Run your reviewed migrations before the first start, and before each deploy that changes the schema. Data: SQLite, Postgres or MySQL describes the options."),
						UL(
							"SQLite: the file is on the /data volume (DatabasePath=/data/app.db). Keep the volume across deploys and back it up.",
							"Postgres or MySQL: pass DatabaseURL from the platform's secret store, connect over TLS, and log in as the app's own user with only the privileges it needs.",
						),
					}},
					{Title: "Before the first deploy", Blocks: []Block{
						UL(
							"AllowedHosts set to the hostnames the app is served on, such as example.com,www.example.com. The app doesn't start without it, and answers any other host with a 421. /healthz is exempt.",
							"ListenHost=0.0.0.0 in a container (the generated Dockerfile sets it). Without a container, leave it at 127.0.0.1 behind a proxy on the same machine.",
							"GoEnv=production, so HSTS, Secure cookies and JSON logs are on, the strict rate limits apply, and /seed is gone.",
							"Configuration in the platform's environment or secret store, never a committed .env.",
							"The JavaScript libraries committed and pinned. Production never runs download-js.sh.",
							"A plan for the static files: browsers and CDNs keep them for an hour, so purge the CDN after a deploy that changes them.",
							"With sign-in: BaseURL set to the public https:// address, and every setting the chosen option needs. Production refuses to start without them.",
							"With a cache: CacheURL pointing at a server only the app can reach.",
							"Backups of the database, tested by restoring them.",
						),
						P("The generated SECURITY.md has the full checklist."),
					}},
				},
			},
			{
				Slug:    "ai-agents",
				Title:   "Working with AI agents",
				Summary: "The AGENTS.md and CLAUDE.md files, and the checklist an agent follows before it finishes.",
				Sections: []Section{
					{Title: "Guidance files", Blocks: []Block{
						P("Every GOTTH+ project has an AGENTS.md. It holds the conventions for the stack and the security checklist, and its last section lists this project's specifics. CLAUDE.md points to it, so Claude Code and any other agent read the same rules."),
					}},
					{Title: "The checklist", Blocks: []Block{
						UL(
							"templ generate has run, and the generated files are up to date.",
							"gofmt and templ fmt are clean, and go vet and go test -race pass.",
							"New input is validated and length-capped on the server.",
							"No user data reaches templ.Raw, SQL built by concatenation, or an inline script.",
							"Every mutating route uses POST, PUT, PATCH or DELETE, with CSRF and authorisation.",
							"Errors are logged on the server and generic to the client.",
							"No secrets are committed, and .env.example covers any new configuration.",
						),
					}},
				},
			},
		},
	},
	{
		Title: "Releases",
		Docs: []Doc{
			{
				Slug:    "changelog",
				Title:   "Changelog",
				Summary: "What changed in each version of GOTTH+, and what to do when you upgrade. The current version is 1.1.",
				Sections: []Section{
					{Title: "1.1 (2026-12-30)", Blocks: []Block{
						P("A point release with the results of a security audit, a performance review and an architecture review of an app built on GOTTH+, and browser tests in more than one browser."),
						P("create-gotth-plus-app@latest creates 1.1 projects. A project you already have is a copy of the template, so nothing changes in it by itself: bring over what you want, starting with the breaking changes."),
					}},
					{Title: "1.1: breaking changes", Blocks: []Block{
						Table([]string{"Change", "What to do"},
							[]string{"Go 1.27.5 is required.", "Update Go, go.mod, and the Go image in your Dockerfile and CI."},
							[]string{"AllowedHosts is required in production. The server doesn't start without it, and answers 421 to any other host.", "Set it to your hostnames, for example AllowedHosts=example.com,www.example.com. /healthz is exempt."},
							[]string{"The server listens on 127.0.0.1 instead of every interface.", "Behind a proxy on the same machine, nothing. In a container, or where another machine connects, set ListenHost=0.0.0.0."},
							[]string{"app.NewHandler(env, db, c) is app.NewHandler(env, app.Deps{DB: db, Cache: c, Background: tasks}), and it returns an error too.", "Update main.go and your tests. See newHandler in cmd/server/testutil_test.go."},
							[]string{"CSRF protection is per route.", "Wrap each route that serves a page or changes something: mux.Handle(\"POST /tasks\", web(handler)). A route you forget has no CSRF token check. The cross-origin check still covers every route."},
							[]string{"repository.ConstantPageSize, a variable, is the constant DefaultPageSize.", "Rename it."},
							[]string{"service.NewGreetingService returns *GreetingService, and the interface is gone from service.", "Declare the interface where you use it, as internal/factory/example.go does."},
							[]string{"middleware.Compress uses level 1 and leaves bodies under 1 KiB alone.", "Nothing, unless a test expects a small body to be compressed. CompressLevel picks another level."},
							[]string{"MaxHeaderBytes is 32 KiB, down from 1 MiB.", "Raise it in main.go if your URLs or cookies are longer."},
							[]string{"Static files are cached for an hour in production.", "Purge your CDN after a deploy, or change staticMaxAge."},
							[]string{"static/input.css and dotfiles under static/ answer 404.", "Nothing, unless you served one on purpose."},
							[]string{"The browser-test harness takes a browser: newPage(t, b) and newE2EApp(t, b).", "Wrap each browser test in inEachBrowser(t, func(t *testing.T, b engine) { ... })."},
							[]string{"The browser tests run in Chromium and Firefox by default.", "Run make e2e-install again, or set E2E_BROWSERS=chromium. In CI, all three engines always run."},
						),
					}},
					{Title: "1.1: deprecated", Blocks: []Block{
						UL(
							"optimistic.OptimisticFlip is now optimistic.Flip. The old name still works in 1.1, but it will be removed in a future version, so rename the calls. The arguments and the result are the same.",
						),
					}},
					{Title: "1.1: added", Blocks: []Block{
						UL(
							"E2E_BROWSERS picks the browsers of the browser tests: chromium, firefox, webkit, chromium+firefox (the default), all three, or blood for a running Blood Browser. CI always runs Chromium, Firefox and WebKit. See Testing.",
							"internal/assets: static files are compressed once and kept, with an ETag, cache headers and 304 answers.",
							"internal/background: work that outlives a request is cancelled and waited for at shutdown.",
							"internal/flight: concurrent requests for the same thing share one call.",
							"internal/apperr: the expected errors, and one mapping from them to HTTP statuses.",
							"internal/logsafe and internal/compress: shortened log text, and content negotiation with pooled Brotli and gzip writers.",
							"middleware.Recover: a panic becomes the error page or a toast, not a dropped connection.",
							"middleware.AllowedHosts, and the settings AllowedHosts and ListenHost.",
							"cache.CheckCacheBytes, and a circuit breaker that skips a cache server that keeps failing.",
							"js-checksums.txt: the reviewed versions of the JavaScript libraries. A download with another hash is refused.",
							"make e2e-blood, and WITH_DEPS=1 for make e2e-install.",
						),
					}},
					{Title: "1.1: security", Blocks: []Block{
						UL(
							"The rate limiter's table of clients is capped, so a flood of addresses can't use up memory. IPv6 clients are counted per /64, and static files have a limit of their own instead of none.",
							"Pages send Cache-Control: no-store, so a shared cache can't hand one visitor's CSRF token to another. Static files and /healthz no longer set the cookie.",
							"A request for a hostname that isn't yours is refused, and the server stays off the network unless told otherwise.",
							"The database log goes through slog and never holds parameter values.",
							"A new SQLite file, and the .env that make setup creates, are readable by their owner only.",
							"An error about a malformed .env no longer repeats the line, which may hold a secret.",
							"go-sqlite3 1.14.55 and brotli 1.3.0.",
						),
					}},
					{Title: "1.1: performance", Blocks: []Block{
						UL(
							"Compression costs about a quarter of the CPU time per response, for responses about a fifth larger.",
							"Static files are compressed once instead of on every request.",
							"Prepared statements are kept, which saves about a tenth of the CPU time of a request that queries.",
							"With the cache server down, requests go straight to the database instead of waiting out a timeout per call.",
							"A preloaded page is reused by the click that follows, instead of being fetched twice.",
						),
					}},
					{Title: "1.1: changed", Blocks: []Block{
						UL(
							"main is split into main and run, which closes what it opened in reverse order whichever way it ends.",
							"Configuration errors are reported all at once, and Port must be a number.",
							"air.toml runs templ generate before it builds and reloads the browser on port 7331, and make air now uses it.",
							"The Paginate test no longer depends on the example model, so it stays when you remove the example app.",
							"Every exported name has a doc comment, and the README lists the packages that are building blocks for your app.",
						),
					}},
					{Title: "1.1: the project generator", Blocks: []Block{
						UL(
							"The generated Dockerfile sets ListenHost=0.0.0.0, and the generated CI workflow installs all three browser engines.",
							"Postgres and MySQL projects get the same query log, and Memcached the same circuit breaker as Redis.",
							"With sign-in, web(...) also loads the session and the user, and the per-email limits of the built-in option are capped.",
							"The .env it writes is readable by its owner only.",
						),
					}},
					{Title: "1.0", Blocks: []Block{
						P("The first version: Go, Templ, Tailwind CSS v4 and htmx with Alpine.js (CSP build), CSRF protection, security headers, rate limiting, compression, a layered SQLite and GORM layout, an optional Redis cache, htmx's preload extension, hx-optimistic, and unit, integration and browser tests."),
					}},
					{Title: "Source", Blocks: []Block{
						Links(
							Link{"GOTTH+ changelog", "https://github.com/owenwexler/gotth-plus/blob/main/CHANGELOG.md", "the same list, kept with the template"},
							Link{"create-gotth-plus-app changelog", "https://github.com/owenwexler/create-gotth-plus-app/blob/main/CHANGELOG.md", "what differs in the projects it creates"},
						),
					}},
				},
			},
		},
	},
}
