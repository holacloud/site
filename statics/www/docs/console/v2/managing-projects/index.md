# Managing Projects and Services

A project owns the resources you create in HolaCloud (databases, lambdas, buckets, Run services, loggers...) and the hosts that serve them. Everything in the console happens inside the selected project.

## Creating and Switching Projects

The project list appears after signing in and whenever no project is selected. **New project** asks for a name and creates the project; you become its owner and it receives a free subdomain. Click any project to switch to it.

The console uses the Projects API with your session, so you can do the same from a script:

```bash
curl -X POST "https://projects.hola.cloud/v0/projects" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"name": "My project"}'
```

`GET /v0/projects` lists your projects. Creating and deleting projects needs a session: project API keys can only read their own project and replace its routers.

## Project Settings

The **Projects API** tab manages the selected project:

- **API keys**: create, rotate and delete the project API keys. See [Managing API Keys](/docs/glue2/v1/api-keys/).
- **Owners**: the users who can work on the project.
- **Domains**: the hosts of the project, including your own domains after verifying them.
- **Routers**: what serves each host and path (lambdas, a static site from a bucket, a Run container or a proxy). See [Routing and static sites](/docs/platform/routing/).

## Services of the Project

The other tabs and the side panel work on the resources of the selected project: InceptionDB databases, lambdas, Config, Files buckets, and the [project logs](/docs/platform/project-logs/) in the bottom panel. What each identity of the project may do is explained in [Projects, API keys and identity](/docs/platform/identity/).
