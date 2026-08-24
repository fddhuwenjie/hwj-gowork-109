# 部署说明

## 1. 本地运行

要求 Go 1.21 及以上（推荐 go1.26.5，`GOTOOLCHAIN=local`）。

```bash
export PORT=8080
export DB_PATH=./data/catenary.db
go build -o bin/server ./cmd/server
./bin/server
```

数据库文件及其目录会在首次启动时自动创建并完成迁移。
`DB_PATH` 禁止 `:memory:`，服务启动时会校验并拒绝。

## 2. Docker 构建（双架构）

```bash
# linux/amd64
./build_docker.sh hwj-gowork-109:latest linux/amd64
# linux/arm64
./build_docker.sh hwj-gowork-109:latest-arm64 linux/arm64
```

基础镜像固定为
`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`（架构无关 manifest）。

容器内验证：

```bash
docker run --rm -it hwj-gowork-109:latest bash
go test ./...
go vet ./...
go build ./...
PORT=8080 DB_PATH=/tmp/catenary.db go run ./cmd/server
```

## 3. 无网络运行

构建期执行 `go mod download` 拉取依赖并写入模块缓存；
运行期不依赖任何外部网络服务，可在 `--network none` 环境下验收。

## 4. 配置项

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | 监听端口 |
| `DB_PATH` | `./data/catenary.db` | SQLite 文件路径 |
| `LOG_LEVEL` | `info` | 日志级别 |
| `JOB_INTERVAL_MS` | `1000` | 后台作业轮询间隔 |
| `SHUTDOWN_TIMEOUT_SEC` | `10` | 优雅关闭超时 |

## 5. 优雅关闭

服务响应 `SIGINT`/`SIGTERM`：先停止后台作业调度，再关闭 HTTP 监听，
等待在途请求结束后关闭数据库连接。

## 6. 后台作业与重启恢复

作业持久化于 `jobs` 表；进程重启后自动将 `running` 作业复位为 `pending`，
到期作业继续执行，失败作业按退避策略重试直至达到最大次数。

## 7. 本质评测

评测镜像使用 `benzhi.Dockerfile`（与 `Dockerfile` 逐字一致），
构建脚本 `build_benzhi_docker.sh`，详见 [BENZHI_README.md](../BENZHI_README.md)。
