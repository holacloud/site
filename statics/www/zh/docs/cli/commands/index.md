# 命令

通用 flag：`--json`、`--env <name>`、`-m <file>`（默认为 `hola.yaml`）。`hola <command> -h` 会列出每个命令的 flag。

| 命令 | 作用 |
|---|---|
| `hola init [--project n] [--env prod] [--project-id id] [--domain d] [--force]` | 写入一个最小的 `hola.yaml`。未指定 `--project-id` 时，如果已保存 API 密钥，则使用该密钥所属的项目。没有 `--force` 时不会覆盖现有文件。 |
| `hola validate` | 检查清单、文件和占位符。使用 `--json` 时输出 `{"valid","errors","warnings"}`。 |
| `hola login [--domain d] [--browser] [--new-key] [--no-browser]` | [在浏览器中](#%E7%99%BB%E5%BD%95)授权此终端，并将所选项目的 API 密钥保存到 `~/.config/hola/credentials.json`（权限 0600）。 |
| `hola login --api-key k --api-secret-stdin`、`--with-key` | 不使用浏览器，适用于 CI 和脚本：检查在控制台中创建的密钥并保存。`--with-key` 会在终端中询问密钥。 |
| `hola projects create <name> [--domain d] [--no-browser]` | 创建一个由你在浏览器中批准的项目，并保存它的 API 密钥。 |
| `hola logout [--domain d] [--project-id id \| --all]` | 关闭当前文件夹的项目、你指定的项目，或该域名下的所有项目（`--all`）：删除其密钥，并忘记其对应的文件夹。由 `hola login` 在浏览器中创建的密钥也会被吊销。 |
| `hola whoami` | 平台所看到的项目和凭证类型，以及项目由什么决定；如果密钥不属于该环境的项目，会发出警告（退出码 3）。 |
| `hola plan [--prune] [--skip-routers] [--verbose] [--exit-code]` | 读取当前状态并显示差异。使用 `--exit-code` 时，如果有变更则以 10 退出。 |
| `hola deploy [--prune] [--yes] [--skip-routers]` | 应用计划。幂等。 |
| `hola logs [-f] [--source lambda\|run\|glue] [--tail 100] [--since 10m] [--grep re] [--request-id id]` | [项目日志](/zh/docs/platform/project-logs/)。`--json` 每行输出一个 JSON 事件。 |
| `hola pull [--dir .] [--force] [--skip-routers]` | 将项目导出到 `hola.yaml`：lambda（代码和条目）、数据库、集合和索引、静态网站（配置和文件）、bucket、容器（`tag:`）以及 secret 名称。 |
| `hola secrets set NAME [--from-env VAR]`、`list`、`unset NAME` | 保存（从 stdin 或某个变量读取）、列出（已存在或缺失）或删除项目的 secret。永远不会打印值。 |
| `hola open` | 打印项目的 URL（其第一个已验证的 host）。 |
| `hola dev [--port-base 18000] [--platform-bin dir] [--once] [--prune] [--no-watch]` | [本地云](/zh/docs/cli/local-cloud/)。 |
| `hola dev install [--src dir] [--bin dir]` | 为 `hola dev` 构建平台二进制文件。 |
| `hola mcp` | 面向 AI 智能体、基于 stdio 的 MCP 服务器（参见 [AI 智能体和 MCP](/zh/docs/cli/ai-agents/)）。 |
| `hola docs` | 打印面向 AI 智能体的指南。 |
| `hola version` | 版本号。 |

## 登录

```
$ hola login
Your browser is opening this page to authorize this terminal on hola.cloud:

  https://auth.hola.cloud/device#code=BCDF-GHJK

It must show this code:

  BCDF-GHJK
```

代码在 10 分钟后过期，且只能使用一次。只有当你自己刚刚运行了该命令并且代码一致时才授权。通过 SSH 使用时，可以在任何设备上打开该页面。使用 `--json` 时每行输出一个事件：`authorize`（URL 和代码）、`notice`、`logged_in` 或 `created`，以及 `error`。

**每台机器、每个项目一个密钥。** 密钥名为 `hola CLI · <主机名>`，与项目的其他 API 密钥列在一起，你可以在那里删除它。只要这台机器已有的密钥仍然有效，登录就会复用它。如果文件夹已有项目且密钥有效，则无需任何操作：`hola login --browser` 可选择另一个项目，`hola login --new-key` 会创建新密钥并吊销这台机器之前的密钥。

**每个文件夹都会记住自己的项目。** `hola login` 将 `hola.yaml` 所在的文件夹（没有则为当前文件夹）与项目关联。子文件夹会继承该关联，最近的文件夹优先。你的主目录永远不会被关联。命令所用的项目按以下顺序决定：

1. flag、`HOLA_API_KEY` 和 `HOLA_API_SECRET`，以及 `HOLA_DOMAIN`。
2. `hola.yaml`。如果它指定的项目与文件夹的项目不同，则以 `hola.yaml` 为准并发出警告。没有 `project_id` 时使用 `HOLA_PROJECT_ID`。
3. 最近的已关联文件夹。
4. 该域名最近一次 `hola login`。

`hola plan`、`hola deploy` 和 `hola whoami` 会显示项目及其来源。

**`hola logout`** 只关闭当前文件夹的项目（来自 `hola.yaml` 或 `hola login`）。如果文件夹没有项目，则不会关闭任何项目，并会给出提示。它会吊销在浏览器中创建的密钥，并将其从机器上删除。没有网络连接时只会在本地删除，并告诉你在哪里吊销。你手动输入的密钥只会从机器上删除，因为它可能正在别处使用，例如 CI。

在 CI 中（变量 `CI`），`hola login` 从不等待人工操作：请使用 `HOLA_API_KEY` 和 `HOLA_API_SECRET`。

## plan 和 deploy

顺序：数据库 → 集合 → 索引 → bucket → 静态文件 → 其他 bucket → lambda → secret（孤立资源）→ 容器 → router。

计划操作：`create`、`update`、`delete`、`noop`、`orphan`、`missing`（没有值的 secret）和 `skip`（schedule、`--skip-routers`、`hola dev` 中的容器）。

- **数据库、集合、索引**：不存在时创建。定义发生变化的索引会被删除并重新创建。
- **静态文件**：只上传发生变化的文件。
- **Lambda**：按名称创建或更新，只修补发生变化的字段。
- **Router**：`lambda` 和 `static` router 归 `hola` 管理，会被替换为：位于 `static.path` 的一个 `static` router，位于各 lambda 路径字面前缀的 `lambda` router（`/api/patterns/{id}` → `/api/patterns`；没有静态网站时，则是位于 `/` 的单个 `lambda` router），以及每个设置了 `path` 的容器对应的一个 `container` router。它们使用项目的**所有已验证 host**，除非某个不归 `hola` 管理的 router（例如 `proxy`）已经在服务同一路径。不归 `hola` 管理的 router 保持原样。自定义域名需在控制台中添加并验证。
- **孤立资源**（`orphan`）：项目中不在清单里的资源（数据库，以及受管理数据库中的集合和索引、bucket 中的文件、lambda；当存在 `buckets`/`containers` 键时，还包括 bucket 和 Run 服务；容器 secret）。只有使用 `--prune` 时才会删除它们（绝不删除含有文件的 bucket；容器会被停止）。没有终端时，删除操作还需要 `--yes`。
- **孤立资源的路由**：不使用 `--prune` 时，不在清单中的网站和 lambda 会继续提供服务；`plan` 会在 `routes kept` 中列出。即将停止服务的路由列在 `routes that STOP being served` 中（使用 `--json` 时为 `routes.kept` 和 `routes.removed`）。使用 `--prune` 时这些路由也会被移除，即使 bucket 因包含文件而保留。
- **套餐限制**：`deploy` 在做任何更改之前会检查容器是否符合你的套餐，否则以 `plan_limit` 停止。`plan` 也会显示。
- 在终端中且未指定 `--yes` 时，如果有变更，`deploy` 会请求确认。

如果平台在 Projects API 中不接受 API 密钥，`plan` 和 `deploy` 会以 `routers_unavailable` 失败；`--skip-routers` 会部署其他所有内容而不触碰 router。

## pull

- 将 id 替换为占位符（`${db.main}`、`${bucket.site}`），从而导出的代码可以部署到其他环境。如果本地文件的代码在填入占位符后与平台上的代码一致，则保持原样。
- 容器：`tag:` 为已部署的 tag，以及 `port`、`cpu`、`memory`、`path`（来自其 router）和 `env`。Secret 只导出名称。
- 如果已存在 `hola.yaml`，它会**添加**缺失的内容（保留注释和顺序）；不同之处会作为冲突报告，只有使用 `--force` 时才会覆盖。没有 `--force` 时它永远不会覆盖本地文件（存在冲突时退出码为 1）。

## secrets

```sh
hola secrets set API_TOKEN                 # 从 stdin 读取值（在终端中不回显）
printf %s "$TOKEN" | hola secrets set API_TOKEN
hola secrets set API_TOKEN --from-env TOKEN
hola secrets list                          # 已存在或缺失
hola secrets unset API_TOKEN
```

`hola secrets set` 会把值作为该环境项目的 secret 保存在 Glue 中，加密且只写。`NAME` 必须在 `hola.yaml` 的 `secrets:` 中。Lambda 会在 30 秒内通过 `hola.secret("NAME")` 读到新值；容器在下一次 `hola deploy` 时获得它（计划会重新部署容器）。值永远不会出现在输出中。Secret 是按项目的：把同一个 repository 部署到另一个项目时，也需要在那里运行 `hola secrets set`。

## 环境变量

| 变量 | 用途 |
|---|---|
| `HOLA_API_KEY`, `HOLA_API_SECRET` | 项目 API 密钥；优先级高于 `credentials.json`，并且永远不会写入磁盘。 |
| `HOLA_ENV` | 默认环境。 |
| `HOLA_PROJECT_ID` | 没有 `project_id` 的环境所用的项目（选用为它保存的密钥；未设置时，使用当前 API 密钥的项目）。 |
| `HOLA_DOMAIN` | 平台域名（覆盖清单中的域名；用于本地测试）。 |
| `HOLA_PLATFORM_SCHEME` | `https`（默认）或 `http`。 |
| `HOLA_PLATFORM_PORT` | Glue 的端口（默认：无）。 |
| `HOLA_CONFIG_DIR` | 配置目录（默认为 `$XDG_CONFIG_HOME/hola` 或 `~/.config/hola`）。 |
| `HOLA_DOCKER` | 用于 `build`/`image` 的 Docker 二进制文件（默认为 `docker`）。 |
| `HOLA_DEV_BIN` | `hola dev` 的平台二进制文件目录（也是 `hola dev install` 的目标目录）。 |
| `HOLA_SRC` | 供 `hola dev install` 使用的平台 repository 检出目录。 |

CLI 通过 Glue 以 `<service>.<domain>`（`projects`、`lambda`、`inceptiondb`、`files`、`instantlogs` 和 `run`）调用各服务，使用 `Api-Key`/`Api-Secret` 标头；对于 registry `run.<domain>/v2`，则将同一个密钥用作 HTTP Basic 凭证。

## 退出码和错误

错误格式为 `{"code", "message", "hint"}`：使用 `--json` 时输出到 stdout，否则输出到 stderr；当错误来自平台时，还会附带 `status`、`service` 和 `request`。中途失败的 `deploy --json` 会返回 `{"ok": false, "applied": [...], "error": {...}}`。

| 代码 | 含义 |
|---|---|
| 0 | 成功 |
| 1 | 平台错误或意外错误（`routers_unavailable`、`pull` 冲突……） |
| 2 | 用法错误或清单无效（`usage`、`invalid_manifest`、`invalid_template`、`unknown_env`、`missing_secrets`、`plan_limit`、`unknown_secret`、`no_containers`） |
| 3 | 凭证问题（`missing_credentials`、`unauthenticated`、`forbidden`、`project_mismatch`, `access_denied`, `expired_token`, `device_login_unavailable`, `person_required`） |
| 4 | 需要确认（`confirmation_required`：添加 `--yes`；`app_mismatch`：`--replace-app`） |
| 5 | 平台无响应（`network_error`、`dns_error`） |
| 10 | `plan --exit-code` 存在待应用的变更 |
| 130 | 登录被 Ctrl+C 中断 (`interrupted`) |

## 项目中已有另一个应用

每次部署都会把清单的 `project:` 记录在项目中。如果上次部署的是另一个应用，`hola plan` 会首先提示（`--json` 时为 `app.mismatch`），`hola deploy` 会以 `app_mismatch` 停止：通常是项目或 API 密钥不对。要替换那个应用，或在重命名 `project:` 之后，请写明它：`hola deploy --replace-app <已部署的应用>`。仅有 `--yes` 不够。
