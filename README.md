# 设备巡检（Equipment Inspection）

纯 Go 标准库实现的设备巡检管理系统，零第三方依赖。提供设备台账、巡检点配置、路线编排、任务执行、结果记录与缺陷闭环管理。

## 功能特性

- **设备管理**：创建/查询/更新/删除，按编号保证唯一，状态机 `running ↔ idle ↔ maintenance → scrapped`。
- **巡检点**：设备上挂载巡检点，记录巡检方式与频次，删除设备级联删除巡检点。
- **巡检路线**：串起多个巡检点（校验点均存在），支持归档；归档路线不可再派发任务。
- **巡检任务**：状态机 `pending → in_progress → completed/cancelled`，自动继承路线巡检员，自动记录开始/结束时间。
- **巡检结果**：仅进行中的任务可记录结果，支持正常/异常标记。
- **缺陷闭环**：状态机 `open → repairing → resolved`，按严重程度分级，关联任务与设备。
- **批量操作**：批量完成任务。
- **统计看板**：总览（设备状态分布、任务状态、异常率、缺陷数）、设备分类统计、缺陷严重程度统计、巡检员工作量。

## 目录结构

```
origin/
├── cmd/server/main.go        # 入口：配置加载、依赖装配、优雅关闭
├── internal/
│   ├── app/app.go            # 依赖装配 store -> service -> handler
│   ├── config/config.go      # 环境变量配置
│   ├── model/                # 领域模型 + 校验 + 状态机 + 筛选
│   ├── store/                # Store 接口 + 内存实现
│   ├── service/              # 业务逻辑 + 统计
│   └── handler/              # 路由 + 处理器 + 中间件
└── pkg/
    ├── httpx/                # 统一响应、分页、JSON 解析
    ├── idgen/                # Hex ID + base62 短码
    └── logger/               # 分级日志
```

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR / MAX_PAGE_SIZE / LOG_LEVEL 环境变量覆盖
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/equipments` | 创建设备 |
| GET | `/api/equipments` | 分页列表（category/status/keyword 筛选） |
| GET | `/api/equipments/{id}` | 设备详情 |
| PUT | `/api/equipments/{id}` | 更新设备 |
| POST | `/api/equipments/{id}/transition` | 流转设备状态 |
| DELETE | `/api/equipments/{id}` | 删除设备（级联删除巡检点） |
| POST | `/api/inspection-points` | 创建巡检点 |
| GET | `/api/inspection-points` | 巡检点列表（equipment_id 筛选） |
| GET | `/api/inspection-points/{id}` | 巡检点详情 |
| PUT | `/api/inspection-points/{id}` | 更新巡检点 |
| DELETE | `/api/inspection-points/{id}` | 删除巡检点 |
| POST | `/api/routes` | 创建路线 |
| GET | `/api/routes` | 路线列表（status/assignee 筛选） |
| GET | `/api/routes/{id}` | 路线详情 |
| PUT | `/api/routes/{id}` | 更新路线 |
| POST | `/api/routes/{id}/archive` | 归档路线 |
| DELETE | `/api/routes/{id}` | 删除路线 |
| POST | `/api/tasks` | 创建巡检任务 |
| GET | `/api/tasks` | 任务列表（route_id/status/assignee 筛选） |
| GET | `/api/tasks/{id}` | 任务详情 |
| POST | `/api/tasks/{id}/start` | 开始任务 |
| POST | `/api/tasks/{id}/complete` | 完成任务 |
| POST | `/api/tasks/{id}/cancel` | 取消任务 |
| POST | `/api/tasks/batch-complete` | 批量完成任务 |
| POST | `/api/results` | 记录巡检结果 |
| GET | `/api/results` | 结果列表（task_id/point_id/status 筛选） |
| GET | `/api/results/{id}` | 结果详情 |
| DELETE | `/api/results/{id}` | 删除结果 |
| POST | `/api/defects` | 登记缺陷 |
| GET | `/api/defects` | 缺陷列表（equipment_id/status/severity 筛选） |
| GET | `/api/defects/{id}` | 缺陷详情 |
| PUT | `/api/defects/{id}` | 更新缺陷描述/严重程度 |
| POST | `/api/defects/{id}/repair` | 开始维修 |
| POST | `/api/defects/{id}/resolve` | 解决缺陷 |
| DELETE | `/api/defects/{id}` | 删除缺陷 |
| GET | `/api/stats/overview` | 总览统计 |
| GET | `/api/stats/categories` | 设备分类统计 |
| GET | `/api/stats/severities` | 缺陷严重程度统计 |
| GET | `/api/stats/assignees` | 巡检员工作量统计 |

统一响应结构：`{"code":0,"message":"ok","data":...}`；校验错误 400、不存在 404、冲突 409、其它 500。

## 冒烟测试示例

```bash
# 设备 + 巡检点
curl -X POST localhost:8080/api/equipments -d '{"code":"EQ-001","name":"空压机","category":"动力设备"}'
curl -X POST localhost:8080/api/inspection-points -d '{"name":"压力表","equipment_id":"<eid>","method":"目视"}'
# 路线 + 任务
curl -X POST localhost:8080/api/routes -d '{"name":"A线","point_ids":["<pid>"],"assignee":"张三"}'
curl -X POST localhost:8080/api/tasks -d '{"route_id":"<rid>"}'
# 开始 -> 记录结果 -> 完成
curl -X POST localhost:8080/api/tasks/<tid>/start
curl -X POST localhost:8080/api/results -d '{"task_id":"<tid>","point_id":"<pid>","status":"abnormal","value":"0.8MPa"}'
curl -X POST localhost:8080/api/tasks/<tid>/complete
# 统计
curl localhost:8080/api/stats/overview
```
