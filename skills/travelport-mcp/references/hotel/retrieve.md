# Hotel Retrieve 查询酒店预订

MCP 工具名 `hotel_retrieve`，对应 `POST /api/hotel/retrieve`。
请求 `hotel.HotelRetrieveReq`，响应 `hotel.HotelRetrieveRsp`。

## 使用场景

已知 provider locator 和 provider code 时查询对应酒店预订。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "providerCode": "1G",
  "providerLocatorCode": "PROVIDER_LOCATOR_EXAMPLE"
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 当前 HotelFacade 必填。 |
| `providerCode` | 必填，使用实际 provider，例如 1G。 |
| `providerLocatorCode` | 必填，从 providerReservationInfo 的 locatorCode 或可靠订单记录取得。 |
| `retrieveProviderReservationDetails` | 可选公共字段；仅在上游支持返回 provider 详情时指定。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

完整结构见 [脱敏完整样例](examples/retrieve.response.json)（根据历史成功响应按当前 SDK 类型整理）。以下为主要业务字段示例，实际工具返回完整对象。

```json
{
  "hotelReservation": [
    {
      "locatorCode": "HOTEL_RESERVATION_EXAMPLE",
      "status": "HK",
      "bookingConfirmation": "CONFIRMATION_EXAMPLE",
      "hotelProperty": {
        "hotelChain": "XX",
        "hotelCode": "HOTEL_EXAMPLE"
      },
      "hotelStay": {
        "checkinDate": "2027-03-01",
        "checkoutDate": "2027-03-02"
      },
      "hotelRateDetail": [
        {
          "ratePlanType": "RATE_FROM_DETAILS",
          "base": "CNY500.00"
        }
      ]
    }
  ]
}
```

## 响应读取

返回 `hotelReservation[]`。检查每个酒店记录的状态、bookingConfirmation/cancelConfirmation、酒店、入住日期、`hotelRateDetail`、担保和取消信息。

## 注意事项

- Hotel Retrieve 与 Universal Record Retrieve 使用不同定位码，不能将 hotelReservation[].locatorCode 当 provider locator。
- 如果无法通过 provider locator 确认记录，可在用户已知足够检索条件时通过 Record Search，再 Record Retrieve。
