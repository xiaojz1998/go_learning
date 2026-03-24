# Go Learning Workspace

这是一个面向学习的 Go 工作区，目标不是只写零散 demo，而是一步步练到可以独立搭一个小型 Go 后端项目。

## 学习目标

- 熟悉 Go 基础语法和标准库
- 理解 package、module、workspace 的组织方式
- 掌握测试、错误处理、并发、HTTP、I/O、JSON 等核心能力
- 通过 `task-api` 学习一个偏真实项目的后端结构

## 目录结构

```text
go_learning/
├── docs/                     # 学习路线与模块说明
├── lessons/                  # 分主题练习模块，每个目录都是独立 Go module
├── projects/task-api/        # 一个完整的 Go 后端练手项目
├── shared/kit/               # 公共工具模块，演示多模块复用
├── go.work                   # 管理整个工作区
├── Makefile                  # 常用命令
└── README.md
```

## 模块说明

| 模块 | 重点 |
| --- | --- |
| `lessons/01-basics` | 基础语法、结构体、接口、切片、map |
| `lessons/02-packages` | 包拆分、导出规则、跨模块复用 |
| `lessons/03-errors-testing` | 错误处理、错误包装、表驱动测试 |
| `lessons/04-concurrency` | goroutine、channel、context |
| `lessons/05-io-json` | 文件读写、JSON 编解码、时间处理 |
| `lessons/06-http` | `net/http`、路由、处理器、测试 |
| `lessons/07-storage` | 文件存储、Repository 思路 |
| `lessons/08-tooling` | benchmark、race detector、工程化命令 |
| `shared/kit` | 公共工具库，供 lessons 和项目复用 |
| `projects/task-api` | 配置、日志、中间件、分层、持久化、HTTP API |

## 推荐学习顺序

1. 依次完成 `lessons/01` 到 `lessons/08`
2. 阅读 `docs/roadmap.md`
3. 运行 `projects/task-api`
4. 在 `task-api` 里继续扩展认证、数据库、缓存和部署能力

## 常用命令

```bash
make fmt
make test
make run-basics
make run-task-api
```

仓库里的 `Makefile` 已经固定了 `GO111MODULE=on`、workspace 和本地 cache 目录。
如果你机器上全局设置过 `GO111MODULE=off`，优先使用 `make` 命令即可。

也可以单独进入某个模块练习：

```bash
cd lessons/04-concurrency
go run .
go test ./...
```

## 如何新建一个练习模块

1. 在 `lessons/` 下创建一个新目录
2. 新建 `go.mod`
3. 把模块路径加入根目录 `go.work`
4. 添加 `main.go` 和对应测试文件
5. 在本 README 中补充模块说明

## task-api 能学到什么

- `cmd` / `internal` 分层方式
- 配置加载
- 标准库日志封装
- 中间件链
- 统一 JSON 响应
- 业务层与仓储层分离
- 基于文件的持久化实现
- HTTP 接口测试
- 服务优雅关闭

## 运行 task-api

```bash
make run-task-api
```

可用接口：

- `GET /healthz`
- `GET /tasks`
- `POST /tasks`
- `GET /tasks/{id}`
- `PUT /tasks/{id}`
- `DELETE /tasks/{id}`

创建任务示例：

```bash
curl -X POST http://127.0.0.1:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"learn go","description":"build a backend service"}'
```

## 下一步建议

- 把 `task-api` 的文件存储替换成 SQLite
- 增加 JWT 登录
- 增加 Dockerfile 和 Compose
- 增加 GitHub Actions
- 增加 OpenAPI 文档
