# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (never SSR: the release binary has no Node at runtime)
- Run the dev server: `laravel dev` (or `npm run dev`), at `http://127.0.0.1:8000`. SQLite at `storage/database.sqlite`, `sync` queue, no external services. Fresh clone setup is in `README.md`.
- Build the release binary: `scripts/build.sh` writes `dist/makkas` (macOS arm64; `desktop` build tag).
- Smoke-test the release binary: `scripts/smoke.sh` builds it, runs it from an empty folder outside the repo, and checks what it serves. Run it after touching `internal/datadir`, `prepare_desktop.go`, `public/embed_desktop.go`, or the scripts.
- Vet the release-only code: `go vet -tags desktop ./...` (needs `public/build`, so build the frontend first).
- The release binary keeps everything in its data directory: `data/` beside the binary, or `MAKKAS_DATA_DIR`. It listens on `127.0.0.1:8765`.

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

## Project Rules

- References: `docs/prd.md`, `docs/tax-research-coretax.md`, `docs/embed-frontend-go.md`. Read the relevant ones before planning or changing behavior.
- Stack: Laravel for Go (beta; never upgrade `go.laravel.com` without a dedicated ticket), SQLite stored outside the binary, frontend embedded into the release binary and unpacked into the data directory on start (`docs/adr/0001-single-binary-with-unpacked-assets.md`; background in `docs/embed-frontend-go.md`).
- Tax engine lives in `internal/taxengine`: pure Go, no `go.laravel.com` imports, no I/O, no floats. Rupiah amounts are integers; percentages are basis points (27.5% = 2750).
- Privacy: never ask for, store, or commit real figures, NIK/NPWP numbers, or real tax documents. Use disguised sample numbers in code, tests, tickets, and prompts.
- Every tax rule value must carry a source reference and a verification status (`official`, `secondary`, or `unverified`). Never guess rule numbers, rates, or Coretax menu names; mark unknowns as `unverified` and open a research ticket.
- Research branches stay local; never push `research/*` branches.
