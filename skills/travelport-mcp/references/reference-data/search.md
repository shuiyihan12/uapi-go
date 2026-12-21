# ReferenceDataSearch 参考数据搜索

MCP 工具名 `reference_data_search`，对应 `POST /api/util/reference-data-search`。
请求 `util.ReferenceDataSearchReq`，响应 `util.ReferenceDataSearchRsp`。

## 使用场景

当已知国家、城市或机场名称/代码，需要查找指定参考数据时调用；适合确认目的地定位代码。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "referenceDataSearchItem": [
    {
      "type": "Country",
      "name": "China"
    }
  ]
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `referenceDataSearchItem` | 搜索项数组，XSD 至少 1 项；每项包含 type。可按条件加入多个项。 |
| `referenceDataSearchItem[].type` | 必填，所查数据类别，如 Country、City、Airport，以服务实际支持为准。 |
| `referenceDataSearchItem[].code` | 可选，已知代码时使用。 |
| `referenceDataSearchItem[].name` | 可选，已知名称时使用；至少提供有效的检索条件。 |
| `referenceDataSearchModifiers` | 可选，可使用 maxResults、startFromResult、providerCode；铁路站点筛选使用 railStationLocationModifiers。 |
| `targetBranch` | 可选，确需分支模拟时提供。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

```json
{
  "country": [
    {
      "code": "CN",
      "name": "China",
      "currencyCode": "CNY",
      "continent": "AS"
    }
  ]
}
```

## 响应读取

按所查类别读取 `country[]`、`city[]`、`airport[]`、`currency[]` 等数组。国家代码、城市代码和机场代码的用途不同。

## 注意事项

- Demo GET 没有实际请求体示例，本请求依据当前 v55 XSD 和 Go 类型构建。
- 遇到名称重名，核对结果的 `countryCode`、`stateCode`、`cityCode` 等真实关联字段。
