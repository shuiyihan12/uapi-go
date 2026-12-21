# 参考数据调用流程

参考数据接口用于获得 Travelport 识别的国家、城市、机场、货币、酒店设施等标准代码。先明确用户需要的是某个代码，还是该类别的整份目录。

| 场景 | 接口 |
|---|---|
| 已知名称或代码，希望确认某个国家/城市/机场 | [reference_data_search](search.md) |
| 获取某类目录，例如 Country、City、HotelAmenities | [reference_data_retrieve](retrieve.md) |

1. 先选择正确的 `type`（Search）或 `typeCode`（Retrieve）。名称和代码来自用户输入或上一步已确认结果。
2. Retrieve 的 `moreResults=true` 时，用实际返回的 `referenceDataItem` 数量推进 `referenceDataSearchModifiers.startFromResult`，保持原来的 `typeCode`、语言和 provider 条件。
3. Search 按类别返回 `country`、`city`、`airport` 等数组，从匹配项获得代码。地区重名时通过国家、州省等关联字段确定目标。
4. 城市代码、机场代码和酒店供应商标识用途不同；酒店搜索选择目标定位方式，使用实际查询得到的代码。

参考数据请求的 `targetBranch` 属于条件可选字段。仅在确有分支模拟需求时填写。公共参数及响应消息见 [公共请求响应](../common/request-response.md)。
