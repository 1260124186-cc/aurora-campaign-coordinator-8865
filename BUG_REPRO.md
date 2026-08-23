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
go test -race -count=1 -run ^TestConcurrentSealDoesNotPublishFailedArtifact$ ./internal/service
go test -race -count=1 -run ^TestArchiveIndexStartsEmpty$ ./internal/service
```

## 环境构建与编译

使用 Docker 构建并执行 `go build ./...`，构建成功；随后运行定向验证命令。

## 故障触发步骤

1. 准备一个已经完成执行的观测活动。
2. 让两个档案管理员几乎同时调用 `POST /campaigns/{id}/seal`。
3. 其中一个请求成功、另一个请求因状态冲突失败后，查询活动洞察中的档案标签。
4. 检查档案标签是否只来自成功的封存请求。

## 实际错误输出

```text
--- FAIL: TestConcurrentSealDoesNotPublishFailedArtifact (0.00s)
    archive_race_test.go:62: archive index points at digest 39de1e6c1cb6e78785db0d26f3b1863c0b2a02e1a8e1b52dbfe83520ca65fe0b from failed seal, successful digest was d67c832e36f11ee46c65bc34487975e8b045357e6b5fe09b9cf5c487d120d96a
FAIL
aurora-campaign-coordinator/internal/service
```

## 期望行为

只有实际成功的封存请求才能发布档案标签；失败请求不应改变活动洞察或档案索引。
