# ReferenceDataRetrieve 目录数据获取

MCP 工具名 `reference_data_retrieve`，对应 `POST /api/util/reference-data-retrieve`。
请求 `util.ReferenceDataRetrieveReq`，响应 `util.ReferenceDataRetrieveRsp`。

## 使用场景

获取一种参考数据的列表和代码，例如国家、城市、机场、币种、酒店设施等。需要精确查名称或代码时可使用 [Search](search.md)。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "typeCode": "HotelAmenities",
  "languageCode": "ZH-HANS",
  "referenceDataSearchModifiers": {
    "maxResults": 899,
    "startFromResult": 0,
    "providerCode": "1G"
  }
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `typeCode` | 必填。目录类别；Country、City、Airport、Currency、HotelAmenities、HotelTaxType、HotelRateCategory、HotelMealPlans、ReferencePointSearch 等以 XSD 的类别清单和服务支持为准。 |
| `languageCode` | 可选。返回语言；Apifox 示例为 ZH-HANS。 |
| `referenceDataSearchModifiers.maxResults` | 可选，整数，XSD 默认 20，最小 1；实际按需求控制返回数量。 |
| `referenceDataSearchModifiers.startFromResult` | 可选，整数，XSD 默认 0；跳过结果的偏移量。 |
| `referenceDataSearchModifiers.providerCode` | 可选。指定 provider，例如 1G。 |
| `referenceDataSearchModifiers.railStationLocationModifiers` | 可选，仅用于铁路站点目录的筛选。 |
| `requestReferenceDataItem.requestAmenity` | 可选，酒店设施数据过滤项，根据所查类别填写。 |
| `targetBranch` | 可选，只有确需分支模拟时提供。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "moreResults": true,
  "referenceDataItem": [
    {
      "deprecated": false,
      "code": "AMENITY_CODE",
      "name": "EXAMPLE_AMENITY",
      "description": "EXAMPLE",
      "additionalInfo": [
        "EXAMPLE"
      ]
    }
  ]
}
```

## 响应读取

读取 `referenceDataItem[]`，每项含代码、名称、描述、附加信息以及 `deprecated`。`moreResults` 是布尔值，决定是否还有数据。

## 注意事项

- 上述请求源于 Util/ReferenceData 的 Apifox 示例。
- 下一页偏移使用本次返回的实际条数推进，保持类型、语言和 provider 一致。
- 不将过期的目录项自动当作可用业务代码。
