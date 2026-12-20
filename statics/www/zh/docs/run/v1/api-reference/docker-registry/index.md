# Docker Registry

Run 在 `run.hola.cloud` 上提供 `docker push` 和 `docker pull` 所用的 Docker Registry v2 端点。你的服务是一个 repository `<project-id>/<app>`，任意 tag 的完整 push 都会部署它。

## 登录

使用项目 API 密钥作为用户名和密码：

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

Glue 验证密钥，并将其所属项目的身份转发给 Run。该身份只能对以其项目 ID 开头的 repository 执行 push 和 pull：其他 repository 返回 `403`（`DENIED`）。push 需要 owner 角色。

## Push 和 pull

```bash
docker build --push -t run.hola.cloud/project-123/my-app:latest .
docker pull run.hola.cloud/project-123/my-app:latest
```

第一次 push 会在项目中创建服务 `project-123/my-app`。每个镜像都会保留，直到你删除它（在控制台中，或使用 `DELETE /api/service/image`）；服务的镜像配额（`image_quota_bytes`）限制它们占用的空间。对已暂停服务的 push 会被拒绝。

## 端点

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/v2/` | API 版本检查（`Docker-Distribution-API-Version: registry/2.0`） |
| `HEAD` | `/v2/<repository>/blobs/<digest>` | 检查 blob 是否存在 |
| `GET` | `/v2/<repository>/blobs/<digest>` | 下载 blob |
| `POST` | `/v2/<repository>/blobs/uploads/` | 开始上传 blob |
| `PATCH` | `/v2/<repository>/blobs/uploads/<uuid>` | 上传 blob 数据 |
| `PUT` | `/v2/<repository>/blobs/uploads/<uuid>?digest=<digest>` | 完成 blob 上传 |
| `HEAD` | `/v2/<repository>/manifests/<reference>` | 检查 manifest 是否存在 |
| `GET` | `/v2/<repository>/manifests/<reference>` | 下载 manifest |
| `PUT` | `/v2/<repository>/manifests/<reference>` | 推送 manifest 并将部署加入队列（`201`） |

不支持通过 registry API 列出 repository（`/v2/_catalog`）、列出 tag 或删除。要列出或删除镜像，请使用 `GET /api/service/images` 和 `DELETE /api/service/image`。
