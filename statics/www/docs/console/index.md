# Console

The Console is the web interface of HolaCloud, at [https://console.hola.cloud](https://console.hola.cloud). It brings together the interfaces of the services of a project in one place: databases, lambdas, configuration, files and the project itself, with the live logs of the project underneath.

![Console Dashboard](/img/console.png)

## Features

### Projects
After signing in with Google or GitHub, you see your projects and can create new ones. Everything you open afterwards acts on the selected project: the console sends the project with every request (`X-Project`).

### Resources of the project
The side panel lists the InceptionDB databases (with their collections), the Files buckets and the lambdas of the project. Each one opens in its own tab.

### Service tabs
Fixed tabs embed the interface of each service for the selected project: **InceptionDB**, **Lambdas**, **Config**, **Files** and **Projects API**. The last one manages the project: hosts and domains, routers, owners and API keys.

### Live logs
The bottom panel streams the [project logs](/docs/platform/project-logs/) from InstantLogs: the output of lambdas and containers and the access log of Glue.

## Next steps

- [Getting started](/docs/console/v1/getting-started/)
- [Managing projects](/docs/console/v1/managing-projects/)
