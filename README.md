# Makkas

A personal income tax (PPh) reporting helper for Indonesian individuals that runs entirely on the user's own device. Nothing leaves the machine: the application is one file, and the user's records sit in a folder beside it.

Built with [Laravel for Go](https://laravel.com/go/docs) (beta), Inertia, React, TypeScript and Tailwind, on SQLite.

Two terms from [`GLOSSARY.md`](GLOSSARY.md) are used throughout:

- **Release binary**: the single file a user receives and runs as the application.
- **Data directory**: the one folder that holds everything belonging to a user: their records, their settings, and their secret key.

## Development

You need Go 1.27 or later, a Node.js version that `package.json` accepts under `engines` (22.18 or later in the 22 line, 24.11 or later in the 24 line, or 26 and up), and Git. The [`laravel` CLI](https://laravel.com/go/docs/installation) is optional: without it, run `go run . key:generate` and `go run . migrate` in place of the `laravel` commands below, and `npm run dev` in place of `laravel dev`.

From a fresh clone:

```shell
cp .env.example .env
laravel key:generate
laravel migrate
npm ci
laravel dev
```

Then open <http://127.0.0.1:8000>. `npm run dev` starts the Go server (rebuilt on every `.go` or `.env` change) and Vite together.

Development needs no external services. The database is SQLite at `storage/database.sqlite`, created by `laravel migrate`, and queued jobs run inline (`QUEUE_CONNECTION=sync`).

Checks, all of which CI (`.github/workflows/ci.yml`) runs on every pull request:

```shell
go test ./...
go vet ./...
gofmt -l .
npm run types:check
npm run check
scripts/smoke.sh
go vet -tags desktop ./...   # after the smoke test: it needs public/build
```

Conventions for contributors and coding agents are in [`AGENTS.md`](AGENTS.md) and [`CODING_STANDARDS.md`](CODING_STANDARDS.md).

## Release

### Build

```shell
scripts/build.sh
```

This builds the frontend, embeds it, and writes the release binary to `dist/makkas`. It currently targets macOS on Apple silicon only.

`scripts/smoke.sh` does the same build, then runs the release binary from an empty folder outside the repository and checks that it serves the health route and a built asset, listens on `127.0.0.1` only, and creates its data directory correctly.

### Run

Copy `dist/makkas` to any folder you can write to and start it:

```shell
./makkas
```

Then open <http://127.0.0.1:8765>. There is no install step. On every start the release binary creates or refreshes its data directory, runs any pending database migrations, and serves.

Do not start it from inside a Go module, such as `dist/makkas` in this repository. The framework takes its root from the nearest `go.mod` above the working directory, so it would use the repository as its root: variables in the repository's `.env` that the data directory's `.env` does not set are exported into the process, and `key:generate` would read and write the repository's `.env`. Settings still come from the data directory. Copy the release binary out of the repository first, as `scripts/smoke.sh` does.

### The data directory

By default the data directory is `data/` beside the release binary. To keep it elsewhere, for example when the release binary lives in a read-only location, set `MAKKAS_DATA_DIR`:

```shell
MAKKAS_DATA_DIR=~/Documents/makkas-data ./makkas
```

It holds:

| Path | What it is |
|---|---|
| `.env` | Settings and the secret `APP_KEY`, written once on first start. |
| `storage/` | The SQLite database, stored files and logs. |
| `public/` | The frontend, unpacked from the release binary. Disposable. |

The port is `8765`, bound to `127.0.0.1` so other devices on the network cannot reach it. To change the port, edit `SERVER_PORT` and `APP_URL` in the data directory's `.env`. Leave `SERVER_HOST` alone.

### Update

Replace the release binary with the new one and start it. The data directory stays where it is; the next start runs new migrations and unpacks the new frontend.

### Back up

Quit Makkas first, then copy `storage/` and `.env` from the data directory. Both are needed: without the `APP_KEY` in `.env`, data the framework encrypted cannot be read. Copying only `database.sqlite` while Makkas is running can lose recent writes, because SQLite keeps them in separate `-wal` and `-shm` files.

## Further reading

- [`docs/prd.md`](docs/prd.md): what the product is for (Indonesian).
- [`docs/adr/0001-single-binary-with-unpacked-assets.md`](docs/adr/0001-single-binary-with-unpacked-assets.md): why the release binary unpacks its frontend into a data directory.
- [`docs/embed-frontend-go.md`](docs/embed-frontend-go.md): the research behind that decision, with the framework facts it rests on (Indonesian).
- [`docs/tax-research-coretax.md`](docs/tax-research-coretax.md): tax rules and Coretax research (Indonesian).

## License

See [`LICENSE.md`](LICENSE.md).
