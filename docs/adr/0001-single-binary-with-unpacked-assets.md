---
status: accepted
---

# Ship one release binary that unpacks its frontend into a data directory beside it

Makkas runs on the user's own laptop, so the thing we distribute should be as close to one file as possible. Laravel for Go (`go.laravel.com v0.3.0`) embeds views, migrations and seeders, but reads the Vite manifest and static files from `BasePath/public` on disk only, and offers no `fs.FS` option for them. We therefore embed `public/` into the release binary (behind the `desktop` build tag) and, on every start, unpack it into the data directory when its content hash has changed, create `.env` once with a random `APP_KEY`, run migrations in-process, then serve. There is no separate install step: running the binary is the install.

The data directory defaults to `data/` beside the release binary and can be moved with `MAKKAS_DATA_DIR`. It holds the unpacked `public/`, `.env`, and `storage/` with the SQLite database, because the framework derives both the public and storage paths from one base path and they cannot be split.

## Considered Options

- **Serve assets from memory, never touching disk.** Rejected: it means replacing the `vite` view helper and the Inertia asset version with our own copies of framework logic, which is fragile while the framework is in beta.
- **Ship `public/` and `storage/` beside the binary, as the official deployment guide describes.** Rejected: more files to carry and to keep in sync with the binary.
- **Explicit `install` command.** Rejected: an extra step that fails confusingly when forgotten. Unpacking is skipped when the hash matches, so doing it on every start costs little.
- **OS user directory (`~/Library/Application Support/...`) for data.** Rejected as the default: the user should see and own their tax data, and a folder beside the binary is easy to find, copy and back up. The cost is that the binary cannot live in a read-only location without setting `MAKKAS_DATA_DIR`.

## Consequences

- Updating means replacing the release binary; the data directory survives and migrations plus re-unpacking run on the next start.
- Backups must include `.env` along with `storage/`: losing `APP_KEY` makes framework-encrypted data unreadable. The unpacked `public/` is disposable.
- SQLite runs in WAL mode, so copying only `database.sqlite` while the app runs can lose recent writes.
- Development, tests and the release binary all use SQLite with the `sync` queue, so the app is a single process with no external services. A real background queue would need a worker process to be started alongside the server.
- If the framework later accepts an `fs.FS` for public assets, the unpack step can be dropped without changing the data directory layout for user data.
