# 本质评测环境说明

## 项目

- 项目编号：`hwj-macgo-0013`
- 项目名称：密钥轮换元数据引擎
- 项目说明：管理密钥元数据版本、使用范围、轮换计划、启用窗口与撤销审计，并提供本地可恢复调度和可操作前端。

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-macgo-0013:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-macgo-0013:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-macgo-0013:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 密钥轮换元数据引擎

本系统管理密钥元数据，不实现任何密码算法。它提供密钥版本、使用范围、启用窗口、轮换计划、切换批次、使用租约、完成确认、撤销凭据和归档记录的完整生命周期管理。

## 核心特性

- 版本状态机：`Registered` → `PreEnabled` → `Candidate` → `Primary` → `Grace` → `Revoked` → `Archived`
- 同一使用范围内同时只能有一个主版本
- 切换批次原子变更主版本、宽限窗口和租约代次，失败自动回滚
- 撤销不可逆，撤销版本不得重新启用
- 可恢复的本地文件持久化，使用写前日志、原子快照和校验，支持进程重启恢复
- 后台轮换调度、超时重试、批量撤销部分失败结果
- 稳定排序的待办查询与组合派生查询摘要
- 完整审计链、幂等请求、乐观版本、context 取消与超时传播
- 基于 Go 标准库的 HTTP 管理界面，实际可操作

## 运行

### 启动 HTTP 服务

```bash
cd cmd/server
go run . 
```

默认从环境变量 `PORT` 读取端口，未设置时使用 `8080`。

### 自检

```bash
go run ./cmd/server --self-check
```

自检将在无外部网络和外部服务的情况下完成真实运行验证，成功时以 0 退出。

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 目录结构

```
cmd/server/          HTTP 服务入口
application/         应用服务与用例
audit/               审计日志
domain/              领域模型与接口
internal/            内部工具
journal/             写前日志
query/               查询定义与待办摘要
recovery/            恢复逻辑
repository/          本地文件持久化
scheduler/           后台调度与重试
```

## 持久化格式

持久化数据存放于本地目录，包含：
- 数据快照文件（带版本、长度和校验）
- 写前日志文件（追加记录，每条记录带校验）
- 原子写入通过临时文件 + rename 实现
- 启动时自动恢复，支持安全尾部截断
