# Hotel Modify 酒店预订修改

MCP 工具名 `hotel_modify`，对应 `POST /api/universal/record-modify`。
请求 `air.UniversalRecordModifyReq`，响应 `air.UniversalRecordModifyRsp`。

## 使用场景

针对已存在的酒店预订添加或修改酒店特殊需求等允许变更的内容。使用 Universal Record Modify 的酒店命令。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "version": 1,
  "recordIdentifier": {
    "universalLocatorCode": "RECORD_EXAMPLE",
    "providerCode": "1G",
    "providerLocatorCode": "PROVIDER_EXAMPLE"
  },
  "universalModifyCmd": [
    {
      "key": "COMMAND_EXAMPLE",
      "hotelAdd": {
        "reservationLocatorCode": "HOTEL_RESERVATION_EXAMPLE",
        "hotelSpecialRequest": "EXAMPLE_REQUEST"
      }
    }
  ]
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 使用原预订授权范围。 |
| `version` | 必填，整数，先查询当前 Universal Record 版本。 |
| `recordIdentifier.universalLocatorCode` | 必填，Universal Record locator。 |
| `recordIdentifier.providerCode/providerLocatorCode` | 可选，按目标 provider 记录提供。 |
| `universalModifyCmd[]` | 修改指令数组，每条有 key 及所需的指令对象；酒店修改可使用 hotelAdd、hotelUpdate 或 hotelDelete，依据具体变更语义及 provider 支持。 |
| `hotelAdd.reservationLocatorCode/hotelUpdate.reservationLocatorCode` | 目标酒店预订 locator。 |
| `hotelAdd.hotelSpecialRequest/hotelUpdate.hotelSpecialRequest` | 可选字符串，示例为添加特殊需求。 |
| `hotelAdd/hotelUpdate` | 可选修改域包括 guarantee、guestInformation、loyaltyCard、reservationName、hotelBedding、bookingConfirmation；hotelUpdate 还支持 hotelRateInfo、hotelStay 等字段，验证实际可修改范围。 |
| `returnRecord/overrideMCT/continuityCheckOverride/fileFinishingInfo/queueNextModifiers/ticketAgency` | 其他可选参数，明确需要且接口支持时提供。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "universalRecord": {
    "locatorCode": "RECORD_EXAMPLE",
    "version": 2,
    "status": "Active",
    "hotelReservation": [
      {
        "locatorCode": "HOTEL_RESERVATION_EXAMPLE",
        "status": "HK"
      }
    ]
  }
}
```

## 响应读取

检查 universalRecord.version 和实际酒店预订对象的变化；检查 `universalModifyFailureInfo`（如存在）、警告及新记录状态。

## 注意事项

- Apifox 示例名为 Hotel-Modify，当前路由使用 Universal Record Modify。
- 不要使用历史版本或对不明确的 locator 执行修改。
- 是否支持修改入住日期、价格等由实际 provider 和规则决定；禁止把查询到的值凭空改写成交易结果。
