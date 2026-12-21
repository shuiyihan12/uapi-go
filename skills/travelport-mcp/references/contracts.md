# 接口合同及文档来源

## 来源和验证边界

- 请求示例参考已有接口文档，同时使用当前 `pkg/generated`、`wsdl/` 和 Facade 校验核对字段名称、类型和条件要求。
- Time、Ping、Hotel Details、Book、Retrieve、Cancel 的 `examples/` 保存脱敏历史响应结构，标识、个人资料、支付数据及金额样例经过替换。历史响应按当前 v55 生成类型重新序列化，移除已退役字段，规范日期字符串、字段大小写和 `hotelSpecialRequest` 类型；Hotel Details 使用当前 Facade 的 `response` 外层。
- 其他工具的响应示例依据当前生成类型构造，相关文件注明验证范围。历史样例已按当前 Go 类型解码验证，实际字段值和 provider 返回内容以运行时响应为准。

## 当前接口与 MCP 工具

| 工具名 | 当前 REST POST 路径 | 请求对象 | 响应对象 |
|---|---|---|---|
| `reference_data_retrieve` | `/api/util/reference-data-retrieve` | `util.ReferenceDataRetrieveReq` | `util.ReferenceDataRetrieveRsp` |
| `reference_data_search` | `/api/util/reference-data-search` | `util.ReferenceDataSearchReq` | `util.ReferenceDataSearchRsp` |
| `system_time` | `/api/system/time` | `system.TimeReq` | `system.TimeRsp` |
| `system_ping` | `/api/system/ping` | `system.PingReq` | `system.PingRsp` |
| `system_info` | `/api/system/info` | `system.SystemInfoReq` | `system.SystemInfoRsp` |
| `hotel_search` | `/api/hotel/search` | `hotel.HotelSearchAvailabilityReq` | `HotelSearchAvailabilityOutput` |
| `hotel_details` | `/api/hotel/details` | `hotel.HotelDetailsReq` | `HotelDetailsOutput` |
| `hotel_rules` | `/api/hotel/rules` | `hotel.HotelRulesReq` | `hotel.HotelRulesRsp` |
| `hotel_book` | `/api/hotel/book` | `air.HotelCreateReservationReq` | `air.HotelCreateReservationRsp` |
| `hotel_retrieve` | `/api/hotel/retrieve` | `hotel.HotelRetrieveReq` | `hotel.HotelRetrieveRsp` |
| `hotel_modify` | `/api/universal/record-modify` | `air.UniversalRecordModifyReq` | `air.UniversalRecordModifyRsp` |
| `hotel_cancel` | `/api/hotel/cancel` | `air.HotelCancelReq` | `air.HotelCancelRsp` |
| `record_search` | `/api/universal/record-search` | `air.UniversalRecordSearchReq` | `air.UniversalRecordSearchRsp` |
| `record_retrieve` | `/api/universal/record-retrieve` | `air.UniversalRecordRetrieveReq` | `air.UniversalRecordRetrieveRsp` |
| `record_cancel` | `/api/universal/record-cancel` | `air.UniversalRecordCancelReq` | `air.UniversalRecordCancelRsp` |
| `record_import` | `/api/universal/record-import` | `air.UniversalRecordImportReq` | `air.UniversalRecordImportRsp` |

## Apifox 差异

- demo/util 旧 GET `/referenceData/search`、`/referenceData/retrieve` 对应当前 POST `/api/util/reference-data-search`、`/api/util/reference-data-retrieve`。后者同时对应 Util/ReferenceData 文档，因此 17 项文档可映射为 16 个工具。
- Demo Hotel Modify 路径 `/hotel/reservation/modify` 对应当前 `/api/universal/record-modify`；Demo Record Import `/api/record/import` 对应当前 `/api/universal/record-import`。
- `VendorLocationID` 对应 Go JSON 字段 `vendorLocationID`，`OriginApplication` 对应 `originApplication`。
- Record Search 中 `iniversalRecordSearchModifiers` 拼写错误，实际为 `universalRecordSearchModifiers`；示例中含注释，调用时使用合法 JSON。
- 取消和修改的 `version` 类型为整数，Record Import 生成请求不存在 `version`。
- Hotel Book 样例有部分字段形状差异：当前 `guestInformation` 是对象、`hotelSpecialRequest` 是字符串；`bookingTraveler[].phoneNumber` 和 `email` 为对象数组。
- 当前 Hotel Search 和 Hotel Details Facade 的结果包含 `response` 包装层；其余工具按现有响应对象直接返回。

## 代码证据

- 路由：仓库的 `pkg/api/{hotel,util,system,universal}_handler.go`。
- 业务校验：`pkg/usecase/hotel_facade.go` 及各域 Facade。
- 生成类型：`pkg/generated/{hotel,air,util,common55,common32,system}`；XSD：`wsdl/`。

新增或升级接口时，核对实际 WSDL、生成 Go JSON 标签和业务校验，并更新相应业务文件。工具传入原 JSON 对象，服务端解码并调用已注册的强类型方法。响应使用同一 SDK 返回对象，Skill 中的说明用于解释重要字段和业务衔接。
