# aurora-campaign-coordinator__007 Docker 交付说明

## 项目概览
- Aurora Campaign Coordinator 为天文观测团队组织从目标准备到档案封存的研究活动。观测科学家维护目标，仪器操作员生成可执行的夜间计划，档案管理员在运行成功后封存可追踪的产物摘要。
- Go module: `aurora-campaign-coordinator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh aurora-campaign-coordinator__007-benzhi linux/amd64
docker run --rm -it aurora-campaign-coordinator__007-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18162`
