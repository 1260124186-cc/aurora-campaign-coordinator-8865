# Bug reproduction

## Scenario

在一个服务进程中创建并编译活动后，执行结果中出现失败观测段。随后沿 `execute-and-seal` 工作流继续封存，失败信息应当逐层传播：活动不能完成、归档构建必须拒绝、服务不能发布索引资源。

## Observable failure in the bug environment

埋错版本在多个边界丢失了同一个失败契约：`FinishExecution` 先提交 `completed`，`archive.CanSeal` 和 `archive.Build` 继续接受失败结果，`Service.Seal` 又在状态转换失败时发布索引。因而失败活动可被封存，且并发重复封存会产生额外索引条目。

## Reproduction commands

```text
go test -count=1 -run ^TestSealPropagatesFailedExecution$ ./internal/service
go test -count=1 -run ^TestFinishExecutionKeepsFailedCampaignOutOfCompletedState$ ./internal/campaign
go test -count=1 -run ^TestBuildRejectsFailedExecutionArtifact$ ./internal/archive
go test -count=1 -run ^TestConcurrentSealPublishesOnlyCommittedArchive$ ./internal/service
go test -count=1 -run ^TestIndexUsesCampaignIdentityForRetries$ ./internal/archive
```

这些命令只使用候选目录 `.verification_source/` 中的私有验证测试，不把测试文件放进生产工作区。
