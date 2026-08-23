# 修复前故障复现（Docker）

## 项目与标准命令

项目：Aurora Campaign Coordinator

在项目目录内执行标准命令：

```bash
go build ./...
go test ./...
```

针对本题的故障验证命令：

```bash
go test -race -count=1 -run ^TestFailedExecutionLeavesCampaignRetryable$ ./internal/service
go test -race -count=1 -run ^TestCreateStartsInDraft$ ./internal/service
```

## 环境构建与编译

使用 Docker 构建并执行 `go build ./...`，构建成功；随后运行定向验证命令。

## 故障触发步骤

1. 创建观测活动，添加目标并编译执行计划。
2. 调用 `POST /campaigns/{id}/execute`，让其中一个目标在执行中失败。
3. 记录接口返回的错误，并再次对同一活动发起执行请求。
4. 检查活动状态及是否可以重新执行。

## 实际错误输出

```text
--- FAIL: TestFailedExecutionLeavesCampaignRetryable (0.00s)
    retry_test.go:35: campaign status after failed execution = running, want compiled for retry
FAIL
aurora-campaign-coordinator/internal/service
```

## 期望行为

执行失败时接口应返回错误，活动应恢复到可重试状态，并且失败执行不应把工作流永久留在运行中。
