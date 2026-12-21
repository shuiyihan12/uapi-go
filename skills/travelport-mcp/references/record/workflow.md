# Universal Record 调用流程

Travelport 返回多类定位码，先确认用户提供的值来自哪个响应字段。

| 类型 | 字段来源 | 用途 |
|---|---|---|
| Universal Record locator | `universalRecord.locatorCode` 或 `universalRecordSearchResult[].universalRecordLocatorCode` | Record Retrieve、Record Cancel、Record Modify 的记录标识 |
| Provider locator | `universalRecord.providerReservationInfo[].locatorCode`，同一对象的 `providerCode` | 酒店 Retrieve/Cancel、Record Import 或 provider 条件搜索 |
| 酒店预订 locator | `universalRecord.hotelReservation[].locatorCode` | Hotel Modify 指令的 `reservationLocatorCode` |
| 酒店确认号 | `hotelReservation[].bookingConfirmation` | 酒店确认及查询条件，需结合 provider/记录上下文 |

1. 没有明确 locator 且掌握足够的酒店、入住日期或旅客信息时使用 [record_search](search.md)。从匹配项获取 `universalRecordLocatorCode`；可能有多条匹配，需要核对用户要操作的记录。
2. 通过 [record_retrieve](retrieve.md) 获取完整记录及当前 `version`，并检查关联的 provider 记录和预订产品。
3. provider 记录尚未被当前 Universal Record 访问路径导入且用户明确要求导入时，使用 [record_import](import.md)。
4. 用户请求取消整份记录时使用 [record_cancel](cancel.md)，确认该记录可能包含多个旅行产品。只处理酒店时使用酒店领域的相应操作。

修改和取消使用最新记录版本。调用失败、超时之后先查询记录以确认当前状态。有关公共请求与错误处理见 [request-response.md](../common/request-response.md)。
