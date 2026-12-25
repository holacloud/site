# 路由和静态网站

每个项目都有 **host**（其免费子域名以及你自己已验证的域名）和 **router**，router 决定由什么来处理发往这些 host 的每个请求：项目的 lambda、来自 bucket 的静态网站、容器，或另一个 HTTP 服务器。

## Router

Router 包含 `type`、它所服务的 `hosts`、可选的 `paths` 以及 `config`。多个 router 可以通过服务不同的路径来共享同一个 host：

```json
{"routers": [
  {"type": "static",    "hosts": [{"name": "app.example.com"}], "paths": ["/"],
   "config": {"bucket": "bucket-...", "root": "", "index": "index.html", "spa": true}},
  {"type": "lambda",    "hosts": [{"name": "app.example.com"}], "paths": ["/api", "/whoami"], "config": {}},
  {"type": "container", "hosts": [{"name": "app.example.com"}], "paths": ["/svc"], "config": {"service": "api"}},
  {"type": "proxy",     "hosts": [{"name": "other.example.com"}], "config": {"destination": "https://upstream.example"}}
]}
```

| 类型 | 服务内容 |
|---|---|
| `lambda` | 项目的 lambda，按其 method 和 path 匹配。这是默认类型。 |
| `static` | 来自项目某个 bucket 的网站，见下文。 |
| `container` | 项目的某个 Run 服务，见下文。 |
| `proxy` | 另一个 HTTP 服务器，`config.destination`。 |

## 路径

`paths` 是路径前缀；没有 `paths` 等同于 `["/"]`。

- 在每个 host 上，**最长匹配前缀优先**，并按路径段边界匹配：`/api`（或 `/api/`）匹配 `/api`、`/api/` 和 `/api/x`，但绝不匹配 `/apix`。
- 路径**不会被改写**：lambda 和容器看到的是完整路径（`/api/x`，而不是 `/x`）。
- 不匹配任何前缀的请求会收到 `404 {"error":{"code":"not_found",...}}`。
- 当启用了项目登录（`auth.enabled`）时，`/auth*` 是项目的登录入口，优先于路径路由。
- 只有一个位于 `/` 的 router 的 host，其行为与路径功能出现之前完全相同。

保存 router 时会检查以下规则：路径以 `/` 开头，每个 router 最多 20 个路径，每个最多 200 个字符，不能包含 `..`、空格、`?`、`#`、`%` 或 `\`；一个（host, path）组合只能由一个 router 服务（`400 DuplicatedRoute`；`/api` 和 `/api/` 视为同一路径）；host 必须属于该项目（`400 UnknownHost`）。

## 来自 bucket 的静态网站

`static` router 将 bucket 中的文件发布为网站。

| `config` | |
|---|---|
| `bucket` | 必填：项目中的 bucket id |
| `root` | 可选：bucket 内的前缀，例如 `dist` |
| `index` | 索引文档，默认为 `index.html` |
| `spa` | 单页应用设为 `true`；默认为 `false` |

- 只支持 `GET` 和 `HEAD`（其他方法返回 `405`）。
- 文件为 `root` + 请求路径；以 `/` 结尾的路径返回索引文档。包含 `.` 或 `..` 路径段的路径返回 `404`。
- 设置 `spa: true` 时，未找到且最后一个路径段不含 `.` 的路径会返回根索引文档，从而使客户端路由正常工作。否则返回 `404`。
- 响应带有 `Content-Type`（按文件扩展名）、`ETag` 和 `Last-Modified`，对 `If-None-Match`/`If-Modified-Since` 返回 `304`，对 `Range` 请求返回 `206`。HTML 文件和索引文档带有 `Cache-Control: no-cache`；其他文件为 `public, max-age=60`。
- 1 KiB 到 8 MiB 的文本文件（HTML、CSS、JavaScript、JSON、SVG、wasm……）会以 gzip 发送给支持的客户端。在 router 的标头中设置 `Cache-Control: no-transform` 可将其关闭。lambda 和容器的响应不会被压缩。
- Glue 使用项目的只读身份读取 bucket：网站永远无法修改文件。其他项目的 bucket 返回 `404`。

上传同名文件会替换原文件，因此发布网站的新版本就是重新上传其文件。[hola CLI](/zh/docs/cli/) 会替你完成这项工作，并且只上传发生变化的文件。

由 Files 服务（`files.hola.cloud`）直接提供的文件处于沙箱中（`Content-Security-Policy: sandbox`）：上传的 HTML 页面无法在那里运行脚本。请在你自己的 host 上使用 `static` router 发布网站。

### 响应标头

`HeadersOut` 会为 router 的所有响应（包括错误）添加标头。在 `hola.yaml` 中对应 [`static.headers`](/zh/docs/cli/manifest/)。

```json
{"type": "static", "hosts": [{"name": "app.example.com"}], "paths": ["/"], "config": {"bucket": "bucket-123"},
 "HeadersOut": {"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'", "X-Frame-Options": "DENY"}}
```

每个 router 最多 32 个标头、8 KiB。属于传输层、cookie 或平台的标头会被拒绝，返回 `400 ReservedHeader`：`Set-Cookie`、`Content-Length`、`Content-Encoding`、`ETag`、`Connection`、`X-Hola-*`……

## 容器

`container` router 将请求发送到项目的某个 Run 服务。`config.service` 是服务名称，例如 repository `<project-id>/api` 对应 `api`。

Glue 始终会告诉 Run 该请求属于哪个项目（router 所属的项目，绝不会是客户端发送的值），因此 router 永远无法访问其他项目的容器。Glue 还会设置 `X-Holacloud-Service: <service>`，替换客户端发送的任何值。

| 状态 | 代码 | 原因 |
|---|---|---|
| 400 | `invalid_service` | 服务名称不是有效的 repository 名称 |
| 502 | `service_not_found` | 项目中没有该服务 |
| 503 | `service_unavailable` | 服务已暂停或没有正在运行的 deployment |

对于容器 router，会话、API 密钥和 workload 凭证的解析方式与其他任何 router 相同，容器会在 `X-Hola-Identity` 中收到签名身份。

## 使用 API 密钥管理 router

Projects API 在两个操作上接受项目自己的 API 密钥，因此 CI 和 [hola CLI](/zh/docs/cli/) 无需浏览器会话即可部署：

| 端点 | |
|---|---|
| `GET /v0/projects/{project_id}` | 项目，包含其 host 和 router |
| `PATCH /v0/projects/{project_id}/routers` | 替换全部 router：`{"routers": [...]}` |

```bash
curl -X PATCH "https://projects.hola.cloud/v0/projects/project-123/routers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"routers": [{"type": "static", "hosts": [{"name": "app.example.com"}], "paths": ["/"], "config": {"bucket": "bucket-123", "index": "index.html", "spa": true}}]}'
```

- `PATCH` 是完整替换：请发送所有 router，包括没有变化的那些。
- 使用 API 密钥时，router 只能使用已为该项目验证过的 host（`400 UnverifiedHost` 或 `UnknownHost`）。添加域名仍然需要会话：在控制台中添加域名，并通过包含验证令牌的 DNS `TXT` 记录或指向 `hola.cloud` 的 `CNAME` 进行验证。
- 其他项目的密钥会收到 `403`。Projects API 的其他所有端点都会对 API 密钥返回 `403 ApiKeyNotAllowed`，workload 凭证则会被拒绝（`403`）。
