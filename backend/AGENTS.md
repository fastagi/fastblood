
## The server

`server/` is the Go server and `api/openapi.yaml` is the contract between it and the app. Read
`server/AGENTS.md` before you change the server.

- `fastblood dev server` serves the API on http://localhost:8025 with its own database.
- `fastblood add word` gives the server a feature: routes, table, contract and tests, in which people see
  only their own. `--shared`: everyone sees all. `--team`: an organization has them.
- A feature has the same name on both sides: `app/word.blood` and `server/internal/modules/word/`.
- A change to the contract comes first, then the server, then the app.
- The app calls the server with `fx.http`. `fastblood new --template words` shows sign-in and data.
