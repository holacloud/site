# Run

Run 是 HolaCloud 的容器服务。你的服务是项目 registry 中的一个 Docker repository：完整 push 任意 tag 即可将其部署到生产环境。在新版本于其内部端口上接受 TCP 连接并在稳定期内保持健康之前，旧版本会继续提供服务；如果新版本失败，则保留旧版本。

## 快速入门

1. 使用项目 API 密钥向 registry 进行认证：

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

2. 用一条命令构建并 push 你的镜像：

```bash
docker build --push -t run.hola.cloud/<project-id>/my-app:latest .
```

repository 的第一段是项目 id：push 会在该项目中创建服务 `<project-id>/my-app` 并部署它。Glue 验证 API 密钥，registry 只允许它 push 和 pull `<project-id>/...`。镜像及其层会一直保留，直到你在控制台中删除它们。

默认情况下，容器必须监听 8080 端口（`PORT` 被设置为内部端口）。

## 项目和路由

- 服务属于其 repository 所在的项目。一个项目可以拥有多个服务（`<project-id>/api`、`<project-id>/web`）。
- 项目的 host 通过 Glue 的 `container` router（`{"type": "container", "paths": ["/svc"], "config": {"service": "my-app"}}`）访问服务，因此多个服务可以按路径共享一个 host。参见[路由和静态网站](/zh/docs/platform/routing/)。
- 容器的 stdout 和 stderr 会以 `source: run` 写入[项目日志](/zh/docs/platform/project-logs/)。
- 每个容器都会收到 `HOLA_PROJECT_ID`、`HOLA_DEPLOYMENT_ID`、`HOLA_SERVICE`、`HOLA_DOMAIN`、`HOLA_API_URL`，以及在启用时收到 `HOLA_TOKEN_URL` 和 `HOLA_METADATA_SECRET`，用于获取 workload 凭证并在不使用 API 密钥的情况下调用平台。参见 [Workload 身份](/zh/docs/platform/workload-identity/)。

## 配置

在控制台中，每个服务都有：

- **内部端口**（默认 8080）和**就绪探针**：在提升为正式版本之前，候选版本必须在内部端口上接受 TCP 连接，并对 `/` 上的有效 HTTP 请求作出响应。
- **资源**：CPU、内存、镜像配额；TCP 等待、稳定和排空时间。
- **环境变量**、**配置文件**（以只读方式挂载）和 **volume**。
- **Secret**：API 永远不会返回其值（只返回名称）的环境变量；它们在创建容器时注入。
- **镜像**：无限期保留，需手动删除（正在被某个 deployment 使用的镜像无法删除）。

每项设置都会将**已应用**的值（当前活动版本）与**期望**的值进行比较；**Deploy changes** 会应用这些变更，下一次 push 也会应用。

## 容器如何停止

部署新版本时，新版本接收流量，旧版本最多有 `drain_seconds`（默认 30）秒来完成未结束的请求，然后收到 `SIGTERM`。在 `SIGKILL` 之前，它有 **10 秒**来关闭连接并保存内存中的数据。停止应用或删除其项目会立即发送 `SIGTERM`；紧急暂停则会直接终止，不等待。

- 请处理 `SIGTERM`，并在 Dockerfile 中使用 `exec` 形式（`CMD ["./app"]`）：使用 `CMD ./app` 时，信号由 shell 接收，而不是你的应用。
- 应用在关闭期间写出的内容可在 `hola logs` 中看到。
- 在此期间，两个版本可能同时使用同一个 volume。
- 如果关闭时需要 `HOLA_TOKEN_URL` 的凭证，请提前获取：正在停止的容器无法获得新凭证。

## WebSocket

无需配置即可使用。平台不会关闭空闲连接，但考虑到中间网络，请大约每 30 秒发送一次 ping。部署时，已打开的连接会持续到排空结束且应用停止：收到 `SIGTERM` 时请发送关闭帧。客户端必须始终能够重连，并逐渐延长等待时间。`X-Hola-Identity` 只在连接时检查：退出登录不会关闭 WebSocket。

## 客户端地址

请从 Glue 设置的 `X-Real-Ip` 读取。`X-Forwarded-For` 的第一个值由客户端决定。

## 操作

- **历史记录**：每个 deployment 都会保存其 digest 和一份配置副本，因此**回滚**会同时恢复两者（但绝不恢复 volume 中的数据）。
- **紧急情况**：**Suspend now** 会移除路由、停止容器并阻止 push，直到执行 **Reactivate**。
- Deployment 的状态显示在控制台中：已接受并不等于可用。

[hola CLI](/zh/docs/cli/) 会构建、上传、配置和路由 `hola.yaml` 中声明的容器，secret 则通过 `hola secrets set` 保存。
