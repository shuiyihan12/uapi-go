# System 调用流程

- [system_ping](ping.md)：验证账户和上游 System 服务可达，可发送 `payload` 检查回显。
- [system_time](time.md)：获取 GDS 系统时间，适合排查时间差。
- [system_info](info.md)：获得上游系统类型、应用版本及系统时间。

这些操作返回 System 服务 v32 响应（业务主域当前是 v55），公共请求字段来自对应版本 `common32.BaseReq`。不需要业务分支模拟时省略 `targetBranch`。MCP 认证通过后仍可能出现 Travelport 鉴权/网络错误，依据工具错误和 `traceId` 检查。连接失败与 GDS Ping 失败分别排查。[连接及鉴权说明](../common/connection.md)
