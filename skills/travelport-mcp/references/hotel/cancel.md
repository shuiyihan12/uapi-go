# Hotel Cancel 取消酒店预订

MCP 工具名 `hotel_cancel`，对应 `POST /api/hotel/cancel`。
请求 `air.HotelCancelReq`，响应 `air.HotelCancelRsp`。

## 使用场景

用户要求取消特定酒店预订，且目标、当前 GDS 记录版本和相关取消规则均已确认时调用。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "version": 1,
  "providerCode": "1G",
  "providerLocatorCode": "PROVIDER_EXAMPLE"
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 按照实际订单所属分支填写。 |
| `version` | SDK 必填整数，使用当前记录的 version。 |
| `providerCode` | 必填，目标 provider。 |
| `providerLocatorCode` | 必填，目标 provider locator。 |
| `supplierCode/supplierLocatorCode` | 可选，实际 provider/供应商取消路径需要时提供。 |
| `hotelProperty/hotelStay` | 可选，指定相应酒店与入住区间以支持需要的定位场景。 |
| `fileFinishingInfo` | 可选，provider 要求的文件结束信息；按真实合同提供。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

完整结构见 [脱敏完整样例](examples/cancel.response.json)（根据历史成功响应按当前 SDK 类型整理）。以下为主要业务字段示例，实际工具返回完整对象。

```json
{
  "universalRecord": {
    "locatorCode": "RECORD_EXAMPLE",
    "version": 2,
    "providerReservationInfo": [
      {
        "providerCode": "1G",
        "locatorCode": "PROVIDER_EXAMPLE"
      }
    ]
  }
}
```

## 响应读取

返回完整 universalRecord。对照原酒店预订是否仍存在、状态、cancelConfirmation（存在时）及响应消息确认取消。仅 HTTP 200 或 record 仍存在不足以证明指定酒店已取消。

## 注意事项

- 取消前确认订单、版本与政策；明确是否有取消费用。
- 取消酒店与取消整份 Universal Record 是不同交易范围，按用户要求选择。
- 网络超时等结果不明确时先查询真实状态，避免直接重复取消。
