# 轨道交通接触网检修封锁、验电与送电开通服务

本项目是一个单进程 Go HTTP JSON 服务，用于管理轨道交通接触网检修的完整业务链：
线路建档、设备区段拓扑、检修规则版本启用、天窗申请、邻线影响校核、停电封锁、
验电接地确认、多人作业签到、缺陷处理、复测验收、撤除接地、送电复核与区间开通。

服务使用 `database/sql` 与真实嵌入式 SQLite 持久化到 `DB_PATH`（禁止 `:memory:`），
提供幂等键、乐观锁、真实事务回滚、审计历史、结构化日志、优雅关闭、可注入时钟，
以及可重启恢复的后台作业（天窗临期、封锁超时、缺陷升级、许可到期、失败作业重试）。

## 文档索引

- 领域说明：[docs/domain.md](docs/domain.md)
- 状态转换表：[docs/state-machines.md](docs/state-machines.md)
- 数据模型：[docs/data-model.md](docs/data-model.md)
- 接口契约：[docs/api.md](docs/api.md)
- 部署说明：[docs/deployment.md](docs/deployment.md)
- 调用示例：[docs/examples.md](docs/examples.md)

## 快速开始

```bash
export PORT=8080
export DB_PATH=./data/catenary.db
go run ./cmd/server
```

健康检查：

```bash
curl http://localhost:8080/healthz
```

浏览器打开 `http://localhost:8080/` 可使用内置页面（天窗编排、封锁状态、缺陷复测、送电风险查询）。

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | HTTP 监听端口 |
| `DB_PATH` | `./data/catenary.db` | SQLite 数据库文件路径（必须非 `:memory:`） |
| `LOG_LEVEL` | `info` | 日志级别：`debug` / `info` / `warn` / `error` |
| `JOB_INTERVAL_MS` | `1000` | 后台作业调度轮询间隔（毫秒） |
| `SHUTDOWN_TIMEOUT_SEC` | `10` | 优雅关闭等待秒数 |

## 测试与构建

```bash
go test ./...
go vet ./...
go build ./...
```

## Docker

```bash
./build_docker.sh hwj-gowork-109:latest linux/amd64
./build_docker.sh hwj-gowork-109:latest-arm64 linux/arm64
```

评测环境说明见 [BENZHI_README.md](BENZHI_README.md)。

## 分层结构

```
cmd/server          入口：装配配置、时钟、日志、仓储、服务、HTTP 与后台作业
internal/config     环境变量配置
internal/clock      可注入时钟（真实时钟与测试时钟）
internal/logx       结构化 JSON 日志
internal/httpx      路由、统一错误、分页、中间件
internal/domain     领域实体、状态枚举、状态转换表
internal/rules      领域规则：覆盖校核、窗口冲突、前置条件等
internal/repo       仓储接口与查询过滤器
internal/sqlite     SQLite 实现：迁移、事务、各实体仓储
internal/service    业务服务：编排业务链、事务边界、审计与作业入队
internal/audit      审计记录
internal/jobs       后台作业调度与处理器
internal/httpapi    HTTP 处理器
internal/webui      静态页面托管
internal/webui/static  HTML/CSS/JavaScript 页面（天窗编排、封锁状态、缺陷复测、送电风险）
```
