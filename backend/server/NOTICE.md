This server comes from FastBuild, https://github.com/fastagi/fastbuild, commit
2dc2884e013326b7f7e388cf23388187ef7d4128 (2026-12-28), MIT license: see LICENSE.

Changed here: no FastBuild names, plugins, project setup, MCP server, Web code or Docker Compose; no
administrator account in the migrations; a database for development in `cmd/dev`; the checks of the
contract and of the package boundaries are Go tests; `make:module` writes into `../api/openapi.yaml`.
