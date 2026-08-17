# 架构说明

本系统是一个密钥轮换元数据引擎，不包含密码学算法，专注于密钥版本的全生命周期管理与持久化。

## 总体架构

系统采用分层架构，分为领域层、应用层、查询层、基础设施层和入口层。

- **领域层（domain）**：包含核心实体、值对象、状态机、领域事件和存储接口。
- **应用层（application）**：实现用例，协调领域对象和基础设施，同时维护进程内互斥锁和审计。
- **查询层（query）**：提供只读聚合与待办摘要视图，支持稳定排序。
- **基础设施层（repository, journal, audit, internal/util）**：实现本地文件持久化、写前日志、审计日志和原子文件操作。
- **调度与恢复（scheduler, recovery）**：处理后台到期轮换计划和启动时恢复。
- **入口层（cmd/server）**：提供 HTTP 管理界面和自检入口。

## 持久化设计

持久化数据存放于本地目录，包含以下组件：

1. **数据快照**：包含版本号、长度、CRC32 校验和序列化后的实体映射。快照写入采用临时文件加 rename 保证原子性。
2. **写前日志（journal）**：追加式记录，每条记录包含长度前缀和 CRC32 校验，支持安全尾部截断。
3. **内存状态**：运行时实体以 map 形式保存在内存中，所有变更先写日志再更新内存（WAL）。
4. **事务**：采用副本提交策略，事务内操作在副本上进行，成功后将副本切换为当前状态，并批量追加日志。

## 状态机

密钥版本状态流转如下：

```
Registered → PreEnabled → Candidate → Primary → Grace → Revoked → Archived
```

- `Registered`：初始注册，可进入 `PreEnabled` 或直接 `Revoked`。
- `PreEnabled`：已设置启用窗口，可进入 `Candidate`、`Revoked` 或 `Archived`。
- `Candidate`：候选版本，可切换为 `Primary` 或 `Revoked`。
- `Primary`：主版本，可进入 `Grace` 或 `Revoked`。
- `Grace`：宽限期，可 `Revoked` 或 `Archived`。
- `Revoked`：已撤销，不可逆，仅可 `Archived`。
- `Archived`：归档终态。

## 切换与回滚

主版本切换使用 `SwitchBatch` 实体记录批次信息。切换时：

1. 新版本状态必须为 `Candidate`。
2. 查找当前 `Primary` 版本（若存在）。
3. 创建 `Pending` 批次。
4. 在事务中更新新版本为 `Primary`，旧版本为 `Grace`，并创建宽限窗口。
5. 更新批次为 `Committed`。
6. 若事务失败，将批次标记为 `Failed`，不影响旧主版本状态。

## 租约与确认

- 使用租约（`UsageLease`）跟踪版本在 `Primary` 或 `Grace` 状态下的活动使用情况。
- 租约与代次（`LeaseGeneration`）绑定，切换后旧代次租约自然失效。
- 完成确认（`CompletionConfirmation`）记录切换完成的确认信息，可用于宽限期退出判断。

## 恢复流程

启动时 `Recovery` 组件执行以下步骤：

1. 检查快照文件，存在则加载。
2. 若快照加载失败，则读取写前日志并重放有效记录。
3. 重放时逐条校验 CRC32，遇到损坏尾部则安全截断。

## 审计

所有变更操作都会追加审计记录到本地 `audit.log`，使用 JSON Lines 格式。审计包含时间戳、操作类型、实体类型、实体 ID 和详情。
