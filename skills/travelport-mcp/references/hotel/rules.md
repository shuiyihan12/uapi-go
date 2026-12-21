# Hotel Rules 房价与取消规则

MCP 工具名 `hotel_rules`，对应 `POST /api/hotel/rules`。
请求 `hotel.HotelRulesReq`，响应 `hotel.HotelRulesRsp`。

## 使用场景

在选定房价后查询取消、担保、预订限制等规则；接口还支持使用酒店预订 locator 进行规则查询。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "hotelRulesLookup": {
    "hotelProperty": {
      "hotelChain": "XX",
      "hotelCode": "HOTEL_EXAMPLE"
    },
    "hotelStay": {
      "checkinDate": "2027-03-01",
      "checkoutDate": "2027-03-02"
    },
    "ratePlanType": "RATE_FROM_DETAILS",
    "base": "CNY500.00",
    "hotelRulesModifiers": {
      "numberOfAdults": 2,
      "numberOfRooms": 1
    }
  }
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 当前 HotelFacade 必填。 |
| `hotelRulesLookup` | 按已选报价进行查询时提供，包含以下酒店、入住区间和价格字段。 |
| `hotelRulesLookup.hotelProperty` | hotelChain 和 hotelCode 应来自选定酒店。 |
| `hotelRulesLookup.hotelStay` | 同一报价的入住、离店日期。 |
| `hotelRulesLookup.ratePlanType` | 报价对象中的 ratePlanType。 |
| `hotelRulesLookup.base` | 同一报价的 base，包含币种前缀。 |
| `hotelRulesLookup.rulesDetailReqd` | 可选，按上游支持的规则详情条件填写。 |
| `hotelRulesLookup.hotelRulesModifiers` | 可选，包括 numberOfAdults、numberOfRooms、totalOccupants、numberOfChildren、permittedProviders、hotelBedding、rateCategory、corporateDiscountID、key。延续选定报价的筛选信息。 |
| `hotelReservationLocatorCode` | 可选，根据已有酒店预订 locator 查询规则时使用。 |
| `returnAmenities` | 可选，是否请求设施。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "hotelRateDetail": [
    {
      "ratePlanType": "RATE_FROM_DETAILS",
      "base": "CNY500.00",
      "cancelInfo": {
        "cancelDeadline": "2027-02-28T18:00:00",
        "cancelPenaltyAmount": "CNY500.00"
      },
      "guaranteeInfo": {
        "guaranteeType": "Guarantee"
      }
    }
  ],
  "hotelRuleItem": [
    {
      "name": "Example",
      "text": [
        "EXAMPLE_POLICY"
      ]
    }
  ]
}
```

## 响应读取

优先阅读 `hotelRuleItem[].name` 和 `text`、`hotelRateDetail[].cancelInfo`、`guaranteeInfo`。取消信息可能同时有 cancelDeadline、cancelPenaltyAmount、numberOfNights、cancelPenaltyPercent、nonRefundableStayIndicator、cancellationPolicy 和文本；根据规则实际表达确定费用、截止时间及是否允许取消。担保信息可能包含 guaranteeType、absoluteDeadline、depositAmount、depositNights、depositPercent、guaranteePaymentType。

## 注意事项

- 不要将 total 或 approximateBase 复制为 base；不可混合不同房价记录的价格与 ratePlanType。
- 规则文本和结构化字段同时存在时核对语义；无法确定截止时间或收费规则时保留原文并明确待确认。
- Apifox Demo 使用按报价查询的方式。
