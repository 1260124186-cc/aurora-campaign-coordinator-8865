# Aurora Campaign Coordinator

Aurora Campaign Coordinator 为天文观测团队组织从目标准备到档案封存的研究活动。观测科学家维护目标，仪器操作员生成可执行的夜间计划，档案管理员在运行成功后封存可追踪的产物摘要。

## 目录结构

- `cmd/server`：HTTP 服务入口。
- `internal/campaign`：活动、目标、状态和事件模型。
- `internal/planner`：仪器预算、可见性和观察段编排。
- `internal/executor`：受限并发的运行执行与结果汇总。
- `internal/archive`：运行产物校验和封存摘要。
- `internal/service`：跨模块业务编排。
- `internal/httpapi`：请求解析、响应编码和演示工作流。

## 运行

```bash
go run ./cmd/server
go build ./...
go test ./...
```

服务默认监听 `127.0.0.1:18162`，可用 `AURORA_ADDR` 覆盖监听地址。

## API 入口

- `GET /health`：服务健康状态。
- `GET /catalog/targets`：示例天体目录。
- `POST /campaigns`：创建活动。
- `POST /campaigns/{id}/targets`：添加目标。
- `POST /campaigns/{id}/compile`：编译执行计划。
- `POST /campaigns/{id}/execute`：执行活动。
- `POST /campaigns/{id}/seal`：封存成功活动。

所有接口使用 JSON，并在失败时返回具有 `code` 与 `message` 字段的错误对象。
