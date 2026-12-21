# 公共请求与响应参数

核心业务字段使用生成类型的原始 JSON 结构。v55 主业务域的公共请求见 `pkg/generated/common55/common55.go` 的 `BaseCoreReq`、`BaseReq`，System 使用 common32；按对应请求类型适用字段。

## 常用公共字段

| JSON 字段 | 语义和使用条件 |
|---|---|
| `targetBranch` | 分支模拟标识，根据账户授权选择；酒店 Facade 的 Search、Details、Rules、Retrieve 等强制提供。其他接口遵循真实业务要求，ReferenceDataRetrieve 不强制传入。 |
| `billingPointOfSaleInfo.originApplication` | 计费应用标识，XSD 必填。显式输入优先，服务端统一按环境变量、默认 `UAPI` 兜底。 |
| `billingPointOfSaleInfo.cIDBNumber` | 按 Travelport 提供的客户编号填写，可选。 |
| `languageCode` | 有语言要求时填写，例如 `EN`、`ZH-HANS`；受具体服务和 provider 支持限制。 |
| `traceId` | 调用方可提供的 GDS 业务跟踪值；缺省使用当前全局 trace ID。 |
| `retrieveProviderReservationDetails` | 请求返回 provider reservation 详细数据，适用于支持的预订或记录操作。 |
| `overridePCC` | 受授权的 host PCC 模拟条件，只有明确业务需求时使用。 |
| `authorizedBy` | 审批主体（接口支持时）。 |
| `tokenId`、`terminalSessionInfo` | 状态会话或终端专用字段；只有相关会话上下文中才使用。 |
| `agentIDOverride` | 供应商 agent override 数组；仅当指定 provider/supplier 和已获授权的 agent ID 时使用。 |
| `returnAmenities` | 请求返回设施信息，按具体接口支持情况使用。 |
| `overrideLogging` | Travelport 侧日志级别控制；使用合法枚举并依据实际排查需求提供。 |
| `returnSponsoredFlight`、`sponsoredFltTrnxId` | 航班赞助结果及事务关联字段，仅适用相应流程。 |

金额类型 `TypeMoney` 为带币种前缀的字符串，例如 `CNY500.00`。记录 `version` 为整数。日期以接口规定的格式传递，酒店 `checkinDate`、`checkoutDate` 使用 `YYYY-MM-DD`。数组/对象及字段大小写以 Go 的 JSON tag 为准。

## 完整响应的公共字段

| 字段 | 含义 |
|---|---|
| `traceId` | GDS 业务追踪 ID |
| `transactionId` | 上游事务 ID |
| `responseTime` | 上游返回的响应耗时字段，按上游文档解释 |
| `responseMessage[]` | GDS 消息或警告，元素可有 `code`、`type`、`value`、`providerCode`、`supplierCode` |
| `commandHistory` | 上游命令历史，存在时按实际需求读取 |

Hotel Search/Details 通过现有 Facade 返回 `response` 包装层，其余工具按生成响应直接获取字段。示例中的字段是业务上常用的读取路径，完整运行时响应可以包含其他已生成并解析的字段。HTTP/MCP 成功表示工具调用完成，交易成功还需要核对 GDS 业务响应、定位码、记录状态及警告。
