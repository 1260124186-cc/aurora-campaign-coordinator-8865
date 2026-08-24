# Bug reproduction

## Scenario

为执行器创建一个已取消的上游 context，再通过执行 deadline 包装器启动本次运行；同时检查未取消的上游 context 仍可正常执行。

## Observable failure in the bug environment

埋错版本在 `WithExecutionDeadline` 中强制替换上游 context，导致取消信号没有进入 Runner，后续执行仍可能提交成功状态。

## Reproduction commands

```text
go test -count=1 -run ^TestExecutionDeadlinePreservesCancelledParent$ ./internal/executor
go test -count=1 -run ^TestExecutionDeadlinePreservesLiveParent$ ./internal/executor
```

这些命令只使用候选目录 `.verification_source/` 中的私有验证测试，不把测试文件放进生产工作区。
