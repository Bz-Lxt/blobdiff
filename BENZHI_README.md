# blobdiff

Go 项目（评测用自包含环境）。

## 构建 / 运行 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```

Go 语言版本（go.mod）：`1.22`。
容器内完整工具链；依赖在镜像构建阶段下载，启动后应可离线编译。
不要使用项目自带的 Dockerfile 做评测构建，必须 `docker build -f benzhi.Dockerfile`。

## 端口

宿主端口写死 `18107`。`docker compose up -d --wait` 后健康探针 `GET /health` 返回 200。
