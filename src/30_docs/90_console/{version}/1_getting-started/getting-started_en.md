# Getting Started with the Console

The Console is the web interface of HolaCloud. It shows the services of a project side by side: its databases, lambdas, configuration and files, the settings of the project and its live logs.

![Console Dashboard](/img/console.png)

## Logging In

Open [https://console.hola.cloud](https://console.hola.cloud) and sign in with Google or GitHub. The session is kept in a cookie for the HolaCloud hosts, so the interfaces of the services embedded in the console use it too.

## Choosing a Project

After signing in you see your projects. If you have none, the console asks for a name and creates the first one. Click a project to open it: its id goes into the URL of the console, and every request the console makes carries it in the `X-Project` header.

## Working with the Project

- The **side panel** lists the databases (expand one to see its collections), the buckets and the lambdas of the project. Click one to open it in a new tab.
- The fixed **tabs** embed InceptionDB, Lambdas, Config, Files and the Projects API for the selected project.
- The **logs panel** at the bottom streams the [project logs](/docs/platform/project-logs/); collapse it with its arrow.

## Using the APIs

Everything the console does goes through the public APIs of each service. To automate it, create a project API key in the **Projects API** tab and call the services directly:

```bash
curl "https://inceptiondb.hola.cloud/v1/databases" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

See [Projects, API keys and identity](/docs/platform/identity/).
