# 酒店业务调用流程

## 酒店查询及价格确认

1. 需要地区代码时先查 [参考数据](../reference-data/workflow.md)。
2. [hotel_search](search.md)：指定城市/机场、供应商定位或其他有效定位；传入入住/离店日期、房间数、人数以及 `targetBranch`。从同一个 `response.hotelSearchResult[].hotelProperty[]` 取得 `hotelChain` 和 `hotelCode`。
3. [hotel_details](details.md)：使用同一酒店和入住条件，取得 `response.requestedHotelDetails.hotelRateDetail[]`。根据实际需求匹配协议价、币种、房型和人数。
4. [hotel_rules](rules.md)：使用选定同一 `hotelRateDetail` 中的 `ratePlanType` 和原始 `base`，结合酒店、入住日期及人数查询担保和取消政策。`base` 包含币种前缀；不要用 `total`、`approximateBase` 或其他报价对象的价格替换。

搜索分页使用 `nextResultReference` 的完整引用内容（`value`、有值时的 `providerCode`），保持原查询条件。当前 Details Facade/服务层有自动调取分页面的流程；根据真实返回决定是否仍有后续页。多晚报价查看 `hotelRateByDate[]` 中的日期区间和各项金额，区分整段总价与按日价格。

## 预订与订单查询

- 用户明确授权创建预订时调用 [hotel_book](book.md)。以选中的报价、担保规则和当前真实入住人信息构造请求，检查预订响应中的 `universalRecord`、酒店确认号、状态及消息。
- 已知 provider locator 时调用 [hotel_retrieve](retrieve.md)。仅有 Universal Record locator 时走 [Record Retrieve](../record/retrieve.md)。
- [hotel_modify](modify.md) 使用最新 `version`、`recordIdentifier` 及对应修改指令。确认酒店预订 locator 与 Universal Record locator 的关系。
- [hotel_cancel](cancel.md) 使用当前 provider locator、provider code、记录版本及适用的取消规则。根据业务返回核对取消结果；网络或超时等终态不明确的情况先查询订单，避免直接重复交易。

`hotel_search`、`hotel_details`、`hotel_rules`、`hotel_retrieve` 由当前 HotelFacade 强制校验 `targetBranch`。其他交易工具依据实际账户和操作条件提供。入住日期不能早于当前日期，离店时间必须晚于入住时间（当前 HotelFacade 的 Search/Details 校验）。
