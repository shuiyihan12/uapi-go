# MCP 连接、鉴权及部署配置

## Agent 接入

将完整 `travelport-mcp/` 文件夹提供给 Agent 或安装到客户端支持的 Skill 目录。用户提供 MCP 地址和 MCP API Key 即可。连接采用 Streamable HTTP，请求头名称为 `Authorization`，请求头值为 `Bearer <API Key>`。

支持 `headers` JSON 配置的客户端示例：

```json
{
  "mcpServers": {
    "travelport": {
      "url": "https://uapi.example.com/mcp",
      "headers": {
        "Authorization": "Bearer <API Key>"
      }
    }
  }
}
```

支持专用 Bearer Token 输入框的客户端通常直接填写 API Key，由客户端拼接 `Bearer` 前缀。Codex 的环境变量引用配置示例：

```toml
[mcp_servers.travelport]
url = "https://uapi.example.com/mcp"
bearer_token_env_var = "MCP_API_TOKEN"
```

`bearer_token_env_var` 是 Codex 配置项，`MCP_API_TOKEN` 是示例中的客户端环境变量名称，可以自行命名。实际 Key 放在客户端的安全凭据或环境配置中。连接成功后使用工具发现能力确认可用工具名称。客户端配置方式以其实际支持能力为准。

## 服务端部署配置

当前 Go 项目以 `.env`/环境变量读取 daemon 配置。MCP 采用相同方式，部署环境中的示意配置如下：

```dotenv
TRAVELPORT_AUTHORIZATION="Basic <GDS_CREDENTIALS>"
TRAVELPORT_REGION=apac
UAPI_MCP_API_KEYS='["<AGENT_KEY_1>","<AGENT_KEY_2>"]'
```

- `TRAVELPORT_AUTHORIZATION` 是出站 GDS 所需的完整 Authorization 头值，`TRAVELPORT_REGION` 是可选区域，缺省沿用 `UAPI_ENDPOINT`。Region 选择生产端点；测试环境使用实际测试 Endpoint。
- `UAPI_MCP_API_KEYS` 是独立的 MCP Key 数组，非空数组启用 MCP，空数组或未配置时关闭。更改配置后重启 daemon。全部有效 Key 共享部署的 Travelport 账户和工具权限。部署时通过安全配置设置真实值。调用方名称可在 `.env` 的注释中维护，日志通过已校验 Key 的掩码前缀和 `key_id`（摘要标识）区分。
- 现有 `UAPI_USER_AGENT` 用于出站 SOAP 请求。`OriginApplication` 显式请求值优先，MCP 公共请求处理用可选 `UAPI_ORIGIN_APPLICATION` 或默认 `UAPI` 兜底。
- `pkg/requestctx` 是 Go 内部的请求级 Context 载体：MCP 入口将服务端部署配置中的 GDS 凭据与区域传给已有 SOAP Client。Agent 工具输入只包含业务参数。现有 REST 入口继续使用调用方请求头提供的 GDS 凭据。

## Tool 请求与响应

每个 MCP Tool 对应现有 SDK / Facade 的操作。工具 `arguments` 使用对应的原始 JSON 请求对象，类型、嵌套关系和字段名称由业务文档与生成类型确定。MCP 通过通用注册、严格 JSON 解码与现有校验执行操作；返回当前 SDK/Facade 完整 JSON。根据 `tools/list` 实际发布的工具 Schema 构造请求。工具顶层字段有 JSON 类型，嵌套字段的详细含义见对应业务文档。

## 排查

区分 MCP Key 校验、请求参数校验、SOAP 上游授权和 GDS 业务错误。MCP 日志包括已验证 Key 的掩码前缀、请求/响应 JSON、工具名、区域、`trace_id`、耗时与状态，已知的凭据、支付及旅客字段在 MCP JSON 日志中掩码。使用相同 `trace_id` 查阅既有 GDS REQUEST/RESPONSE 日志，原始 XML 和上游错误文本可能包含业务数据。无效 Key 返回 HTTP 401，工具执行错误通过 `isError`、`message` 和 `trace_id` 返回。进程无法连接时先检查地址、HTTPS 和 Key 配置；收到 GDS 鉴权错误时由部署方检查 Travelport 账户配置。
