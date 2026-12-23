# 平台概览

HolaCloud 是一组位于同一个网关 Glue 后面的服务（数据库、函数、文件、日志、容器……）。本节说明这些服务的共同点：项目、凭证、身份、日志和路由。请在阅读各服务的文档之前先阅读本节。

## 一切都属于某个项目

**项目**是所有权的基本单位。你创建的每个资源（数据库、lambda、bucket、logger、容器服务……）都属于创建它的凭证所在的项目，每个 API 密钥也恰好属于一个项目。项目还拥有自己的日志和自己的 host。

每个环境使用一个项目：staging 和 production 是两个独立的项目，各自拥有自己的 API 密钥。

## 一个网关，一个凭证

所有发往平台的流量都经过 Glue：包括服务 host（`<service>.hola.cloud`）和你的项目的 host。Glue 只对请求认证一次，解析出其所属项目，并携带签名身份将请求转发给服务。各服务没有自己的凭证：同一个项目 API 密钥可用于所有服务。

| Host | 服务 |
|---|---|
| `console.hola.cloud` | Web 控制台 |
| `projects.hola.cloud` | Projects API：项目、API 密钥、host 和 router |
| `inceptiondb.hola.cloud` | InceptionDB |
| `lambda.hola.cloud` | Lambda 管理 API |
| `files.hola.cloud` | Files |
| `instantlogs.hola.cloud` | InstantLogs |
| `run.hola.cloud` | Run：API 和 Docker registry |
| `config.hola.cloud` | Config |
| `scheduler.hola.cloud` | Scheduler |
| `queues.hola.cloud` | Queues |
| `kvnode.hola.cloud` | KVNode |
| `glue2.hola.cloud` | Glue2 API：身份公钥、用量 |

凭证有三种：

| 凭证 | 发送方式 | 使用者 |
|---|---|---|
| 浏览器会话 | Cookie，并通过 `X-Project: <project-id>` 选择项目 | 在控制台中操作的用户 |
| 项目 API 密钥 | `Api-Key` 和 `Api-Secret` 标头 | 脚本、CI、`hola` CLI、你的服务器 |
| Workload 凭证 | `Authorization: Bearer holawl1...` | 在 HolaCloud 上运行的代码（lambda、容器） |

```bash
curl "https://instantlogs.hola.cloud/v1/project/logger" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 错误

认证和项目相关的错误在所有服务中都使用相同的 JSON 结构：

```json
{"error": {"code": "project_required", "message": "...", "hint": "...", "docs_url": "...", "request_id": "..."}}
```

| 状态 | 代码 | 含义 |
|---|---|---|
| 401 | `unauthenticated` | 没有凭证，或凭证无效或已过期 |
| 403 | `project_required` | 凭证没有项目（未带 `X-Project` 的会话） |
| 403 | `forbidden` | 凭证属于该项目，但无权执行此操作 |

`code` 是稳定的，因此程序（以及 AI 智能体）可以根据它进行分支处理；`hint` 说明如何修复该错误。

## 本节内容

- [项目、API 密钥和身份](/zh/docs/platform/identity/)：项目 API 密钥、会话、Glue 签名的身份以及资源归属。
- [项目日志](/zh/docs/platform/project-logs/)：每个项目的 logger，包含 lambda、容器和 Glue 的日志。
- [Workload 身份](/zh/docs/platform/workload-identity/)：lambda 和容器如何在不使用 API 密钥的情况下调用平台。
- [路由和静态网站](/zh/docs/platform/routing/)：router、路径前缀、来自 bucket 的静态网站以及容器。

若要以代码形式描述整个项目并用一条命令部署，请参阅 [hola CLI](/zh/docs/cli/)。

## 其他安装

`hola.cloud` 是平台的默认域名。其他安装（例如 staging 平台）使用各自的域名，本文档中的所有 host 都会随之变化：`console.<domain>`、`inceptiondb.<domain>` 等。
