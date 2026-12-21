# Hotel Search 酒店可售性搜索

MCP 工具名 `hotel_search`，对应 `POST /api/hotel/search`。
请求 `hotel.HotelSearchAvailabilityReq`，响应 `HotelSearchAvailabilityOutput`。

## 使用场景

通过城市、机场或供应商酒店定位搜索可售酒店。必须提供分支、有效定位和入住区间。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "hotelSearchLocation": {
    "hotelLocation": {
      "location": "PEK",
      "locationType": "City"
    }
  },
  "hotelStay": {
    "checkinDate": "2027-03-01",
    "checkoutDate": "2027-03-02"
  },
  "hotelSearchModifiers": {
    "numberOfAdults": 2,
    "numberOfRooms": 1
  }
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 当前 HotelFacade 必填，使用授权分支。 |
| `hotelSearchLocation.hotelLocation` | 城市/机场定位；location 为 IATA 代码，locationType 为 City 或 Airport。 |
| `hotelSearchLocation.vendorLocation[]` | 供应商定位；同一项包含 providerCode、vendorCode、vendorLocationID。Apifox 示例使用这种方式。 |
| `hotelSearchLocation.hotelAddress/referencePoint/coordinateLocation/distance` | 其他 XSD 定位方式，按业务需求和 provider 支持提供，至少一种有效定位。 |
| `hotelStay.checkinDate/checkoutDate` | 必填，YYYY-MM-DD，入住不得早于当天，离店晚于入住。 |
| `hotelSearchModifiers.numberOfAdults/numberOfRooms` | 可选，整数，根据实际入住人数和房间数填写。 |
| `hotelSearchModifiers.numberOfChildren` | 可选对象，count 及 age 数组描述儿童人数和年龄。 |
| `hotelSearchModifiers.preferredCurrency` | 可选，目标显示币种。 |
| `hotelSearchModifiers.availableHotelsOnly` | 可选，仅请求可售酒店。 |
| `hotelSearchModifiers.hotelName` | 可选，酒店名称过滤。 |
| `hotelSearchModifiers.permittedChains/prohibitedChains/permittedProviders` | 可选对象，限定/排除酒店连锁或 provider；按 XSD 结构填写。 |
| `hotelSearchModifiers.corporateDiscountID` | 可选数组，协议代码 value 及 negotiatedRateCode。 |
| `hotelSearchModifiers.rateCategory/hotelRating/hotelBedding/amenities/hotelTransportation` | 可选，根据报价类型、星级、床型、设施与交通需求增加。 |
| `hotelSearchModifiers.isRelaxed/aggregateResults/returnPropertyDescription/returnAmenities/numOfRatePlans/maxWait` | 可选，控制搜索行为、描述、设施、价格计划数量、等待时间。 |
| `hotelSearchModifiers.loyaltyCard/searchPriority/bookingGuestInformation` | 可选；仅在业务需要时提供会员、搜索优先级和入住信息。 |
| `policyReference/pointOfSale` | 可选，使用实际策略组及销售点数据。 |
| `nextResultReference` | 后续分页时使用上次返回的完整引用数组。 |

公共字段见 [公共请求响应](../common/request-response.md)。

供应商定位的请求示例：

```json
{
  "targetBranch": "P_EXAMPLE",
  "hotelSearchLocation": {
    "vendorLocation": [
      {
        "providerCode": "1G",
        "vendorCode": "XX",
        "vendorLocationID": "VENDOR_LOCATION_EXAMPLE"
      }
    ]
  },
  "hotelStay": {
    "checkinDate": "2027-03-01",
    "checkoutDate": "2027-03-02"
  },
  "hotelSearchModifiers": {
    "numberOfAdults": 2,
    "numberOfRooms": 1
  }
}
```

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "response": {
    "hotelSearchResult": [
      {
        "hotelProperty": [
          {
            "hotelChain": "XX",
            "hotelCode": "HOTEL_EXAMPLE",
            "name": "EXAMPLE HOTEL",
            "availability": "Available"
          }
        ]
      }
    ],
    "nextResultReference": [
      {
        "value": "PAGE_TOKEN_EXAMPLE",
        "providerCode": "1G"
      }
    ]
  }
}
```

## 响应读取

当前返回 `response.hotelSearchResult[]`；每个结果的 `hotelProperty[]` 是酒店数组。从同一酒店对象取得 `hotelChain` 与 `hotelCode` 用于详情请求。`vendorLocation[]`、`rateInfo[]`、`hotelSearchError` 等按实际响应处理。`nextResultReference[]` 用于分页。

## 注意事项

- 搜索日期及人数应沿用至 Hotel Details 和 Rules。
- 供应商 `vendorLocationID` 与酒店 `hotelCode` 语义不同。
- 搜索可售或展示价格需要经过详情和规则确认。
