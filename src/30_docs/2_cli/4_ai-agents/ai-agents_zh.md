# AI 智能体和 MCP

HolaCloud 的设计目标是既能由人操作，也能由 AI 智能体操作：一个凭证、一个清单、一个 CLI，处处使用 JSON，并且错误信息会说明如何修复。

## 面向智能体的文档

- [`/llms.txt`](/llms.txt) 是本站最有用页面的索引，每个页面附有一行说明。
- 文档的每个页面也都提供纯 markdown 版本：在其 URL 后加上 `index.md`，例如 [`/zh/docs/cli/index.md`](/zh/docs/cli/index.md)。
- `hola docs` 会打印一份面向智能体的简明指南（与 MCP 资源 `hola://docs` 的文本相同）。

## 使用 --json 的 CLI

- 始终使用 `--json`：每个命令在 stdout 上输出一个 JSON 文档（`hola logs`：每行一个 JSON 事件）。
- 错误格式为 `{"code", "message", "hint"}`；请按照 `hint` 操作。退出码是稳定的（参见[命令](/zh/docs/cli/commands/)）。
- 没有终端时不会提出任何问题：`deploy` 会直接应用，只有当计划要删除某些内容时才需要 `--yes`。
- 来自 `HOLA_API_KEY`/`HOLA_API_SECRET` 的凭证永远不会写入磁盘。
- 没有用于登录或创建项目的工具：服务器使用哪个项目由人来决定。能够运行命令的智能体可以在后台运行 `hola login --json`，并把 URL 和代码交给你。服务器无需重启即可使用新密钥。

推荐的工作流程：

1. 编辑 `hola.yaml` 及其引用的文件。
2. `hola validate --json`：修复每一个错误。
3. `hola plan --json`：检查 `changes[].action`、`summary` 和 `warnings`，并告诉用户将会发生哪些变更。
4. `hola deploy --json`。
5. `hola plan --exit-code` 必须以 0 退出（没有剩余的变更）。
6. 使用 `hola logs --json --tail 50` 检查 lambda 和容器，使用 `hola open` 获取 URL。

若要先试验变更，请在后台运行 [`hola dev --json`](/zh/docs/cli/local-cloud/)，并针对 `dev` 环境进行工作。

## MCP 服务器

`hola mcp` 是一个 [MCP](https://modelcontextprotocol.io) 服务器（基于 stdin/stdout 的 JSON-RPC 2.0），让智能体可以操作其工作目录（即包含 `hola.yaml` 的目录）对应的项目。它从不提出问题，并且只向 stdout 写入协议内容。

在项目目录中注册它：

```sh
claude mcp add hola -- hola mcp
```

在其他任意客户端中：

```json
{
  "mcpServers": {
    "hola": { "command": "hola", "args": ["mcp"], "env": { "HOLA_ENV": "staging" } }
  }
}
```

工具（结果与 `--json` 的 JSON 相同；错误带有 `isError` 和 `{code, message, hint}`）：

| 工具 | 作用 |
|---|---|
| `hola_validate {dir?}` | `hola validate`，不调用平台。 |
| `hola_plan {dir?, env?, prune?, skip_routers?}` | 计划，与 `hola plan --json` 相同。 |
| `hola_deploy {dir?, env?, prune?, skip_routers?, confirm}` | 应用计划。需要 `confirm: true`（使用 `prune` 删除时同样需要）。 |
| `hola_logs {env?, source?, grep?, request_id?, limit?, since?}` | 最近的事件（默认 100 条，最多 1000 条，长消息会被截短，总计 256 KiB）。不支持 `follow`。 |
| `hola_whoami {env?}` | API 密钥所属的项目，以及它是否与环境匹配（不包含密钥本身）。 |
| `hola_open {env?}` | 项目的 URL（不会打开浏览器）。 |
| `hola_resources {env?}` | Lambda、包含集合和索引的数据库、bucket、容器（状态、tag、`env` 的键和 secret 名称，绝不包含值）、router 和 host。 |
| `hola_db_find {env?, database, collection, filter?, limit?}` | 对某个集合的只读查询（默认 1 个文档，最多 200 个）。`filter` 是一个过滤条件（`{"name": "Ana"}`）或 InceptionDB 的 `find` 请求体（`{"index": "by-id", "value": "x"}`）。 |
| `hola_pull {dir, env?, force?, skip_routers?}` | `hola pull --dir`。 |

资源：`hola://manifest`（`hola.yaml`）和 `hola://docs`（面向智能体的指南）。

## 安全规则

- `dir` 相对于服务器的工作目录，并且必须位于该目录之内，清单中的路径也是如此（否则返回 `path_outside_root`）。只有 `hola_pull` 会写入文件，并且只写入 `dir`。
- 凭证来自 `HOLA_API_KEY`/`HOLA_API_SECRET` 或 `hola login`，与 CLI 相同，并且永远不会出现在响应中。
- 不带 `confirm: true` 的 `hola_deploy` 不执行任何操作（`confirmation_required`）。只有当用户要求删除资源时才使用 `prune`：它会删除计划中的每一个 `orphan`，被删除的数据库或集合中的数据将会丢失。
- 没有用于保存 secret 的工具：值永远不会经过智能体。当计划显示 `missing` 时，由用户在其终端中运行 `hola secrets set NAME`。
- 不归 `hola` 管理的 router（`proxy`……）在列出时不包含其 `config` 或标头。

## 常见错误

| 代码 | 修复方法 |
|---|---|
| `invalid_manifest` | 运行 `hola_validate` 并修复每一个错误（拼写错误会附带行号） |
| `invalid_template` | `${db.x}` 指定的数据库不在 `databases:` 中 |
| `missing_credentials` | `hola login`（由人在浏览器中批准）或 `HOLA_API_KEY`/`HOLA_API_SECRET` |
| `unauthenticated`, `forbidden` | 密钥错误或已被吊销：在 console > project > API keys 中创建一个新密钥 |
| `project_mismatch` | 密钥属于其他项目：修正 `project_id` 或密钥（`hola_whoami`） |
| `confirmation_required` | 部署需要 `confirm: true`（CLI：没有终端时删除需要 `--yes`） |
| `missing_secrets` | 由用户运行 `hola secrets set NAME`（绝不要自己传递值） |
| `deploy_failed` | 容器已退出或探针检查失败：使用 `source: run` 调用 `hola_logs`，修复后重新部署 |
| `dev_not_running` | 在项目目录中启动 `hola dev` |
| `network_error`, `dns_error` | 平台无法访问：检查 `HOLA_DOMAIN`、`HOLA_PLATFORM_SCHEME`、`HOLA_PLATFORM_PORT` |
