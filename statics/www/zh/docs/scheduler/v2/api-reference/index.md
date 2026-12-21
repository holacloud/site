# Scheduler API 参考

基础 URL：`https://scheduler.hola.cloud`

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| GET | [/schedulers](/zh/docs/scheduler/v1/api-reference/list-schedulers/) | 列出项目的 scheduler |
| POST | [/schedulers](/zh/docs/scheduler/v1/api-reference/create-scheduler/) | 创建 scheduler |
| GET | [/schedulers/{scheduler-id}](/zh/docs/scheduler/v1/api-reference/get-scheduler/) | 获取 scheduler |
| PATCH | [/schedulers/{scheduler-id}](/zh/docs/scheduler/v1/api-reference/patch-scheduler/) | 更新 scheduler |
| PUT | [/schedulers/{scheduler-id}](/zh/docs/scheduler/v1/api-reference/update-scheduler/) | 更新 scheduler（与 PATCH 相同） |
| DELETE | [/schedulers/{scheduler-id}](/zh/docs/scheduler/v1/api-reference/delete-scheduler/) | 删除 scheduler 及其任务 |
| GET | [/schedulers/{scheduler-id}/health](/zh/docs/scheduler/v1/api-reference/scheduler-health/) | scheduler 的任务数量 |
| POST | [/schedulers/{scheduler-id}/tasks](/zh/docs/scheduler/v1/api-reference/enqueue-task/) | 入队任务 |
| GET | [/schedulers/{scheduler-id}/tasks](/zh/docs/scheduler/v1/api-reference/list-tasks/) | 列出已调度和进行中的任务 |
| GET | [/schedulers/{scheduler-id}/tasks/stream](/zh/docs/scheduler/v1/api-reference/task-stream/) | 任务快照的 SSE 流 |
| POST | [/schedulers/{scheduler-id}/tasks/reserve](/zh/docs/scheduler/v1/api-reference/reserve-task/) | 预留下一个可用任务 |
| DELETE | [/schedulers/{scheduler-id}/tasks/{task-id}](/zh/docs/scheduler/v1/api-reference/acknowledge-task/) | 确认（或取消）任务 |
| POST | [/schedulers/{scheduler-id}/tasks/{task-id}/extend](/zh/docs/scheduler/v1/api-reference/extend-lease/) | 延长进行中任务的 lease |
| POST | [/schedulers/{scheduler-id}/tasks/{task-id}/reschedule](/zh/docs/scheduler/v1/api-reference/reschedule-task/) | 将已调度的任务移到另一个时间 |
| GET | [/openapi.json](/zh/docs/scheduler/v1/api-reference/openapi/) | OpenAPI 文档（公开） |

## 认证

`/schedulers` 下的每个端点都需要通过 Glue 发送的项目凭证：项目 API 密钥（`Api-Key` 和 `Api-Secret` 标头）、带 `X-Project` 的控制台会话，或 workload 凭证。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- 请求作用于凭证所在的项目。`{scheduler-id}` 在该项目内解析：其他项目的 scheduler 返回 `404`。
- 读取（`GET`，包括流）需要该项目的任意身份。其余所有操作（包括 reserve、extend、reschedule 和确认）都需要 owner 角色；目前每个成员和每个项目 API 密钥都拥有该角色。
- `/openapi.json` 是公开的。

## 错误

认证错误使用平台格式：

```json
{"error": {"code": "project_required", "message": "schedulers belong to a project and none was selected", "hint": "use a project API key, or send the X-Project header with a project you belong to", "docs_url": "https://hola.cloud/docs/projects"}}
```

| 状态码 | Code | 含义 |
|--------|------|---------|
| 401 | `unauthenticated` | 没有凭证，或凭证无效 |
| 403 | `project_required` | 凭证没有项目（会话未带 `X-Project`） |
| 403 | `forbidden` | 调用者不是项目的 owner |

其他错误的格式为 `{"code": "...", "message": "..."}`：

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | 某个字段或参数缺失或无效 |
| 400 | `invalid_lease` | lease 延长时长不是正数 |
| 404 | `not_found` | 项目中不存在该 scheduler |
| 404 | `task_not_found` | 任务不存在（对于 extend，指任务不在进行中） |
| 409 | `conflict` | 已存在具有该 id 的 scheduler |
| 409 | `task_already_exists` | scheduler 中已存在具有该 id 的任务 |
| 409 | `task_in_flight` | 任务已被租用，不能重新调度 |
| 500 | `internal_error` | 意外错误 |
