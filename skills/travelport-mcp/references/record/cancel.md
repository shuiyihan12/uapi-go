# Universal Record Cancel 取消记录

MCP 工具名 `record_cancel`，对应 `POST /api/universal/record-cancel`。
请求 `air.UniversalRecordCancelReq`，响应 `air.UniversalRecordCancelRsp`。

## 使用场景

用户明确授权取消完整 Universal Record 时使用，并确认关联产品范围和当前版本。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "billingPointOfSaleInfo": {
    "originApplication": "UAPI"
  },
  "version": 1,
  "universalRecordLocatorCode": "RECORD_EXAMPLE"
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 按订单分支和账户权限提供。 |
| `version` | 必填整数，当前 record version。 |
| `universalRecordLocatorCode` | 必填，目标 Universal Record locator。 |
| `fileFinishingInfo` | 可选，根据 provider 的文件结束规则提供。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "providerReservationStatus": [
    {
      "providerCode": "1G",
      "locatorCode": "PROVIDER_EXAMPLE",
      "cancelled": true,
      "createDate": "2027-01-01T00:00:00Z",
      "modifiedDate": "2027-01-01T01:00:00Z"
    }
  ]
}
```

## 响应读取

返回 `providerReservationStatus[]`。每项的 `providerCode`、`locatorCode`、`cancelled` 与 `cancelInfo`（如有）用于核对 provider 记录的取消结果，结合 responseMessage 判断是否存在部分失败。

## 注意事项

- 确认该 Universal Record 可能包含多个种类的预订，取消范围须符合用户请求。
- 仅取消某个酒店时选择酒店取消接口。
- 结果不明时先查询记录，避免重复执行不可逆交易。
