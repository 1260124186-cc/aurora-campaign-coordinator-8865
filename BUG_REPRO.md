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
go test -race -count=1 -run ^TestRunnerPreservesPlanOrder$ ./internal/executor
go test -race -count=1 -run ^TestContractRejectsReorderedResults$ ./internal/executor
```

## 环境构建与编译

使用 Docker 构建并执行 `go build ./...`，构建成功；随后运行定向验证命令。

## 故障触发步骤

1. 创建包含多个观察段的观测活动并完成计划编译。
2. 调用 `POST /campaigns/{id}/execute` 启动并发执行。
3. 让执行耗时不同的观察段同时完成，检查返回的运行记录顺序和计划顺序。
4. 继续执行封存流程，观察执行账本校验结果。

## 实际错误输出

```text
--- FAIL: TestRunnerPreservesPlanOrder (0.00s)
    order_test.go:22: result 0 = campaign.RunResult{Sequence:1, TargetName:"fast-target", Status:"success", ...}, want plan segment ... Sequence:2, TargetName:"slow-target" ...
--- FAIL: TestContractRejectsReorderedResults (0.00s)
    order_test.go:39: Verify accepted results in a different order from the plan
FAIL
aurora-campaign-coordinator/internal/executor
```

## 期望行为

并发执行结束后，运行记录应始终按已编译计划的顺序对应观察段，且后续执行账本校验和封存流程应正常完成。
