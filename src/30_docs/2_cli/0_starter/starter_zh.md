# 部署你的第一个应用（starter）

本指南会一步步把 [hola-starter](https://github.com/holacloud/hola-starter)（一个小而完整、使用了 `hola` CLI 能部署的所有服务的应用）部署到你的项目中。然后，把同一个 repository 不做任何修改地部署到第二个项目。整个过程大约需要 15 分钟。

## 你会得到什么

一个 repository，包含一个 `hola.yaml` 以及它所指向的代码：

| 服务 | 在 repository 中 | 作用 |
|---|---|---|
| 静态网站（Files + Glue） | `public/` | 页面，从 bucket `site` 提供，位于项目 host 的 `/` |
| Lambda | `api/*.js` | `/api/` 下的 7 个 JavaScript 函数 |
| 数据库（InceptionDB） | `databases.main` | 集合 `messages`，带一个 `map` 索引和一个按日期的 `btree` 索引 |
| Bucket（Files） | `buckets: [exports]` | `POST /api/exports` 把消息复制到其中的一个 JSON 文件 |
| 容器（Run） | `svc/` | 一个用其 `Dockerfile` 构建的 Go HTTP 服务，位于 `/svc/` |
| 项目配置（Glue） | `config:` | `WELCOME`、`APP_NAME`：lambda 中用 `hola.config()`，容器中为环境变量 |
| 项目 secret（Glue） | `secrets: [ADMIN_TOKEN]` | 保护 `DELETE /api/messages`；lambda 中用 `hola.secret()`，容器中为环境变量 |
| 项目日志（InstantLogs） | `console.log(...)` | 用 `hola logs` 读取 |
| 你的用户登录（Glue） | `public/app.js` | `/auth/login`、`/auth/me`、`/auth/logout`，以及 lambda 中的 `auth()` |

starter 的 `hola.yaml` 中没有项目 id，也没有 host：

```yaml
project: hola-starter

environments:
  app: {}                       # the project of your API key (hola login)

static: { dir: public/, path: /, bucket: site }

lambdas:
  - { name: info,            method: GET,    path: /api/info,     file: api/info.js }
  - { name: messages-list,   method: GET,    path: /api/messages, file: api/messages-list.js }
  - { name: messages-create, method: POST,   path: /api/messages, file: api/messages-create.js }
  # ... 4 more

databases:
  main:
    collections:
      messages:
        indexes:
          - { name: by-id,   field: id, type: map }
          - { name: by-date, type: btree, fields: [created_at] }

buckets: [exports]

config:
  APP_NAME: hola starter
  WELCOME: Hello from hola.cloud!
  MAX_MESSAGES: "50"

secrets: [ADMIN_TOKEN]

containers:
  - { name: svc, build: svc/, port: 8080, path: /svc, cpu: 0.25, memory: 64Mi }
```

没有 `project_id` 的环境会部署到当前所用 API 密钥的项目。正因如此，同一份代码可以部署到任意多个项目。

未包含：**schedule**。`hola.yaml` 接受 `schedules:` 部分，但平台目前还没有 cron，所以 `hola plan` 会把 schedule 列为 `skip`，不会部署它们。

## 前提条件

- 一个 HolaCloud 账号：登录[控制台](https://console.hola.cloud/)。
- **Git**。
- **Docker 25 或更高版本**，并处于运行状态。`hola deploy` 会在你的机器上构建 `svc/` 的镜像，并由它自己上传到项目 registry：无需 `docker login`，也无需 `docker push`。
- **Go 1.26 或更高版本**，用于安装 CLI。
- 可选，用于单元测试：**Node.js 20** 或更高版本。

## 1. 安装 hola

```sh
go install github.com/holacloud/hola/cmd/hola@latest
hola version
```

其他安装方式参见 [hola CLI](/zh/docs/cli/)。

## 2. 克隆 starter

```sh
git clone https://github.com/holacloud/hola-starter
cd hola-starter
make check        # hola validate + the unit tests of the lambdas and the container
```

`make check` 可离线运行。没有 Node.js 或 Go 时会跳过相应测试。

## 3. 创建项目和 API 密钥

1. 在[控制台](https://console.hola.cloud/)中点击 **New project**（新建项目），并为它命名，例如 `starter`。新项目会获得一个免费 host（例如 `bright-otter.holacloud.app`），并已启用用户登录。
2. 创建一个**项目 API 密钥**：打开该项目的 **Projects API** 页面（[projects.hola.cloud](https://projects.hola.cloud/)），然后点击 **API Keys** 和 **Generate API Key**。复制 key 和 secret：**secret 只显示一次**。

该密钥只作用于这个项目。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 4. 登录

```sh
hola login            # 询问 API 密钥和 secret（输入 secret 时不回显）
                      # 其他安装：hola login --domain <域名>
hola whoami           # project-... on hola.cloud (apikey, key from file)
```

`hola login` 会检查密钥并将其保存在 `~/.config/hola/credentials.json`（权限 0600）中。永远不要把它提交到 git。在 CI 中，请改用变量 `HOLA_API_KEY` 和 `HOLA_API_SECRET`。

## 5. 保存 secret

应用需要一个 secret：`ADMIN_TOKEN`。`hola.yaml` 中只有它的名称；值由你来保存：

```sh
cp .env.example .env              # .env is git-ignored
$EDITOR .env                      # ADMIN_TOKEN=<a long random value>
make secrets                      # = hola secrets set ADMIN_TOKEN --from-env ADMIN_TOKEN
hola secrets list                 # ADMIN_TOKEN  present
```

也可以不用 `.env` 文件直接输入：`hola secrets set ADMIN_TOKEN` 会从终端读取值，不回显。

Glue 以加密且**只写**的方式保存每个项目的 secret：没有任何 API 会返回它们，它们也永远不会出现在计划或任何输出中。在 secret 有值之前，`hola plan` 会将其显示为 `* secret ADMIN_TOKEN (no value)`，`hola deploy` 会拒绝执行（`missing_secrets`）。

## 6. Plan 和 deploy

```sh
hola plan
```

```text
Plan for app: project-... on hola.cloud
  + database   main
  + collection main/messages
  + index      main/messages/by-id  (map on id)
  + index      main/messages/by-date  (btree on created_at)
  + bucket     site
  + file       app.js  (4056 bytes)
  + file       index.html  (2376 bytes)
  + file       style.css  (1376 bytes)
  + bucket     exports
  + config     APP_NAME
  + config     MAX_MESSAGES
  + config     WELCOME
  + lambda     info  (GET /api/info)
  ...
  + container  svc  (build svc/, at /svc (build-...))
  ~ routers    routers  (... static / ...; lambda /api/exports,/api/info,/api/messages ...; container /svc ...)
20 to create, 1 to update, 0 to delete, 1 unchanged, 0 orphans
```

**检查第一行**：它就是你要部署到的项目。然后：

```sh
hola deploy           # asks for confirmation; --yes skips it
hola plan             # must say: 0 to create, 0 to update, 0 to delete
```

`hola deploy` 会按顺序创建所有内容（数据库、bucket 和文件、配置、lambda、容器，最后是项目 host 的 router），并等待容器运行起来。第二次 `hola deploy` 不会做任何更改。

## 7. 打开应用并检查每项服务

```sh
hola open             # https://<your host>/
scripts/smoke.sh      # checks every service with curl: PASS=13 FAIL=0
```

页面上有一张表格，每项服务一行实时检查，还有一个留言板、导出列表以及容器的响应。手动检查：

```sh
URL=$(hola open); URL=${URL%/}
curl $URL/api/info                 # lambda: config, "admin_token_set": true, your user
curl -X POST -H 'Content-Type: application/json' -d '{"text":"hi"}' $URL/api/messages   # database insert
curl $URL/api/messages             # database query with the btree index, newest first
curl -X POST $URL/api/exports      # writes a JSON file to the bucket exports
curl $URL/api/exports              # lists the bucket
curl $URL/svc/                     # the container: config, secret set, project id
curl $URL/auth/me                  # Glue's login of your users
```

各部分的作用：

- **Lambda** 通过 `hola.fetch("inceptiondb", ...)` 和 `hola.fetch("files", ...)` 调用项目自己的服务：平台会为它们提供项目的凭证，因此代码中没有 API 密钥。`${db.main}` 和 `${bucket.exports}` 会在部署时替换为 id。参见 [JavaScript Runtime](/zh/docs/lambda/v1/runtime/)。
- **容器**以环境变量的形式获得项目的配置和 secret，以及 `PORT`、`HOLA_PROJECT_ID` 和 Run 的其他变量。Glue 把 `/svc/...` 路由给它。
- **你的用户登录**：在页面上点击 **Log in**（`/auth/login?return_to=/`）。Glue 在你项目的 host 上保持会话；`/auth/me` 返回用户，lambda 通过 `auth()` 看到它，因此新消息会以用户的昵称署名。`/auth/logout` 关闭会话。

## 8. 修改配置和 secret

配置不是机密：它保存在 `hola.yaml` 中。修改 `WELCOME` 并查看计划：

```sh
hola plan
#   ~ config     WELCOME  (value changed)
#   ~ container  svc  (env ~WELCOME)
hola deploy
```

Lambda 会在 30 秒内看到新值（`hola.config()` 会缓存它），无需重新部署 lambda；容器会以新的环境重新部署。

要轮换 secret，再保存一次即可：`hola secrets set ADMIN_TOKEN`。Lambda 会在 30 秒内读到新值；容器在下一次 `hola deploy` 时获得它。

```sh
curl -X DELETE -H "Authorization: Bearer $ADMIN_TOKEN" $URL/api/messages    # {"deleted": n}
curl -X DELETE -H "Authorization: Bearer wrong" $URL/api/messages           # 401
```

永远不要把 secret 写进 `config:`、代码或日志行。lambda 通过 `hola.secret()` 读取的值在其日志中显示为 `[secret]`。

## 9. 读取日志

```sh
hola logs                      # the last 100 events of the project
hola logs -f                   # follow
hola logs --source lambda      # console.log / console.error of the lambdas
hola logs --source run         # output of the container
hola logs --source glue        # access log of the project's hosts
```

```text
2026-12-20T13:18:07.862Z info  lambda [ca82f911] message cd24b5a8-... created by anonymous
2026-12-20T13:18:21.228Z warn  lambda [20de07d3] clear refused: wrong admin token
2026-12-20T13:18:57.871Z info  run    [ed2ff008] svc: GET / request req-9a1cf9ba... (1 served)
2026-12-20T13:18:15.241Z info  glue   POST bright-otter.holacloud.app /api/messages 201 127B 1.72ms
```

参见[项目日志](/zh/docs/platform/project-logs/)。

## 10. 把同一个 repository 部署到第二个项目

创建另一个项目及其 API 密钥（第 3 步）。然后在同一份代码中，不修改任何文件：

```sh
hola login                     # the key of the second project: it becomes the default
hola secrets set ADMIN_TOKEN   # secrets are per project
hola deploy
hola open                      # another host, with its own database, buckets and container
```

`hola login` 会保留你登录过的每个项目的密钥。`HOLA_PROJECT_ID` 可以在不重新登录的情况下选择其中一个：

```sh
HOLA_PROJECT_ID=project-<first> hola plan
HOLA_PROJECT_ID=project-<second> hola logs -f
```

设置了 `HOLA_PROJECT_ID`（或 `hola.yaml` 中的 `project_id`）时，另一个项目的密钥会以 `project_mismatch` 失败，而不会部署到那里。

要为项目起固定的名称，可以在你自己的 repository 副本中添加带 id 的环境，并用 `--env` 选择：

```yaml
environments:
  app: {}
  prod:    { project_id: project-... }
  staging: { project_id: project-..., domain: fulldump.net }   # another installation of the platform
```

```sh
hola deploy --env prod
```

在 CI 中，通过变量传入密钥：`HOLA_API_KEY=... HOLA_API_SECRET=... hola deploy --yes`。

## 11. 使用 hola dev 进行本地开发

[hola dev](/zh/docs/cli/local-cloud/) 会在你的机器上运行 HolaCloud（Glue、InceptionDB、InstantLogs、Lambda 和 Files），把 starter 部署到其中，并在你每次保存文件时重新部署：

```sh
HOLA_SRC=<checkout of the platform> hola dev install    # once: builds the platform binaries
hola dev                                                # http://hola-starter.localhost:18000/
```

在另一个终端中：

```sh
hola secrets set ADMIN_TOKEN --env dev
hola deploy --env dev          # deploys again now that the secret has a value
hola logs --env dev -f
NO_CONTAINER=1 scripts/smoke.sh http://hola-starter.localhost:18000/
```

- `hola dev` 目前还不运行容器：计划会把 `svc` 列为 `skip`，在本地 `/svc/` 返回 404。其他一切都能正常工作。
- **Log in** 使用开发登录（`/auth/fake-login`）。
- 编辑 `api/info.js` 并保存：`hola dev` 会在几毫秒内只重新部署这个 lambda。
- 本地数据保存在 `.hola/dev/` 中（已被 git 忽略）；`make clean` 会将其重置。

## 故障排查

| 现象 | 解决方法 |
|---|---|
| `missing_credentials` | `hola login`，或设置 `HOLA_API_KEY` 和 `HOLA_API_SECRET`。其他安装的密钥需要指定域名：`hola login --domain <域名>`，并在环境中写 `domain: <域名>` |
| `project_mismatch` | 密钥属于 `HOLA_PROJECT_ID` 或 `project_id` 之外的另一个项目：用 `hola whoami` 检查 |
| `missing_secrets` | 运行 `hola secrets set ADMIN_TOKEN`，然后重新部署 |
| `docker_not_found`、`docker_failed` | 启动 Docker（25 或更高版本）；错误中包含 docker 的输出 |
| `deploy_failed` | 容器已退出或没有响应：`hola logs --source run`，修复 `svc/` 后重新部署 |
| 页面上某一行显示 `failed` | `hola logs --source lambda`，并且 `hola plan` 必须显示没有变更 |
| `/api/...` 返回 `404` `lambda_not_found` | 没有 lambda 提供该路径（拼写错误、尚未部署或已被删除）：`hola plan` |
| `/api/...` 返回 `500` `lambda_error` | lambda 抛出了异常：`hola logs --request-id <request_id>` |
| `app_mismatch` | 项目中已有另一个应用：检查项目和密钥。若确实要替换它，运行 `hola deploy --replace-app <它的名称>` |
| `secrets_disabled`、`secrets_unavailable` | 该平台安装没有用于 secret 的密钥：请告知其运维人员 |
| `hola plan` 显示了你没有做的变更 | 有人手动修改了项目（控制台或 API）：`hola deploy` 会把它恢复为 `hola.yaml` 所描述的状态 |

## 清理

1. 删除 starter 创建的内容：lambda、数据库（及其数据）、配置、secret 和空 bucket，并停止容器。`scripts/teardown.yaml` 是一个空项目；使用 `--prune` 时，`hola` 会删除所有不在其中的内容：

   ```sh
   hola plan   -m scripts/teardown.yaml --prune      # read it!
   hola deploy -m scripts/teardown.yaml --prune
   ```

   **`--prune` 会删除项目中所有不在清单里的内容**，包括不是 starter 创建的内容：只在专为 starter 创建的项目上使用它。bucket `site` 因为有文件会被保留（hola 只删除空 bucket），容器镜像也会留在 registry 中。
2. 在控制台中删除该项目。它的 host 会立即停止响应。
3. 忘掉它的密钥：`hola logout --project-id project-...`。

## 后续步骤

- [hola.yaml 清单](/zh/docs/cli/manifest/)：所有部分，用于把 starter 改造成你的应用。
- [JavaScript Runtime](/zh/docs/lambda/v1/runtime/)：lambda 能做的一切。
- [路由和静态网站](/zh/docs/platform/routing/)：自定义域名和 router。
- [AI 智能体和 MCP](/zh/docs/cli/ai-agents/)：starter 带有一个供编程智能体使用的 `AGENTS.md`。
