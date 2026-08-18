# blobdiff

rsync 风格分块去重与差量同步，全部落本机目录：SQLite 记录状态，预写日志保证进程被杀仍能恢复，块内容按内容地址存进 chunk 目录。时钟默认 Asia/Shanghai。

## 构建 / 运行 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```

## 容器

```bash
docker compose up -d --build --wait
curl -s http://127.0.0.1:18107/health
```

宿主端口写死 18107。运维页挂在 `/`，接口 `/v1/blobs` `/v1/signature` `/v1/delta` `/v1/apply` `/v1/verify`。

## 核心动作

- `Open(dir)` 打开 / 创建 diff.sqlite 与 chunk 目录，重放 WAL。
- `Ingest(ctx, name, body)` 分块、强弱签名、去重落块。
- `Signature(ctx, name)` 导出块签名表。
- `Delta(ctx, oldSig, newBody)` 只传缺失块。
- `Apply(ctx, name, delta)` 按差量重建。
- `Verify(ctx, name)` 校验拼回摘要。
