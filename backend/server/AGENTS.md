# Server

Go with Gin, GORM, Wire and PostgreSQL. Go module: `app.local/server`. Run commands in this folder.

| To | Run |
|---|---|
| Serve on http://localhost:8025, with its own database | `go run ./cmd/dev` |
| Add a feature | `go run ./cmd/dev add word`: people see only their own (`--shared`: everyone sees all, `--team`: an organization's) |
| Regenerate after adding a module or migration | `go run ./cmd/dev sync` |
| Test one package against a database | `go run ./cmd/dev test ./internal/modules/word` |
| Check everything | `go run ./cmd/dev check` |
| See the routes | `DB_ENABLED=false go run ./cmd/cli route:list` |

## Where things are

- `internal/modules/<name>/`: one feature, flat files: `routes` `handler` `dto` `service` `repository` `model` `provider`.
- `internal/domain/<name>.go`: its entity, errors and interfaces. Standard library only.
- `internal/capabilities/`: AI, mail, storage, queue, locks. `internal/infra/`: how they are built.
- `internal/starter/defaults.go`: which modules exist. `OPTIONAL_STARTERS` in `.env`: which optional ones are on.
- `database/migrations/`: SQL. `../api/openapi.yaml`: the contract with the app.
- `docs/`: one file per subject. Read only the one you need; `docs/ADDING_MODULE.md` for a new feature.

## Rules

- Change `../api/openapi.yaml` first, then the server. A test compares both.
- `handler` reads the request and answers, `service` decides, `repository` talks to the database.
- Data of a person: every query names the owner, and a test asks for it as someone else.
- Never edit a migration that others have run. Add a new one.
- Never edit `internal/wiring/wire_gen.go`. Run `sync`.
- Settings come from `internal/infra/config`, listed in `.env.example`. No secrets in code, logs or git.
