# hola.yaml 清单

`hola.yaml` 位于你的应用 repository 的根目录，描述项目所需的一切。`hola deploy` 会让某个环境与之保持一致。

```yaml
project: secuenciador                 # 逻辑名称（必填）

environments:                         # 至少一个
  staging: { project_id: project-... }
  prod:    { project_id: project-... } # domain：默认为 hola.cloud
  # app: {}                           # 没有 project_id：使用 API 密钥所属的项目

static:                               # 从 bucket 提供的静态网站
  dir: public/                        # 本地目录（必填）
  path: /                             # 提供服务的位置（默认 /）
  spa: false                          # true：未知路径返回索引文档
  bucket: site                        # bucket 名称（不存在时创建；默认 site）
  index: index.html                   # 索引文档（默认 index.html）

lambdas:
  - { name: save, method: POST, path: /api/patterns, file: api/save.js }
  - { name: load, method: GET, path: "/api/patterns/{id}", file: api/load.js }
  # language: javascript（默认）| static-html | static-css | static-js

databases:
  main:                               # 数据库名称
    collections:
      patterns:
        indexes:
          - { name: by-id, field: id, type: map }       # map（默认）| fts: field
          - { name: by-date, type: btree, fields: [created_at], unique: false, sparse: false }

buckets: [uploads]                    # 除 static 使用的 bucket 之外的其他 bucket
queues: [jobs]                        # Queues 队列
kv: [sessions]                        # KVNode 集合

config:                               # 项目的非机密配置，在 git 中进行版本管理
  GREETING: hola
  MODE: prod

secrets: [API_TOKEN]                  # 仅名称：hola secrets set API_TOKEN

containers:                           # Run 服务（Docker）
  - name: api                         # Run registry 中的 repository <project-id>/api
    build: svc/                       # 对该目录执行 docker build……
    # image: nginx:1.27               # ……或者使用一个 Docker 镜像……
    # tag: v3                         # ……或者使用项目 registry 中已有的 tag
    port: 8080                        # 内部端口（默认 8080）
    path: /svc                        # Glue 容器 router（可选）
    env: { MODE: dev }                # 添加到 config 中（并覆盖它）
    cpu: 0.5                          # 默认 0.5
    memory: 512Mi                     # 默认 512Mi（Ki/Mi/Gi、K/M/G 或字节）

schedules:                            # 仅做验证（平台尚无 cron）
  - { name: nightly, cron: "0 3 * * *", call: "lambda:save" }   # 或 http: /path
```

说明：

- 在内联映射中，包含 `{...}` 的路径需要加引号：`path: "/api/patterns/{id}"`（YAML 语法）。
- 相对路径（`file`、`static.dir`、`build`）以 `hola.yaml` 所在目录为起点。
- **未知键**：在顶层是*警告*，因此包含未来新增部分的清单仍可在旧版 CLI 中使用；在已知部分内部则是*错误*，并附带行号（例如 `methd` 这样的拼写错误）。
- 资源通过名称标识：数据库通过其键，集合、索引，bucket 通过 `static.bucket` 或 `buckets`，lambda 通过 `name`，容器通过 `name`（Run 服务 `<project-id>/<name>`）。
- Lambda 不能位于静态路径之下：当 `static.path: /` 时，请将它们放在 `/api/` 之类的前缀下。

## 环境

每个环境都是一个项目（`project_id`），并且可以选择使用平台的另一个安装（`domain`，默认为 `hola.cloud`）。命令所使用的环境为 `--env <name>`，否则为 `HOLA_ENV`，否则为清单中唯一的那个环境。当清单未声明 `dev` 时，`dev` 指 [hola dev](/zh/docs/cli/local-cloud/) 的本地云。

设置了 `project_id` 时，所使用的 API 密钥必须属于该项目：否则命令会以 `project_mismatch` 失败，因此错误的密钥永远不会部署到其他项目。

### 一个 repository，多个项目

`project_id` 是可选的。没有它的环境（`app: {}`）在设置了 `HOLA_PROJECT_ID` 时指向该变量的项目（使用 `hola login` 为其保存的密钥），否则依次指向 `HOLA_API_KEY` 的项目、你运行 `hola login` 的文件夹的项目，或该域名最近一次 `hola login` 的项目。这样，同一个不含 id 的 `hola.yaml` 就可以部署到任何项目：

```sh
hola login                                # choose project 1: this folder uses it
hola deploy
hola login --browser                      # choose project 2: now it uses this one
hola deploy
HOLA_PROJECT_ID=project-<1> hola deploy   # back to project 1, with its stored key
```

`hola plan` 和 `hola deploy` 会在第一行打印目标项目；在终端中，`deploy` 会带上项目 id 请求确认。[部署你的第一个应用](/zh/docs/cli/starter/)就用这种方式把一个 repository 部署到两个项目。

## 静态网站

`static` 将 `dir` 上传到项目的某个 bucket，并通过位于 `path` 的 `static` router 提供服务（参见[路由和静态网站](/zh/docs/platform/routing/)）。只会上传发生变化的文件（根据大小和 SHA-256）。内容类型由扩展名决定。名称以 `.` 开头的文件不会被发布，`.well-known` 除外。

`headers` 添加响应标头，包括错误响应：

```yaml
static:
  dir: public/
  headers:
    X-Frame-Options: DENY
    Content-Security-Policy: "default-src 'self'; frame-ancestors 'none'"
```

存在 `headers` 时，网站只有这些标头（`{}` 会全部移除）；不存在时，保留已有的标头。最多 32 个标头、8 KiB。不接受 `Set-Cookie`、`Content-Length`、`ETag` 以及其他属于平台的标头。

## Lambda

每个 lambda 都有 `name`、`method`、`path`、`file`，以及可选的 `language`。它们按名称创建或更新。`hola` 会将每个 lambda 路径的字面前缀路由到项目的 lambda（`/api/patterns/{id}` → `/api/patterns`）。

### 共享代码

`include` 按顺序将其他文件放在 lambda 代码之前：

```yaml
lambdas:
  - { name: save, method: POST, path: /api/items, file: api/save.js, include: [lib/util.js] }
```

所有内容合成一个脚本：可直接使用 `lib/util.js` 中的函数，无需 `import`；用 `let` 或 `const` 声明的名称不能重复。npm 包请参见 [runtime](/zh/docs/lambda/v1/runtime/)。

### Lambda 代码中的占位符

部署时，每个 lambda 的代码都会被填入该环境的 id：

| 占位符 | 值 |
|---|---|
| `${db.<name>}` | 环境中数据库 `<name>` 的 id |
| `${bucket.<name>}` | bucket `<name>`（`static.bucket` 或 `buckets`）的 id |
| `${env}` | 环境名称 |
| `${config.<KEY>}` | `config` 中 `KEY` 的值（非机密；更推荐在运行时读取的 `hola.config("KEY")`） |

```javascript
var DB = "${db.main}";
hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/patterns:insert", {...});
```

只有这些命名空间是占位符：JavaScript 模板字面量（`` `${name}` ``）保持不变，但 `` `${config.x}` `` 是占位符（如果它是 JavaScript，请写成 `$${config.x}`）。未知名称（`${db.other}`）会导致 `hola validate` 报错。若要写入字面文本 `${db.main}`，请使用 `$${db.main}`。

## 数据库

数据库、集合和索引不存在时会被创建。定义发生变化的索引会被删除并重新创建。索引类型：`map`（单个 `field`，默认）、`btree`（`fields`、`unique`、`sparse`）和 `fts`（对单个 `field` 进行单词搜索）。

## Bucket

`buckets: [uploads, ...]` 会在 `static` 使用的 bucket 之外创建其他 Files bucket（在 lambda 代码中，`${bucket.uploads}` 给出其 id）。当存在 `buckets` 键时（即使是 `buckets: []`），项目中的其他 bucket 都视为孤立资源。`--prune` 只删除空的 bucket：含有文件的 bucket 仍保持孤立状态（计划中显示 `no_prune: true`），必须在控制台中清空。如果没有 `buckets` 键，则不会触碰 `static` 所用 bucket 以外的其他 bucket。

## Queues 和 KVNode

`queues: [jobs]` 创建 [Queues](/zh/docs/queues/) 队列，`kv: [sessions]` 创建 [KVNode](/zh/docs/kvnode/) 集合。存在该键时，不在其中的是孤立资源，`--prune` 只删除空的。队列存放在内存中：服务重启后，下一次 deploy 会重新创建它们。`hola dev` 不运行这些服务。

## 配置和 secret

两者都是**按项目**的，由 Glue 保存：一个项目的值永远不会到达另一个项目，因此同一个 `hola.yaml` 部署到两个项目时可以有两个不同的 secret。

- `config: {KEY: value}` 是**非机密**值，在 git 中进行版本管理。`hola deploy` 将它们保存为项目配置（计划中为 `create`/`update`/`noop`；存在 `config` 键时，项目中不在其中的键是孤立资源，`--prune` 会删除它们）。
  - Lambda 在运行时用 `hola.config("KEY")` 读取它们（参见 [JavaScript Runtime](/zh/docs/lambda/v1/runtime/)）：修改会在 30 秒内生效，无需重新部署 lambda。
  - 容器以环境变量的形式获得它们（容器的 `env` 会覆盖它们）；修改会重新部署容器。
  - `${config.KEY}` 在 lambda 代码中仍然可用，但它会在部署时把值写入代码。
- `secrets: [NAME]` **只声明名称**。值永远不会出现在 `hola.yaml`、计划或任何输出中：由你通过 `hola secrets set NAME` 保存（参见[命令](/zh/docs/cli/commands/)）。Glue 以加密方式（AES-256-GCM）**只写**保存它们：没有任何 API 会返回它们。
  - Lambda 用 `hola.secret("NAME")` 读取它们；容器在下一次部署时以环境变量的形式获得它们。
  - 计划中每个 secret 显示为 `noop`（已存在）或 `missing`；只要有一个是 `missing`，`hola deploy` 就会拒绝执行（`missing_secrets`，退出码 2），并且不做任何更改。存在 `secrets` 键时，项目中不在其中的 secret 是孤立资源。
- 名称：`^[A-Z_][A-Z0-9_]{0,63}$`（`HOLA_*` 保留给平台）；每类最多 200 项，每个值 32 KiB，每个项目 256 KiB。
- 在容器中，优先级从高到低依次为：平台的 `HOLA_*` 变量、Run 的旧版按容器 secret、项目 secret、容器的 `env`、项目配置。

## 容器

每个容器都是一个 Run 服务，即其 registry 中的 repository `<project-id>/<name>`。其镜像来自以下**之一**：

- `build: dir/`：对该目录（及其 `Dockerfile`）执行本地 `docker build`。tag 为上下文的 `build-<hash>`，因此没有变化时既不会构建也不会上传。
- `image: ref`：一个 Docker 镜像（如果本地不存在则拉取）。tag 为 `img-<hash of the reference>`：内容发生变化的可变 tag（`latest`）**不会**被检测到；请使用版本号或 digest。
- `tag: v3`：项目 registry 中已有的 tag（无需 Docker）。这正是 `hola pull` 写入的内容，也是回退到先前版本的方式。

部署时，`hola` 会保存配置（`port`、`cpu`、`memory`、`env` = `config` + `env`；其他 Run 设置如 volume 会保留），并在 tag 变化时使用项目 API 密钥将镜像上传到 `run.hola.cloud`，无需 `docker push` 或 `docker login`。然后它会等待 deployment 进入运行状态，或以 `deploy_failed` 失败（`hola logs --source run` 会显示容器输出）。上传需要 Docker 25 或更高版本。

`env` 的值支持与 lambda 相同的占位符（`${db.main}`、`${bucket.uploads}`、`${env}`、`${config.KEY}`），因此容器无需查找其资源：`env: { DB_ID: "${db.main}" }`。

设置 `path` 时，容器通过 `container` router 在该路径上提供服务（参见[路由](/zh/docs/platform/routing/)）。没有 `path` 时它不会被路由，例如 worker。容器路径必须不同于静态路径和 lambda 前缀。

当存在 `containers` 键时（即使是 `[]`），项目中的其他 Run 服务都视为孤立资源。Run 没有删除服务的 API，因此 `--prune` 会**停止**它们并移除其容器 router。清单中已停止的容器会在下一次部署时恢复。

## Schedule（仅验证）

`schedules: [{name, cron, call: lambda:<name> | http: <path>}]` 会被验证（5 字段 cron 或 `@daily`……，lambda 必须存在），但**不会被部署**：平台目前还没有周期性任务（[Scheduler](/zh/docs/scheduler/) 是一次性延迟任务的队列）。计划中每个 schedule 显示为 `skip`，它不算作变更。

> **schedule 不会运行。** 当 `hola.yaml` 含有 `schedules:` 时，`hola validate`、`hola plan` 和 `hola deploy` 会显示警告。在平台提供 cron 之前，请用外部 cron 调用 lambda。

## 示例

[hola-starter](https://github.com/holacloud/hola-starter) 使用了除 `schedules` 之外的所有部分；[部署你的第一个应用](/zh/docs/cli/starter/)会一步步带你走一遍。

`hola` repository（即将推出）的 `examples/` 目录包含三个完整项目：

- `secuenciador`：一个静态页面、两个 lambda（`POST /api/patterns`、`GET /api/patterns/{id}`）以及一个带索引的数据库；lambda 通过 `${db.main}` 获取数据库 id。
- `calculadora`：一个静态页面和一个 lambda（`POST /api/calc`）。
- `tablon`：一个静态页面、一个读取 `config` 和 `${bucket.tablon-adjuntos}` 的 lambda、一个额外的 bucket，以及一个 Go 容器（`build: notas/`，位于 `/notas`），带有 `config`、`env` 和 secret `ADMIN_TOKEN`。
