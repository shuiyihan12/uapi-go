# System Time

MCP 工具名 `system_time`，对应 `POST /api/system/time`。
请求 `system.TimeReq`，响应 `system.TimeRsp`。

## 使用场景

获取上游系统时间，用于核对时间相关业务或诊断。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "billingPointOfSaleInfo": {
    "originApplication": "UAPI"
  }
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `billingPointOfSaleInfo.originApplication` | XSD 必填，可使用部署端默认值。 |
| `targetBranch` | 可选，无分支模拟需求时省略。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

完整结构见 [脱敏完整样例](examples/time.response.json)（根据历史成功响应按当前 SDK 类型整理）。以下为主要业务字段示例，实际工具返回完整对象。

```json
{
  "systemTime": "2027-03-01T12:00:00Z",
  "traceId": "TRACE_EXAMPLE"
}
```

## 响应读取

`systemTime` 是上游返回的时间字符串，按实际时区/格式解释。

## 注意事项

- System 使用 common32 基础参数和响应模型。
- MCP 连通不等于上游鉴权正常，使用实际返回的错误及 traceId 诊断。
