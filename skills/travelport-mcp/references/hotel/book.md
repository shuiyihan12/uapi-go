# Hotel Book 创建酒店预订

MCP 工具名 `hotel_book`，对应 `POST /api/hotel/book`。
请求 `air.HotelCreateReservationReq`，响应 `air.HotelCreateReservationRsp`。

## 使用场景

用户明确选择酒店、价格、入住条件并要求下单时，使用已确认的报价和担保条件创建酒店预订。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "billingPointOfSaleInfo": {
    "originApplication": "UAPI"
  },
  "bookingTraveler": [
    {
      "bookingTravelerName": {
        "first": "FIRST",
        "last": "LAST"
      },
      "phoneNumber": [
        {
          "number": "PHONE_FROM_INPUT"
        }
      ],
      "email": [
        {
          "emailID": "traveler@example.invalid"
        }
      ]
    }
  ],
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
  ],
  "guestInformation": {
    "numberOfAdults": {
      "value": "2"
    },
    "numberOfRooms": 1
  },
  "mandatoryRateMatch": true,
  "hotelSpecialRequest": "EXAMPLE_REQUEST",
  "guarantee": {
    "type": "Guarantee",
    "creditCard": {
      "type": "VI",
      "number": "CARD_FROM_AUTHORIZED_INPUT",
      "expDate": "EXP_FROM_AUTHORIZED_INPUT"
    }
  },
  "retrieveProviderReservationDetails": true
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 业务上根据已授权分支提供，并与查询报价时一致。 |
| `hotelProperty/hotelStay` | XSD 请求中必需，选定酒店及同一报价入住区间。 |
| `hotelRateDetail[]` | 选定报价记录，按实际要求携带 ratePlanType、base 及原报价值相关字段。 |
| `bookingTraveler[]` | 旅客对象数组，bookingTravelerName.first/last 以及业务所需的电话、邮箱等真实旅客信息；phoneNumber/email 为对象数组。 |
| `guestInformation` | 对象，numberOfRooms 为整数，numberOfAdults.value 为字符串；numberOfChildren、extraChild 等按实际入住人员填写。 |
| `guarantee` | 可选/条件必需，取决于选定报价担保规则。type 为担保类型，creditCard.type/number/expDate 仅按实际允许的支付方式提供；也可按合同提供其他担保信息。 |
| `mandatoryRateMatch` | 可选，布尔值；true 表示支持的 provider 上价格不匹配则不完成预订。 |
| `userAcceptance` | 可选，布尔值；仅当已确认旅客接受适用的价格和政策时使用。 |
| `hotelSpecialRequest` | 可选字符串，当前 Go 类型不是数组。 |
| `retrieveProviderReservationDetails` | 可选，是否取回 provider reservation 详情。 |
| `formOfPayment/pointOfSale/bookingSource/promotionCode/loyaltyCard` | 按实际请求类型和接口支持的支付、销售渠道或预订来源字段使用；本请求的会员字段可在对应旅客结构中提供。 |
| `retainReservation/statusCode/bookingConfirmation/reservationName/email/phoneNumber/hostToken/hotelBedding/associatedRemark/thirdPartyInformation/reviewBooking/actionStatus/hotelCommission` | 其他可选字段，依照 provider 支持及实际交易场景使用。 |
| `universalRecordLocatorCode/providerLocatorCode/providerCode/version` | 继承自创建记录的公共结构；在向既有记录创建产品时依实际要求使用。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

完整结构见 [脱敏完整样例](examples/book.response.json)（根据历史成功响应按当前 SDK 类型整理）。以下为主要业务字段示例，实际工具返回完整对象。

```json
{
  "universalRecord": {
    "locatorCode": "RECORD_EXAMPLE",
    "version": 1,
    "status": "Active",
    "providerReservationInfo": [
      {
        "providerCode": "1G",
        "locatorCode": "PROVIDER_EXAMPLE"
      }
    ],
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
}
```

## 响应读取

从 `universalRecord.locatorCode` 读取 Universal Record locator，`providerReservationInfo[].locatorCode` 是 provider locator，`hotelReservation[].locatorCode` 是酒店产品 locator。检查酒店状态、bookingConfirmation、最终价格、`hotelRateChangedInfo` 和响应警告。

## 注意事项

- 预订前确认报价、取消政策、担保规则及用户明确的交易授权。仅使用真实且已授权的旅客和支付资料。
- 占位卡号、旅客姓名和联系方式不得直接用于真实请求。
- 超时或结果不明确时先通过记录查询确认状态，避免生成重复预订。
- Apifox 示例有 guestInformation 数组、hotelSpecialRequest 数组和部分旅客字段形态差异，当前 SDK 形态见上述示例。
