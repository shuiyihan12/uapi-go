# Hotel Details 酒店详情和房价

MCP 工具名 `hotel_details`，对应 `POST /api/hotel/details`。
请求 `hotel.HotelDetailsReq`，响应 `HotelDetailsOutput`。

## 使用场景

获取选定酒店的详情、房型和报价。沿用搜索返回的连锁代码、酒店代码和实际入住条件。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "hotelProperty": {
    "hotelChain": "XX",
    "hotelCode": "HOTEL_EXAMPLE"
  },
  "hotelDetailsModifiers": {
    "hotelStay": {
      "checkinDate": "2027-03-01",
      "checkoutDate": "2027-03-02"
    },
    "numberOfAdults": 2,
    "numberOfRooms": 1,
    "rateRuleDetail": "Complete",
    "preferredCurrency": "CNY"
  }
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 当前 HotelFacade 必填。 |
| `hotelProperty.hotelChain/hotelCode` | 当前业务层要求均非空，从同一搜索结果取得。 |
| `hotelDetailsModifiers.hotelStay` | 查询价格时填写入住、离店日期；提供 modifiers 时日期按业务层校验。 |
| `hotelDetailsModifiers.numberOfAdults/numberOfRooms/totalOccupants` | 可选，实际成人、房间、总入住人数。 |
| `hotelDetailsModifiers.numberOfChildren` | 可选，count 及 age 数组。 |
| `hotelDetailsModifiers.rateRuleDetail` | 可选枚举：None（无详情规则）、RatePlansOnly（房价计划）、Complete（完整规则详情）。当前代码会规范大小写和部分别名。 |
| `hotelDetailsModifiers.preferredCurrency` | 可选，目标币种。 |
| `hotelDetailsModifiers.corporateDiscountID[]` | 可选，每项 value 是协议代码，negotiatedRateCode 指示是否为协议价代码。 |
| `hotelDetailsModifiers.processAllNegoRatesInd` | 可选，按业务需求获取全部协议价。 |
| `hotelDetailsModifiers.maxWait` | 可选，等待上限，单位和 provider 支持以对应 XSD 为准。 |
| `hotelDetailsModifiers.permittedProviders/loyaltyCard/hotelBedding/rateCategory/bookingGuestInformation/key` | 可选，高级过滤、会员、床型、价格分类及关联信息。 |
| `returnMediaLinks/returnGuestReviews` | 可选，是否返回媒体链接和点评。 |
| `policyReference/hostToken/nextResultReference` | 可选，实际策略组、上游 token 和分页引用，各字段保留原结构。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

完整结构见 [脱敏完整样例](examples/details.response.json)（根据历史成功响应按当前 SDK 类型整理）。以下为主要业务字段示例，实际工具返回完整对象。

```json
{
  "response": {
    "requestedHotelDetails": {
      "hotelProperty": {
        "hotelChain": "XX",
        "hotelCode": "HOTEL_EXAMPLE"
      },
      "hotelRateDetail": [
        {
          "ratePlanType": "RATE_FROM_DETAILS",
          "base": "CNY500.00",
          "tax": "CNY30.00",
          "total": "CNY530.00",
          "hotelRateByDate": [
            {
              "effectiveDate": "2027-03-01",
              "expireDate": "2027-03-02",
              "base": "CNY500.00"
            }
          ]
        }
      ]
    }
  }
}
```

## 响应读取

完整响应内 `response.requestedHotelDetails.hotelRateDetail[]` 为价格列表。读取 `ratePlanType`、`base`、`tax`、`total`、`roomRateDescription`、`hotelRateByDate`、`guaranteeInfo`、`cancelInfo`、`corporateDiscountID`、`rateCategory` 等字段。用同一条报价的 `ratePlanType` 与 `base` 进行规则查询。

## 注意事项

- 价格字符串保留币种前缀。区分 approximateBase/approximateTotal 与实际原币金额，按上游语义解释。
- 多晚价格优先查看 hotelRateByDate 的日期边界与各价格项，不直接将整段价格当作逐日价格。
- 当前业务服务含详情自动分页逻辑，依据实际返回的 nextResultReference 判断结果。
- Apifox 历史响应直接含 requestedHotelDetails，当前 Facade 增加 response 外层。
