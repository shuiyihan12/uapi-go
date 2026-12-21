---
name: travelport-mcp
description: Use Travelport UAPI MCP for reference data, hotel availability, rates, rules, bookings and Universal Records. 提供业务流程、原始 SDK JSON 请求响应示例、参数语义及注意事项。
---

# Travelport MCP

此 Skill 对应 uapi-go 的 MCP 业务接口合同（当前 16 个工具）。使用者只需取得 MCP 服务地址和 API Key，并按照客户端支持的方式配置 MCP。已连接后通过 `tools/list` 获取实际工具名和 `inputSchema`，再根据所选业务文档构造原 SDK JSON 请求。

## 使用方式

1. 尚未配置 MCP 时，读取 [连接及鉴权说明](references/common/connection.md)，使用用户提供的地址和 API Key 完成客户端配置。
2. 根据用户诉求查阅下方业务流程，只加载实际需要的接口文件。修改、预订、取消及导入依据用户授权执行。
3. 按接口文档构造原始 JSON，保留生成请求的字段名、层级和类型。以当前工具可接收的入参及业务校验为准。
4. 从 SDK 返回的完整 JSON 中读取业务字段；项目的历史响应示例已脱敏，只能用于理解结构。记录、金额和日期等执行数据使用当前真实结果。

## 文件索引

| 业务 | 文件 | 负责的内容 |
|---|---|---|
| 通用 | [connection.md](references/common/connection.md) | MCP 接入、部署端 `.env`、API Key、日志和请求调用方式 |
| 通用 | [request-response.md](references/common/request-response.md) | 公共字段、OriginApplication、TargetBranch、响应和错误处理 |
| 通用 | [contracts.md](references/contracts.md) | 接口清单、数据来源、Apifox 与当前 SDK 差异 |
| 参考数据 | [workflow.md](references/reference-data/workflow.md) | 国家、城市、机场、酒店等参考数据调用选择及分页 |
| 参考数据 | [retrieve.md](references/reference-data/retrieve.md) | 按类型取回目录数据和分页请求 |
| 参考数据 | [search.md](references/reference-data/search.md) | 按名称、代码搜索参考数据 |
| System | [workflow.md](references/system/workflow.md) | 连通性及系统信息排查 |
| System | [ping.md](references/system/ping.md) | SystemPing 请求与响应 |
| System | [time.md](references/system/time.md) | SystemTime 请求与响应 |
| System | [info.md](references/system/info.md) | SystemInfo 请求与响应 |
| 酒店 | [workflow.md](references/hotel/workflow.md) | 搜索、详情、价格规则、预订和取消的衔接及注意事项 |
| 酒店 | [search.md](references/hotel/search.md) | 酒店定位、可售性、搜索筛选、分页 |
| 酒店 | [details.md](references/hotel/details.md) | 酒店详情、房价和协议价查询 |
| 酒店 | [rules.md](references/hotel/rules.md) | 房价、担保、取消规则查询 |
| 酒店 | [book.md](references/hotel/book.md) | 酒店预订、入住人、支付担保及结果识别 |
| 酒店 | [retrieve.md](references/hotel/retrieve.md) | 通过 provider locator 查询订单 |
| 酒店 | [modify.md](references/hotel/modify.md) | 酒店预订修改指令及版本 |
| 酒店 | [cancel.md](references/hotel/cancel.md) | 酒店取消及取消结果 |
| 记录 | [workflow.md](references/record/workflow.md) | 定位码、记录版本、查找和交易流程 |
| 记录 | [search.md](references/record/search.md) | 多条件 Universal Record Search |
| 记录 | [retrieve.md](references/record/retrieve.md) | Universal Record 详情 |
| 记录 | [cancel.md](references/record/cancel.md) | Universal Record 取消 |
| 记录 | [import.md](references/record/import.md) | 将 provider record 导入 Universal Record |

业务接口文件中的 JSON 直接对应现有 Go SDK 请求对象。每个接口包含常用请求、可选字段、返回字段和注意事项。较大的历史响应 JSON 位于相应业务的 `examples/` 目录，按需打开。
