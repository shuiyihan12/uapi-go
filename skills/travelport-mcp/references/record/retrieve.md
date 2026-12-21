# Universal Record Retrieve 记录详情

MCP 工具名 `record_retrieve`，对应 `POST /api/universal/record-retrieve`。
请求 `air.UniversalRecordRetrieveReq`，响应 `air.UniversalRecordRetrieveRsp`。

## 使用场景

已知 Universal Record locator 时查询完整记录。接口也支持 providerReservationInfo 方式。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "universalRecordLocatorCode": "RECORD_EXAMPLE"
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 按实际授权分支提供。 |
| `universalRecordLocatorCode` | Universal Record 查询方式的记录定位码。 |
| `providerReservationInfo` | 按 provider 记录检索时使用对象，包含 providerCode、providerLocatorCode、可选 supplierCode。 |
| `viewOnlyInd` | 可选，按接口支持的只读查看行为填写。 |
| `travelerLastName/travelerFirstName` | 可选，补充旅客身份查询条件。 |
| `returnUnmaskedData` | 需要额外授权的敏感返回字段选项，只有明确业务需求和权限时使用。 |

公共字段见 [公共请求响应](../common/request-response.md)。

## 响应示例

以下为依据当前生成响应类型构造的结构示例，Apifox 未保存该接口的实际响应；未执行实时 GDS 调用。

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
        "status": "HK"
      }
    ]
  }
}
```

## 响应读取

返回 `universalRecord` 对象，读取 locatorCode、version、status、providerReservationInfo、hotelReservation、其他产品记录及旅客关联。`updated`（存在时）是记录更新指示。

## 注意事项

- 在修改或取消前重新查询最新 version。
- 定位码属于不同记录层级，按 [记录流程](workflow.md) 核对。
- 查询展示应只输出用户所需的相关业务信息。
