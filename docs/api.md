# HTTP API 参考

默认监听端口可通过环境变量 `PORT` 配置（默认 `8080`）。

## 健康检查

### GET /healthz

返回 `200 OK` 和字符串 `ok`。

## 前台页面

### GET /

返回内置的单页管理界面。

## 范围管理

### GET /api/scopes

列出所有范围，返回 JSON 数组。

### POST /api/scopes

表单参数：
- `id`：范围 ID（必填）
- `name`：范围名称

注册新范围。

## 密钥管理

### GET /api/keys

列出所有密钥元数据。

### POST /api/keys

表单参数：
- `scope_id`：所属范围 ID
- `key_id`：密钥 ID
- `algorithm`：算法标识（例如 AES、RSA）
- `purpose`：用途（例如 encryption、signing）

注册新密钥。

## 版本管理

### GET /api/versions

列出所有密钥版本。

### POST /api/versions

根据 `action` 执行操作，通用参数：
- `scope_id`：范围 ID
- `version_id`：版本 ID

动作列表：
- `register`：注册版本，额外需要 `key_id`
- `preenable`：预启用，额外需要 `start` 和 `end`（RFC3339 时间）
- `candidate`：提升为候选
- `switch`：切换为主版本
- `grace`：进入宽限期
- `revoke`：撤销，额外需要 `reason`
- `archive`：归档，额外需要 `reason`

## 待办摘要

### GET /api/todos

返回按到期时间、影响范围、状态稳定排序的待办列表。

## 审计日志

### GET /api/audit

返回最近 100 条审计记录（JSON 数组）。
