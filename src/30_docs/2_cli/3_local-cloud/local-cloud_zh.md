# 本地云：hola dev

`hola dev` 只需一条命令，即可在你的机器上为当前目录的项目运行 HolaCloud：

```sh
cd my-app
hola dev
#   App:  http://my-app.localhost:18000/
#   Logs: hola logs --env dev -f
```

1. 它在 `127.0.0.1` 上启动平台：Glue、InceptionDB、InstantLogs、Lambda 和 Files。尚不支持 Run 容器：计划会把清单中的 `containers` 列为 `skip`（并给出警告），并部署其余所有内容，但不包括它们的 router。
2. 首次运行时，它会初始化一个开发用户、项目、一个项目 API 密钥以及已验证的 host `<project>.localhost`。
3. 它使用与 `hola deploy` 相同的代码将 `hola.yaml` 部署到 **`dev`** 环境。无需在清单中声明 `dev`，也不需要 `project_id`：`hola init` 写入的 `hola.yaml` 就足够了。
4. 它会监视清单、静态目录和 lambda 文件，并在它们停止变化后（300 ms）立即重新部署，同时打印发生了哪些变化以及应用了哪些变更。损坏的清单会被报告，但 `hola dev` 会继续运行：修复后保存即可。
5. Ctrl+C 会停止所有服务。如果某个服务崩溃，`hola dev` 会显示其日志的最后几行并停止所有服务（退出码 1）。

在浏览器和 Linux 上，`*.localhost` 解析为 `127.0.0.1`。

## 在其他命令中使用 dev 环境

当 `hola dev` 正在运行时，`plan`、`deploy`、`logs`、`open` 以及 MCP 工具（`env: "dev"`）可以通过 `--env dev`（或 `HOLA_ENV=dev`）指向该本地云：

```sh
hola logs --env dev -f
hola plan --env dev
hola open --env dev        # http://<project>.localhost:18000/
hola dev --once            # 部署到正在运行的本地云后退出
```

如果 `hola dev` 未在运行，`--env dev` 会以 `dev_not_running` 失败（退出码 5）。如果清单声明了 `dev` 环境，则以该环境为准，不会使用本地云。

## 数据

所有内容都存放在项目内的 `.hola/dev/` 中，该目录有自己的 `.gitignore`：

| 文件 | 内容 |
|---|---|
| `state.json` | 正在运行的云的位置信息（pid、端口、项目、URL）；停止时删除 |
| `secrets.json` (0600) | Glue 的身份密钥、各服务的数据库凭证、`dev` 项目的 API 密钥 |
| `data/` | InceptionDB、Files 和 InstantLogs 的数据：在多次运行之间保留 |
| `logs/<service>.log` | 每个服务的输出 |

`rm -rf .hola/dev` 可从头开始。

## 端口

从 `--port-base`（默认 18000）开始，它使用 10 个端口：Glue 使用基础端口，InceptionDB +1，Files +2，Lambda +3/+4，InstantLogs +5。如果某个端口被占用，它会以 `port_in_use` 失败：请停止另一个云或使用其他基础端口（`--port-base 18100`）。同时运行两个项目需要不同的基础端口。

## 安全

在开发模式下，Glue 只监听 `127.0.0.1`：开发登录只存在于该机器以及 `*.localhost` host 上。各服务获得的是最小化的环境（不包含你的 `HOLA_*` 变量）。Lambda 可以调用 `*.localhost`，仅限本地。

## 平台二进制文件

`hola dev` 会在 `--platform-bin` 中查找 `glue2`、`inceptiondb-saas`、`instantlogs-saas`、`lambdas` 和 `files` 二进制文件，否则在 `$HOLA_DEV_BIN` 中查找，否则在 `~/.local/share/hola/bin`（`$XDG_DATA_HOME/hola/bin`）中查找，最后在 `PATH` 中查找。`hola dev install` 会从平台 repository 的检出目录构建它们：

```sh
HOLA_SRC=~/src/holacloud hola dev install     # -> ~/.local/share/hola/bin
hola dev install --src <dir> --bin <dir>      # 其他目标目录
```

## hola dev --json

面向 AI 智能体：每行一个 JSON 对象，包含 `event` 和 `ts`。

| `event` | 字段 |
|---|---|
| `starting`, `progress` | `project`、`dir`、`ports` / `step` |
| `started` | `env`、`project_id`、`endpoint`、`ports`、`pid`、`logs_dir` |
| `deployed` | `applied`（已应用的变更）、`summary`、`warnings`、`trigger`（触发部署的文件；首次为 `null`）、`duration_ms`、`url` |
| `url` | `url`、`host`、`project_id`、`env`、`logs` |
| `watching`, `changed` | `paths` |
| `error` | `phase`（`manifest`、`start`、`deploy`、`service`）和 `error`（`{code, message, hint}`） |
| `stopping`, `stopped` | |

智能体可以在后台运行 `hola dev --json`，等待 `url` 事件，在该 URL 上测试应用，编辑文件，等待下一个 `deployed`（或 `error`）事件，并使用 `hola logs --env dev --json` 读取日志。
