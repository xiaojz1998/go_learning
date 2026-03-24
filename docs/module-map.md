# 模块地图

## 工作区模块

- `shared/kit`
  - 公共工具模块
  - 提供环境变量、统一 JSON 响应、小型 banner 输出工具

- `lessons/*`
  - 每个目录都是独立 Go module
  - 适合单独运行和单独测试

- `projects/task-api`
  - 综合练习项目
  - 演示一个 Go 后端常见分层结构

## 依赖关系

- `lessons/02-packages` 依赖 `shared/kit`
- `projects/task-api` 依赖 `shared/kit`

## 设计原则

- 优先使用标准库，降低学习门槛
- 每个 lesson 都尽量做到可运行、可测试
- 项目层次尽量贴近真实 Go 后端工程

