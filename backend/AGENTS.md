
## The server

`server/` is the Go server and `api/openapi.yaml` is the contract between it and the app. Read
`server/AGENTS.md` before you change the server.

- `fastblood dev server` serves the API on http://localhost:8025 with its own database.
- A feature has the same name on both sides: `app/word.blood` and `server/internal/modules/word/`.
- A change to the contract comes first, then the server, then the app.
- The app has no way to call the server yet. Work that needs it waits for FastBlood.
