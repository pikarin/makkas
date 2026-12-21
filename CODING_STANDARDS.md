# Coding standards

Read during review. The rules live in the files below; this file only says where, plus the judgement calls no other file records.

## Sources

- **Go style, naming, comments, file layout, handlers**: `.agents/skills/writing-laravel-go-apps/SKILL.md`, sections 2 to 5. Shipped with the Laravel for Go skeleton; leave it unedited so upgrades stay clean.
- **Tests**: `.agents/skills/testing-laravel-go-apps/SKILL.md`.
- **Project rules** (tax engine boundaries, privacy, rule sourcing): `AGENTS.md`, section "Project Rules".
- **Domain language**: `GLOSSARY.md`. Decisions already taken: `docs/adr/`.

## Judgement calls

- **Glossary avoid-lists bind domain terms.** Flag "build" or "executable" where it names the Release binary; let the ordinary word pass ("the frontend build", "an older build of the assets").
- **Packages that need no running application keep their tests beside them.** `internal/datadir` and the tax engine are tested with plain Go tests in the same folder. `internal/datadir` may use framework helpers that need no application, such as `crypt`; the tax engine imports no `go.laravel.com` at all (`AGENTS.md`). `tests/feature` is for behaviour that needs the application.

## Enforced by CI

`.github/workflows/ci.yml` runs `gofmt`, `go vet` (with and without the `desktop` tag), `go test`, the frontend type and lint checks, and `scripts/smoke.sh`. Review what those cannot see.
