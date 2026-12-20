# Documentation

Welcome to the HolaCloud documentation. Here you will find guides and API references for the services in the platform.

## Getting Started

If you are new to HolaCloud, start with the [Platform overview](/docs/platform/): every resource belongs to a project, one project API key works with every service, and Glue routes the hosts of your project to your lambdas, static sites and containers. Then use the [hola CLI](/docs/cli/) to describe your project in a `hola.yaml` file and deploy it with one command.

**New here?** [Deploy your first app](/docs/cli/starter/) takes about 15 minutes: clone a starter repository that uses every service (static site, lambdas, database, bucket, container, configuration, secrets, logs and user login) and deploy it to your project.

Each service below has its own getting-started guide, conceptual documentation, and API reference with endpoint details, request examples, and error codes. Some services are still evolving, so the API reference should be read together with the current implementation-backed notes.

## Platform

### [Platform overview](/docs/platform/)
Projects, credentials, the signed identity, uniform errors and the hosts of the services.

### [Projects, API keys and identity](/docs/platform/identity/)
Project API keys, sessions, the identity that Glue signs for every request, and who owns each resource.

### [Project logs](/docs/platform/project-logs/)
The logger of every project, with the logs of lambdas, containers and Glue's access log.

### [Workload identity](/docs/platform/workload-identity/)
How lambdas (`hola.fetch`) and containers (`HOLA_TOKEN_URL`) call the platform without API keys.

### [Routing and static sites](/docs/platform/routing/)
Routers with path prefixes, static websites from a bucket, container routers and the Projects API with API keys.

### [Deploy your first app (starter)](/docs/cli/starter/)
Step by step: clone hola-starter, create a project, log in, plan, deploy, check each service, secrets, logs, a second project and local development.

### [hola CLI](/docs/cli/)
Projects as code: the `hola.yaml` manifest, `plan`/`deploy`, logs, a local cloud with `hola dev` and an MCP server for AI agents.

## Services

### [InceptionDB](/docs/inceptiondb/)
NoSQL document database. Store and query JSON documents with dynamic schema, collections, and indexes. Ideal for applications that need flexible data models.

### [Lambda](/docs/lambda/)
Function execution platform. JavaScript functions and static assets served on the routes of your project hosts.

### [Files](/docs/files/)
File storage API. Upload, download, list, inspect, and delete files organized in buckets.

### [Config](/docs/config/)
Configuration API. Project configs of named string entries (v0) and per-user preferences (v1).

### [InstantLogs](/docs/logs/)
Real-time log ingestion and streaming. Every project has its own logger; collect raw or framed logs, filter with regular expressions, and stream events.

### [Tailon](/docs/queues/)
Message queue API. Per-project in-memory queues: write JSON messages and read them as newline-delimited JSON.

### [Scheduler](/docs/scheduler/)
Delayed task queue. Enqueue one-off delayed tasks, reserve them with leases, and stream scheduler snapshots.

### [KVNode](/docs/kvnode/)
Per-project key-value store: collections of JSON values with versioned writes.

### [Console](/docs/console/)
The web console: projects, API keys, hosts and routers, and a tab per service.

### [Glue2](/docs/glue2/)
The gateway in front of every service: authenticates each request once (sessions, project API keys, workload credentials), signs the caller identity, routes hosts and paths, and writes the access log of each project.

### [Holamail](/docs/holamail/)
Basic SMTP test server. Accepts and logs SMTP messages for testing and development.

### [Run](/docs/run/)
Docker containers: a push to the project registry deploys, and the container is served by a `container` router. Deploy, roll back, stop and resume services, with config, secrets and volume backups.

## API Reference

Each service includes an API reference section with:

- Endpoint descriptions and HTTP methods
- Authentication requirements
- Request and response examples in JSON
- Error code tables
- `curl` examples for every endpoint

Browse the sidebar to navigate to any service or use the product links in the top navigation.
