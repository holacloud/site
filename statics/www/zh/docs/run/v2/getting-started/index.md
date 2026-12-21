# 快速入门

本指南将一个容器部署到 Run，检查其状态，并将其放到项目的一个 host 上。你需要一个项目和一个项目 API 密钥（控制台，**project > API keys**）：

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. 编写应用

任何镜像都可以，只要它监听内部端口（默认 8080，`PORT` 会设为该值）：

```go
package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /hello .

FROM scratch
COPY --from=build /hello /hello
ENTRYPOINT ["/hello"]
```

## 2. 推送镜像

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
docker build --push -t run.hola.cloud/project-123/my-app:latest .
```

将 `project-123` 替换为你的项目 ID。push 会创建服务 `project-123/my-app` 并部署它：只有当新版本接受内部端口上的 TCP 连接并保持健康数秒后，才会取代上一个版本。

## 3. 检查部署

```bash
curl "https://run.hola.cloud/api/service?repository=project-123/my-app" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`deployments` 中最新的条目会从 `queued`、`starting` 变为 `running`（或变为 `failed`，并带有 `error`）。容器的输出会以 `source: run` 写入[项目日志](/zh/docs/platform/project-logs/)。

## 4. 修改配置

从上一个响应中读取 `desired_config`，修改后整体保存，然后部署：

```bash
curl -X PUT "https://run.hola.cloud/api/service/config" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app", "config": {"internal_port": 8080, "env": {"LOG_LEVEL": "debug"}}}'

curl -X POST "https://run.hola.cloud/api/service/deploy" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

`config` 中未出现的字段取默认值。所有字段（包括 secret）参见[服务配置](/zh/docs/run/v1/api-reference/service-config/)。

## 5. 在 host 上提供服务

项目的 host 通过 `container` router（`{"type": "container", "config": {"service": "my-app"}}`）访问该服务，可在控制台中或通过 Projects API 配置。参见[路由和静态网站](/zh/docs/platform/routing/)。

## 后续步骤

- [API 参考](/zh/docs/run/v1/api-reference/)：回滚、停止、镜像和卷备份。
- [Workload 身份](/zh/docs/platform/workload-identity/)：在容器中无需 API 密钥即可调用其他服务。
