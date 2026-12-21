# System Info

MCP 工具名 `system_info`，对应 `POST /api/system/info`。
请求 `system.SystemInfoReq`，响应 `system.SystemInfoRsp`。

## 使用场景

查看上游 System 类型、应用版本及系统时间。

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
| `targetBranch` | 可选。无分支模拟需求时省略。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "systemInfo": {
    "systemType": "EXAMPLE",
    "applicationVersion": "EXAMPLE",
    "description": "EXAMPLE"
  },
  "systemTime": "2027-03-01T12:00:00Z"
}
```

## 响应读取

读取 `systemInfo.systemType`、`applicationVersion`、`description` 和 `systemTime`。

## 注意事项

- System 使用 common32 基础参数和响应模型。
- MCP 连通不等于上游鉴权正常，使用实际返回的错误及 traceId 诊断。
