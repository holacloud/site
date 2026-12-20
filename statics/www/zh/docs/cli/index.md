# hola CLI

`hola` 是 HolaCloud 的命令行工具。它在 `hola.yaml` 文件中描述一个项目（数据库、静态网站、lambda、bucket、配置、secret 和容器），并以**确定且幂等**的方式将其部署到某个环境：第二次执行 `hola deploy` 不会做任何更改。

它同时面向人和 **AI 智能体**：每个命令都支持 `--json`，JSON 错误包含 `code`、`message` 和 `hint`，退出码稳定，除非存在终端且未指定 `--yes`，否则不会提出交互式问题，并且提供一个 MCP 服务器（`hola mcp`）。

```sh
hola init                 # 写入一个最小的 hola.yaml
hola login                # 保存项目 API 密钥
hola plan                 # 将会发生哪些变更
hola deploy               # 应用 hola.yaml
hola open                 # 项目的 URL
hola logs -f              # 实时查看项目日志
hola dev                  # 在你的机器上运行 HolaCloud，保存时重新部署
```

## 安装

> **即将推出。** `hola` repository 尚未发布。它将位于 `github.com/holacloud/hola`。

repository 发布后，使用 Go 1.26 或更高版本：

```sh
go install github.com/holacloud/hola/cmd/hola@latest
hola version
```

## 入门步骤

最快的入门方式是[部署你的第一个应用](/zh/docs/cli/starter/)：克隆 [hola-starter](https://github.com/holacloud/hola-starter)（一个使用所有服务的小应用），然后一步步把它部署到你的项目。如果想从零开始：

1. 在[控制台](https://console.hola.cloud/)中创建一个项目以及一个**项目 API 密钥**（**project > API keys**）。
2. 在你的应用目录中：

   ```sh
   hola init --project my-site       # 如果已保存密钥，则使用该密钥所属的项目
   hola login --api-key <key> --api-secret-stdin <<<"<secret>"
   ```

3. 编辑 `hola.yaml`，检查并部署：

   ```sh
   hola validate
   hola plan
   hola deploy
   hola open
   ```

一个小型应用：包含一个静态页面、一个 lambda 和一个数据库：

```yaml
project: guestbook

environments:
  prod: { project_id: project-... }

static: { dir: public/, path: /, spa: false, bucket: site }

lambdas:
  - { name: sign, method: POST, path: /api/sign, file: api/sign.js }

databases:
  main:
    collections:
      entries: { indexes: [ { name: by-id, field: id, type: map } ] }
```

`hola deploy` 会创建数据库、集合及其索引，将 `public/` 中的文件上传到 `site` bucket，创建 lambda，并配置项目 host 的 router：网站位于 `/`，lambda 位于 `/api/sign`。在 `api/sign.js` 中，`${db.main}` 会被替换为数据库的 id，lambda 通过 `hola.fetch` 调用 InceptionDB（参见 [Workload 身份](/zh/docs/platform/workload-identity/)）。

## 了解更多

- [部署你的第一个应用（starter）](/zh/docs/cli/starter/)：克隆、创建项目、登录、plan 和 deploy；然后把同一个 repository 部署到第二个项目。
- [hola.yaml 清单](/zh/docs/cli/manifest/)：该文件的每个部分。
- [命令](/zh/docs/cli/commands/)：每个命令的作用、环境变量和退出码。
- [本地云：hola dev](/zh/docs/cli/local-cloud/)：在你的机器上运行 HolaCloud。
- [AI 智能体和 MCP](/zh/docs/cli/ai-agents/)：MCP 服务器以及面向智能体的工作流程。
