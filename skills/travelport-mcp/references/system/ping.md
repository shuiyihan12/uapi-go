# System Ping

MCP 工具名 `system_ping`，对应 `POST /api/system/ping`。
请求 `system.PingReq`，响应 `system.PingRsp`。

## 使用场景

检查 Travelport System 服务及请求链路是否可达，可验证 payload 回显。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "billingPointOfSaleInfo": {
    "originApplication": "UAPI"
  },
  "payload": "Hello Travelport"
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `payload` | 可选。回显检验内容，使用无敏感信息的普通字符串。 |
| `billingPointOfSaleInfo.originApplication` | XSD 必填，部署端默认兜底后可省略请求中显式配置。 |
| `targetBranch` | 可选。仅需要分支模拟时填写。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

完整结构见 [脱敏完整样例](examples/ping.response.json)（根据历史成功响应按当前 SDK 类型整理）。以下为主要业务字段示例，实际工具返回完整对象。

```json
{
  "payload": "Hello Travelport",
  "traceId": "TRACE_EXAMPLE"
}
```

## 响应读取

读取 `payload` 回显和响应消息。

## 注意事项

- System 使用 common32 基础参数和响应模型。
- MCP 连通不等于上游鉴权正常，使用实际返回的错误及 traceId 诊断。
