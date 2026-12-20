# Site Pages Review

Scope: source content under `src/*`. Review English pages first. Spanish and Chinese pages are synchronized only after the English source page is corrected.

Status columns:
- `Audited`: checked against the service implementation or site generator.
- `Fixed EN`: English source corrected when the audit found wrong or invented content.
- `Synced ES/ZH`: Spanish and Chinese sources updated from the corrected English page.

## General Pages

| Page | Source | Audited | Fixed EN | Synced ES/ZH | Notes |
|---|---|---:|---:|---:|---|
| Home | `src/home_en.html` | yes | yes | partial | Removed unsupported SLA/support/regions/compliance/AI claims in EN/ES and false metrics in ZH. |
| Pricing | `src/20_pricing/pricing_en.html` | yes | yes | yes | EN/ES now state pricing is not published yet; no ZH source exists. |
| Docs index | `src/30_docs/docs_en.md` | yes | yes | yes | Service descriptions aligned with audited behavior in EN/ES/ZH. 2026-12-20: Platform and hola CLI sections; Glue2, Run and InstantLogs descriptions updated. |
| llms.txt | `src/llms.txt` | yes | yes | n/a | 2026-12-20: index for AI agents, links to the `index.md` (markdown) version of the key pages. |

## Service Landings

| Service | Source | Audited | Fixed EN | Synced ES/ZH | Notes |
|---|---|---:|---:|---:|---|
| InceptionDB | `src/50_inceptiondb/inceptiondb_en.html` | yes | yes | yes | Quick start rewritten (2026-10-28): base URL inceptiondb.hola.cloud and credentials from environment variables, verified against the API. |
| InceptionDB Introduction | `src/50_inceptiondb/10_introduction/introduction_en.html` | yes | yes | n/a | Added basic implementation-backed introduction. |
| Lambda | `src/51_lambda/lambda_en.html` | yes | yes | yes | Corrected to JavaScript/static assets and real `/api/v0/lambdas` model. |
| Files | `src/52_files/files_en.html` | yes | yes | yes | Corrected to buckets/files REST model and real auth/header shape. |
| Config | `src/53_config/config_en.html` | yes | yes | yes | Corrected to v1 user config and v0 entries model. |
| Logs | `src/54_logs/logs_en.html` | yes | yes | yes | Corrected landing auth and ingest example; feature copy still needs deeper docs alignment. |
| Queues | `src/55_queues/queues_en.html` | yes | yes | yes | Corrected to simple Tailon queue endpoints. |
| Scheduler | `src/56_scheduler/scheduler_en.html` | yes | yes | yes | Corrected to delayed tasks, leases, snapshots, and real endpoints. |
| KVNode | `src/57_kvnode/kvnode_en.html` | yes | yes | yes | Corrected to collections/keys API; removed Raft/TTL claims. |
| Console | `src/58_console/console_en.html` | yes | yes | yes | Corrected landing to current console UI/fake API/version endpoint. |
| Glue2 | `src/59_glue2/glue2_en.html` | yes | yes | yes | Corrected quick start to real gateway diagnostics; feature copy still needs deeper docs alignment. |
| HolaMail | `src/60_holamail/holamail_en.html` | yes | yes | yes | Corrected to basic SMTP test server and removed HTTP send API. |
| Run | `src/61_run/run_en.html` | yes | yes | yes | Corrected to repository console API and push-oriented registry subset. |

## Documentation Groups

| Service | Source Group | Audited | Fixed EN | Synced ES/ZH | Notes |
|---|---|---:|---:|---:|---|
| InceptionDB | `src/30_docs/10_inceptiondb/**/*_en.md` | yes | yes | yes | Rewritten 2026-10-28: base URL https://inceptiondb.hola.cloud (api.hola.cloud does not answer), examples read INCEPTIONDB_DATABASE/API_KEY/API_SECRET, new Querying, Indexes and API keys guides, removed insertStream/insertFullduplex and internal endpoints. Every curl was run against the API and its documented response compared; ES/ZH share the same code blocks. |
| Lambda | `src/30_docs/20_lambda/**/*_en.md` | yes | yes | yes | Corrected auth, language/model fields, run/mux methods, and removed unsupported runtime/env/status claims. |
| Files | `src/30_docs/30_files/**/*_en.md` | yes | yes | yes | Corrected REST model, auth, bucket/file schemas, and removed S3/SLA/versioning/range claims. |
| Config | `src/30_docs/40_config/**/*_en.md` | yes | yes | yes | Corrected v0 Thing and v1 user config models; removed hierarchy/versioning/rollback claims. |
| Logs | `src/30_docs/50_logs/**/*_en.md` | yes | yes | yes | Corrected auth modes, raw/framed ingest, regex/follow, stats, and no retention claims. |
| Queues | `src/30_docs/60_queues/**/*_en.md` | yes | yes | yes | Corrected Tailon in-memory queue endpoints, NDJSON reads, and unsupported delete/list-clients notes. |
| Scheduler | `src/30_docs/70_scheduler/**/*_en.md` | yes | yes | yes | Corrected delayed task queue contract, leases, labels, responses, SSE snapshots, and errors. |
| KVNode | `src/30_docs/80_kvnode/**/*_en.md` | yes | yes | yes | Corrected collection/key API, auth behavior, replication commands, responses, and SDK names. |
| Console | `src/30_docs/90_console/**/*_en.md` | yes | yes | yes | Corrected fake API routes and version endpoint; removed invented `/api/v1` project/session docs. |
| Glue2 | `src/30_docs/100_glue2/**/*_en.md` | yes | yes | yes | Corrected gateway diagnostics, auth headers, stats/status shapes, and API key scope docs. |
| HolaMail | `src/30_docs/110_holamail/**/*_en.md` | yes | yes | yes | Corrected to basic SMTP listener; removed HTTP API/STARTTLS/AUTH/templates/tracking claims. |
| Run | `src/30_docs/120_run/**/*_en.md` | yes | yes | yes | Corrected console API payloads and push-oriented registry subset; removed invented run/container endpoints. |

## Platform and CLI (2026-12-20)

Written from the READMEs of the F1-F4 branches: glue2 `feat/f4-routes` (`serviceglue/README.md`, `serviceprojects/README.md` and code, `holaidentity/README.md`), lambdas `feat/f2-workload-token`, run `feat/f4-service-routing` (`README.md`, `gateway/README.md`), instantlogs-saas `feat/f1-project-identity`, files `feat/f4-static`, hola `main` (`README.md`, `AGENTS.md`).

| Page | Source Group | Audited | Fixed EN | Synced ES/ZH | Notes |
|---|---|---:|---:|---:|---|
| Platform overview | `src/30_docs/1_platform/platform_*.md` | yes | new | yes | Projects, credentials, service hosts, uniform errors. |
| Projects, API keys and identity | `src/30_docs/1_platform/1_identity/` | yes | new | yes | F1: project API keys, sessions + `X-Project`, `X-Hola-Identity`, ownership per service, legacy resources. |
| Project logs | `src/30_docs/1_platform/2_project-logs/` | yes | new | yes | F2: `logger-project-<id>`, lambda/run/glue events and metadata, `/v1/ingest`. |
| Workload identity | `src/30_docs/1_platform/3_workload-identity/` | yes | new | yes | F2: `holawl1`, `hola.url/token/fetch`, container `HOLA_*` and `HOLA_TOKEN_URL`. |
| Routing and static sites | `src/30_docs/1_platform/4_routing/` | yes | new | yes | F4: router `paths`, `static`, `container`, Projects API with API keys. |
| hola CLI | `src/30_docs/2_cli/**` | yes | new | yes | F4: manifest, commands, `hola dev`, MCP. Repository not published yet: install marked as coming soon. |
| Glue2 overview, architecture, authentication, API keys | `src/30_docs/100_glue2/...` | yes | yes | yes | Signed identity instead of `X-Glue-Authentication`; API keys on `projects.hola.cloud` with a session. The V0 admin endpoints and the API reference were not re-audited. |
| Lambda, InstantLogs, Files, Run overviews | `src/30_docs/{20_lambda,50_logs,30_files,120_run}/*_*.md` | yes | yes | yes | Project ownership, runtime, project logger, static websites; Run overview rewritten (the `/api/console` API no longer exists). The getting-started guides and API references of these services still use `X-Glue-Authentication`, `api.hola.cloud` and (Lambda) an invented runtime: pending. |

## Audit Sources

| Service | Implementation Source |
|---|---|
| InceptionDB | `../inceptiondb/`, `../inceptiondb-saas/` |
| Lambda | `../lambdas/` |
| Files | `../files/` |
| Config | `../config/` |
| Logs | `../instantlogs-saas/`, `../instantlogs/` |
| Queues | `../tailon/` |
| Scheduler | `../scheduler/` |
| KVNode | `../kvnode/` |
| Console | `../console/`, `../run/` |
| Glue2 | `../glue2/` |
| HolaMail | `../holamail/` |
| Run | `../run/` |
