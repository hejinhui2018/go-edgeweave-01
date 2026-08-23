# EdgeWeave

EdgeWeave 是一个面向边缘节点的分批发布编排服务。它把发布计划拆成有序波次，驱动节点经过部署、健康检查和完成状态，同时把快照、检查点和审计事件写入本地 JSON 文件。服务重启后会恢复发布索引、波次状态、节点状态、幂等记录和事件游标。

## 快速运行

需要 Go 1.23。

```text
go test ./...
go vet ./...
go build ./...
go run ./cmd/edgeweave-smoke
go run ./cmd/edgeweave-server -addr 127.0.0.1:8099 -data ./data
```

服务默认监听 `127.0.0.1:8099`。持久化目录默认是 `./data`，可以通过 `-data` 调整。

## 工作流

发布先处于 `draft`。创建成功后使用命令 `queue` 进入 `queued`，首个波次进入 `ready`。命令 `start` 或 `advance` 启动当前波次，节点依次经过 `deploying` 和 `verifying`，健康检查通过后变为 `succeeded`。一波完成后下一波自动就绪，所有波次完成时发布变为 `succeeded`。

值班工程师可以使用 `pause`、`resume`、`retry_node`、`skip_node` 和 `rollback`。所有命令都需要命令 ID，服务会在发布内保存幂等键，重复命令不会重复改变状态。被阻塞的波次需要先重试失败节点或跳过允许跳过的节点。

## HTTP API

创建发布：

```http
POST /v1/releases
Idempotency-Key: release-example-1
Content-Type: application/json
```

请求体包含 `plan.application`、`plan.version`、`plan.wave_size`、`plan.nodes` 和 `plan.health_policy`。其他入口：

- `GET /healthz`
- `GET /v1/releases`
- `GET /v1/releases/{id}`
- `POST /v1/releases/{id}/commands`
- `GET /v1/releases/{id}/events?since=0`

## 目录

- `internal/domain`：发布、波次、节点状态和状态转移守卫；
- `internal/workflow`：计划构建、命令处理、执行器和恢复后的业务服务；
- `internal/storage`：带校验和的原子快照、恢复和检查点；
- `internal/events`：追加式审计事件日志；
- `internal/scheduler`：优先级队列和后台推进器；
- `internal/httpapi`：HTTP 请求解析、错误映射和 API 响应；
- `cmd`：服务入口与无外部依赖的 smoke 入口。

## 数据安全

日志只记录请求 ID、发布 ID、状态迁移和错误上下文，不写入认证凭据。快照使用临时文件替换，加载时检查版本、校验和及领域结构完整性。
