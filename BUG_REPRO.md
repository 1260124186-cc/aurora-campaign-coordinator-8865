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
go test -race -count=1 -run ^TestCompileRejectsStalePlanAfterTargetChange$ ./internal/service
go test -race -count=1 -run ^TestAddingTargetAdvancesCampaignVersion$ ./internal/service
```

## 环境构建与编译

使用 Docker 构建并执行 `go build ./...`，构建成功；随后运行定向验证命令。

## 故障触发步骤

1. 创建观测活动并准备一次计划编译请求。
2. 在编译尚未提交时，另一名操作员为同一活动添加目标。
3. 等待原编译请求返回并查询活动计划与版本。
4. 检查返回计划是否仍包含最新目标，以及活动状态是否保持最新。

## 实际错误输出

```text
--- FAIL: TestCompileRejectsStalePlanAfterTargetChange (0.00s)
    compile_race_test.go:35: stale compilation unexpectedly succeeded
FAIL
aurora-campaign-coordinator/internal/service
```

## 期望行为

并发修改发生后，过期的编译结果不得覆盖更新后的活动；系统应拒绝或重新处理过期计划，并保留最新目标和版本状态。
