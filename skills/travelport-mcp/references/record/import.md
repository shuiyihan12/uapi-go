# Universal Record Import 导入记录

MCP 工具名 `record_import`，对应 `POST /api/universal/record-import`。
请求 `air.UniversalRecordImportReq`，响应 `air.UniversalRecordImportRsp`。

## 使用场景

已知 provider locator 和 provider code，需要将 provider 记录导入或关联到 Universal Record，且用户已请求这项操作时使用。

## 请求示例

以下 JSON 使用现有 SDK 请求结构，示例中的业务值须根据实际查询条件和授权替换。

```json
{
  "targetBranch": "P_EXAMPLE",
  "providerCode": "1G",
  "providerLocatorCode": "PROVIDER_EXAMPLE"
}
```

## 字段说明

| 字段 | 要求与含义 |
|---|---|
| `targetBranch` | 按实际账户和 provider 权限填写。 |
| `providerCode` | 必填，实际 provider。 |
| `providerLocatorCode` | 必填，实际 provider locator。 |
| `universalRecordLocatorCode` | 可选，如果接口场景要求关联到已有 Universal Record 时提供。 |
| `fileFinishingInfo` | 可选，provider 所需的文件结束信息。 |
| `returnUnmaskedData` | 可选，只有具备相应数据权限且业务需要时使用。 |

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
    ]
  }
}
```

## 响应读取

从返回的 `universalRecord.locatorCode` 得到 Universal Record locator，核对 providerReservationInfo 是否与拟导入的 provider 记录相符。之后用 Record Retrieve 查询详情。

## 注意事项

- 当前 UniversalRecordImportReq 没有 version 字段，Apifox 的旧示例需要去掉该字段。
- 导入属于状态变更。已有 Universal Record 时先确认是否有必要导入，以免重复执行。
