# Container and Deployment Contract

FastBlood provides a production-oriented API image. It does not choose a
cloud, registry, rollout controller, secret store, or migration orchestrator for downstream apps.

## Surface Ownership

| Surface | Owner | Contract |
|---|---|---|
| `Dockerfile` | API core | Builds the production image and defines runtime-safe defaults. |
| `go run ./cmd/cli work` | API core | Runs the queue worker, built-in schedules, and selected delivery loops in one process. |
| `go run ./cmd/cli notification:work` | Optional notification starter | Processes durable email deliveries with bounded database leases. |
| `go run ./cmd/cli webhook:work` | Optional webhook starter | Processes signed outbound deliveries with bounded network calls and database leases. |
| Production deployment manifests | Downstream app | Own secrets, network policy, replicas, migrations, rollout, and rollback. |

## Production Image

The image uses a multi-stage Go build and the distroless non-root runtime. The Dockerfile frontend,
Go builder, and distroless runtime use exact readable versions plus immutable multi-platform digests.
OCI labels carry the source, exact revision, version, and runtime-base digest. The image deliberately
does not copy `.env.example` or any `.env` file. Missing production configuration must fail at startup
rather than silently falling back to development values.

Image defaults:

```text
APP_ENV=production
APP_DEBUG=false
SERVER_MODE=release
SERVER_HOST=0.0.0.0
LOG_LEVEL=info
LOG_STDOUT=true
LOG_FILE_ENABLED=false
LOG_JSON=true
```

The image health check executes `/app/cli health:check`, which probes
`http://127.0.0.1:${SERVER_PORT}/health/live` with a two-second deadline. Override the target only
with `HEALTHCHECK_URL` when the process genuinely listens elsewhere.

Build it with `docker build -t my-app .`. It has not been built since this server was copied into
FastBlood, so check it before the first release.

## Production Inputs

A downstream production deployment must inject at least:

- `CORS_ALLOW_ORIGINS`: explicit production browser origins.
- `CORS_ALLOW_HEADERS`: retain `Authorization` and `Organization-Id` when a cross-origin browser
  calls active-organization routes; FastBlood includes both in its default allow-list.
- `DB_DRIVER`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USERNAME`, `DB_PASSWORD`, and a TLS-requiring
  `DB_SSLMODE` when the default database-backed starters remain installed. Budget
  `DB_MAX_OPEN_CONNS` per API, worker, and command replica against PostgreSQL or pooler capacity;
  see [`DATABASE.md`](DATABASE.md). Each API process that serves event streams holds one more
  connection, which cannot use a transaction-mode pooler; see [`REALTIME.md`](REALTIME.md).
- `SERVER_TRUSTED_PROXIES`: only exact ingress/load-balancer IPs or CIDRs when forwarding headers are
  trusted.
- `OPTIONAL_STARTERS`: one identical additive selection for every API replica, migration job, and
  seeder job, plus notification workers and asset cleanup jobs when selected. Omit or set empty when
  no optional starter is enabled.
- Authentication policy when the defaults do not match product requirements:
  `AUTH_SESSION_TTL`, `AUTH_SESSION_IDLE_TIMEOUT`, `AUTH_SESSION_TOUCH_INTERVAL`, and
  `AUTH_SESSION_RETENTION`. Schedule `go run ./cmd/cli auth-session:prune --batch=500`, or run
  `go run ./cmd/cli work` with `SCHEDULER_ENABLED=true`; no authentication signing secret exists.
- Audit retention policy: choose a reviewed cutoff from legal, privacy, security, and storage
  requirements, then schedule bounded `go run ./cmd/cli audit:prune --before=<RFC3339> --batch=500` runs. FastBlood
  never selects or applies a universal audit retention period automatically.
- Asset deployments: `OBJECT_STORAGE_DRIVER=r2` plus the complete R2 secret group, exact provider
  CORS rules for browser PUT/GET, and a short lifecycle rule for `asset-uploads/`. Do not use a
  container filesystem as durable production storage.
- Mail deployments: a complete mail driver and, with `QUEUE_DRIVER=postgres`, a strong
  `MAIL_QUEUE_ENCRYPTION_KEY` and at least one queue worker (`work` or `workflow:work`) with the same
  mail settings. Password-reset, welcome, and invitation mail is delivered by that worker. See
  [`MAIL.md`](MAIL.md).
- Webhook deployments: a strong `WEBHOOK_ENCRYPTION_KEY`, dedicated worker replicas, restricted
  outbound egress, DNS/connection monitoring, and terminal-failure alerting. Never enable insecure
  HTTP or private targets in production.

Keep secrets in the deployment platform's secret store, not in the image, Compose file, repository,
command history, build arguments, or BuildKit metadata. Use secret mounts for build-only credentials.
Keep `/health/live` as the process liveness signal and `/health/ready` as the
traffic-readiness signal. The Docker image health check intentionally uses liveness so a temporary
database outage does not create a restart loop; an orchestrator should remove unready replicas from
traffic based on readiness.

Production logs belong on structured stdout. Collection, retention, rotation, compression, and
external storage are deployment responsibilities; the local file handler is not a production log
shipping system. See [`CONFIGURATION.md`](CONFIGURATION.md) for the typed configuration lifecycle
and [`DATABASE.md`](DATABASE.md) for database startup, pool, TLS, and query measurement ownership.

Run schema migration as an explicit pre-deploy job using the same image and production environment:

```bash
docker run --rm --entrypoint /app/cli <runtime-env-arguments> <image> migrate --force
```

Do not run migrations independently in every application replica. The downstream deployment owns
serialization, failure handling, and rollback policy. Database mutation commands derive production
mode from the validated configuration snapshot; `db:migrate`, `db:rollback`, `db:reset`, and
`db:fresh` require an explicit `--force` in production. `serve --migrate` is rejected in production
because startup replicas are not a migration serialization mechanism. A mismatch in
`OPTIONAL_STARTERS` between the pre-deploy job and serving replicas is a deployment contract
violation: it can produce routes without tables or tables without owning runtime behavior.

## Worker Topology

Background work is the queue worker, the scheduler, and the delivery loops of the selected
starters. The same image runs it in either of two topologies.

| | Single worker | Separate workers |
|---|---|---|
| Processes | One `go run ./cmd/cli work` | `workflow:work`, `notification:work`, `webhook:work`, plus scheduled prune jobs |
| Retention | Built-in schedules inside the worker (`SCHEDULER_ENABLED=true`) | External cron or CronJobs running the `*:prune` commands |
| Choose it when | The deployment is small and one process per concern is overhead | Delivery volume, egress policy, or resource limits differ per loop and each must scale or fail on its own |
| Kubernetes | `components/unified-worker` | `base/worker.yaml` with `components/{notification,webhook,asset,maintenance}` |

```bash
SCHEDULER_ENABLED=true /app/cli work
```

`work` runs only the loops the configuration supports and logs them as `work.started`; see
[`WORKFLOW.md`](WORKFLOW.md#unified-worker) for `--only`, the shutdown contract, and the schedule
table. It needs the same database, secrets, and `OPTIONAL_STARTERS` snapshot as the HTTP replicas,
including the email, webhook, and object-storage settings of every selected starter. Give its
container a termination grace period longer than `QUEUE_WORKER_TIMEOUT` plus 15 seconds, and
restart it when it exits non-zero: one failed loop stops the whole process on purpose.

`work` may run with more than one replica. Row leases keep the queue and delivery loops safe, and
each scheduled prune holds a lease from the [lock capability](LOCK.md), so only one replica runs
it at a time. The lease needs the `locks` table, so run migrations before starting workers.

The topologies can be mixed while migrating. Running `work` together with the separate workers or
the maintenance CronJobs is harmless, because every loop is lease-based and every prune is
idempotent and bounded, but it is redundant: remove one side once the other is verified. Audit
retention is never scheduled in either topology.

The sections below describe each loop and job; they apply to both topologies.

## Notification Worker

When `notification` is selected and any publication requests the `email` channel, deploy the same
image as a separate long-running worker, or let `go run ./cmd/cli work` run the same loop:

```bash
/app/cli notification:work --batch=25 --poll=2s
```

Workers require the same database, email secrets, and `OPTIONAL_STARTERS` snapshot as HTTP replicas.
They may scale horizontally because row leases and lease-token completion prevent concurrent owners
from completing the same attempt. Provider calls are not readiness dependencies for the API
process. Monitor worker exits, terminal failure-code counts, oldest pending age, and processing rows
past lease expiry without logging recipients or notification content. Graceful `SIGTERM` stops new
batches and lets the current provider call obey its bounded context. See
[`NOTIFICATIONS.md`](NOTIFICATIONS.md) for retry, privacy, and removal semantics.

## Asset Cleanup Job

When `asset` is selected, run the same image periodically as a bounded cleanup job, unless
`go run ./cmd/cli work` already runs the `asset:prune` schedule:

```bash
/app/cli asset:prune --batch=100
```

The job requires the same database, R2 secrets, object-storage policy, and `OPTIONAL_STARTERS`
snapshot as HTTP replicas. Provider lifecycle rules on `asset-uploads/` remain defense in depth.
Monitor nonzero failed counts and oldest pending age without logging filenames, object keys, signed
URLs, checksums, or content. See [`ASSETS.md`](ASSETS.md) for lifecycle, recovery, and removal.

## Webhook Worker And Retention

When `webhook` is selected, deploy the same image as a separate long-running worker, or let
`go run ./cmd/cli work` run the same loop:

```bash
/app/cli webhook:work --batch=25 --poll=2s
```

Workers require the same database, encryption key, delivery policy, and `OPTIONAL_STARTERS` snapshot
as HTTP replicas. Row leases and lease-token completion allow horizontal scaling, while endpoint DNS
resolution and bounded receiver calls happen outside claim transactions. Restrict worker egress at
the deployment boundary and monitor oldest pending age, lease expiry, retry/terminal failure codes,
and automatic endpoint disables without logging URLs, DNS answers, payloads, secrets, signatures,
response bodies, or free-form network errors.

Run retention as a bounded scheduled job, unless `go run ./cmd/cli work` already runs the
`webhook:prune` schedule:

```bash
/app/cli webhook:prune
```

Operator replay is explicit through `webhook:replay`; automatic retries and replay preserve the
original message ID. See [`WEBHOOKS.md`](WEBHOOKS.md) for signing, retry, SSRF, privacy, rotation,
and removal semantics.

## Change Checklist

When changing container behavior:

1. Keep image defaults production-safe.
2. Do not copy environment files or credentials into the image.
3. Keep `health:check`, the Docker `HEALTHCHECK`, and actual health routes aligned.
4. Keep request logs visible through container stdout when file logging is disabled.
5. Build and start the image, then run `go run ./cmd/dev check`.
6. Keep digest, material-expectation, OCI-label, CI evidence, and governance updates in one review.
