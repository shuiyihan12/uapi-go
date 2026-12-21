# Universal Record Search 查找预订记录

MCP 工具名 `record_search`，对应 `POST /api/universal/record-search`。
请求 `air.UniversalRecordSearchReq`，响应 `air.UniversalRecordSearchRsp`。

## 使用场景

已掌握 provider locator，或拥有足够的酒店、日期、旅客条件但尚无 Universal Record locator 时搜索。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "providerCode": "1G",
  "universalRecordSearchModifiers": {
    "includeAllNames": true
  },
  "hotelReservationCriteria": {
    "hotelChainCode": "XX",
    "hotelCode": "HOTEL_EXAMPLE",
    "checkInDate": {
      "specificDate": "2027-03-01"
    }
  },
  "travelerCriteria": {
    "nameCriteria": {
      "firstName": "FIRST",
      "lastName": "LAST"
    },
    "phoneNumber": "PHONE_FROM_INPUT"
  }
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 按实际授权分支提供。 |
| `providerCode/providerLocatorCode` | 可选，根据已知 provider 记录查询。 |
| `recordStatus/ticketStatus/passiveOnly` | 可选，按实际支持的记录状态、出票状态和被动记录筛选。 |
| `universalRecordSearchModifiers` | 可选搜索控制项，includeAllNames 为布尔值，其他条件按生成 BaseSearchModifiers 和实际场景填写。 |
| `hotelReservationCriteria.hotelChainCode/hotelCode/hotelConfirmation/location/passiveOnly` | 可选，明确目标酒店、确认号、位置或被动段条件。 |
| `hotelReservationCriteria.checkInDate` | 可选，specificDate 或 dateRange（startDate/endDate）两种结构，按实际条件选择。 |
| `travelerCriteria.nameCriteria.firstName/lastName` | 按真实旅客姓名检索。 |
| `travelerCriteria.phoneNumber/vIPOnly/appliedProfileCriteria` | 可选，电话、VIP 或档案筛选。 |
| `actionDate/clientId/externalSearchIndex/restrictToProfileId/searchAgent/searchAccount` | 其他可选检索维度。 |
| `airReservationCriteria/vehicleReservationCriteria/railReservationCriteria` | 其他产品条件，根据用户明确业务范围使用。 |

公共字段见 [公共请求响应](../common/request-response.md)。

已知 provider locator 时可以使用较小的请求：

```json
{
  "targetBranch": "P_EXAMPLE",
  "providerCode": "1G",
  "providerLocatorCode": "PROVIDER_EXAMPLE"
}
```

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "moreResults": false,
  "universalRecordSearchResult": [
    {
      "universalRecordLocatorCode": "RECORD_EXAMPLE",
      "earliestTravelDate": "2027-03-01",
      "recordStatus": "Active"
    }
  ]
}
```

## 响应读取

返回 `universalRecordSearchResult[]`，使用真实 universalRecordLocatorCode、earliestTravelDate、createdDate、recordStatus、productInfo 等识别匹配记录。`moreResults` 表示仍有结果；按实际搜索修饰器使用分页条件。

## 注意事项

- 建议尽可能明确筛选范围，避免将同名旅客的记录当作目标。
- Apifox 请求中的 `iniversalRecordSearchModifiers` 拼写必须修正，注释需要删除。
- 选择目标后通过 Record Retrieve 取得详细记录及最新版本。
