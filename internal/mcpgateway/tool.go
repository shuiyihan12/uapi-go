package mcpgateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shuiyihan12/uapi-go/pkg/requestctx"
	"github.com/shuiyihan12/uapi-go/pkg/trace"
	"go.uber.org/zap"
)

// registerTool takes the original request object as MCP arguments. The generic
// handler decodes the WSDL-generated type and delegates to its business facade.
// The published InputSchema is derived from TReq by reflection so clients send
// each top-level argument with the right JSON type. Detailed parameter
// descriptions and examples live in the repository Skill.
func registerTool[TReq, TRsp any](g *gateway, name, description string, readOnly bool, call func(context.Context, *TReq) (*TRsp, error)) {
	g.server.AddTool(&mcp.Tool{
		Name:        name,
		Description: description + " Arguments: original UAPI request JSON as documented in the Skill.",
		InputSchema: inputSchema(reflect.TypeOf((*TReq)(nil)).Elem()),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly},
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		if req.Extra != nil {
			if id := strings.TrimSpace(req.Extra.Header.Get("X-Trace-Id")); id != "" {
				ctx = trace.WithTraceID(ctx, id)
			}
		}
		ctx, traceID := trace.Ensure(ctx)
		// The HTTP bearer token authenticates the MCP caller. Only the configured
		// Travelport credentials and region are passed to the shared SOAP client.
		ctx = requestctx.WithAuthorization(ctx, g.config.Authorization)
		ctx = requestctx.WithRegion(ctx, g.config.Region)

		region := g.config.Region
		if region == "" {
			region = "default (UAPI_ENDPOINT)"
		}
		logger := g.logger.WithContext(ctx).With(zap.String("source", "mcp"), zap.String("tool", name), zap.String("region", region))
		if req.Extra != nil && req.Extra.TokenInfo != nil {
			info := req.Extra.TokenInfo
			logger = logger.With(zap.Any("api_key_prefix", info.Extra["key_prefix"]), zap.String("key_id", info.UserID[:min(12, len(info.UserID))]))
		} else {
			return errorResult(traceID, fmt.Errorf("MCP API key authentication required")), nil
		}
		start := time.Now()
		logger.Info("MCP request", zap.String("request", redactedJSON(req.Params.Arguments)))

		var input TReq
		if err := decodeRequest(req.Params.Arguments, &input, g.config.OriginApplication); err != nil {
			result := errorResult(traceID, err)
			logger.Warn("MCP response", zap.Bool("is_error", true), zap.Any("response", result.StructuredContent), zap.Duration("duration", time.Since(start)))
			return result, nil
		}
		response, err := call(ctx, &input)
		if err != nil {
			result := errorResult(traceID, err)
			logger.Warn("MCP response", zap.Bool("is_error", true), zap.Any("response", result.StructuredContent), zap.Duration("duration", time.Since(start)))
			return result, nil
		}
		data, err := json.Marshal(response)
		if err != nil {
			result := errorResult(traceID, fmt.Errorf("failed to serialize SDK response: %w", err))
			logger.Error("MCP response", zap.Bool("is_error", true), zap.Any("response", result.StructuredContent), zap.Duration("duration", time.Since(start)))
			return result, nil
		}
		logger.Info("MCP response", zap.Bool("is_error", false), zap.String("response", redactedJSON(data)), zap.Duration("duration", time.Since(start)))
		// Text content supports clients that only consume ordinary MCP content;
		// structured content exposes the same complete SDK JSON to other clients.
		return &mcp.CallToolResult{
			Meta:              mcp.Meta{"trace_id": traceID},
			Content:           []mcp.Content{&mcp.TextContent{Text: string(data)}},
			StructuredContent: json.RawMessage(data),
		}, nil
	})
	g.toolCount++
}

// decodeRequest enforces the SDK's JSON contract before applying the MCP
// origin-application fallback to request types with a billing element.
func decodeRequest(raw json.RawMessage, input any, originApplication string) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	if raw[0] != '{' {
		return fmt.Errorf("tool arguments must be a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		return fmt.Errorf("invalid UAPI request: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return fmt.Errorf("tool arguments must contain a single JSON object")
	}
	// Common32 and Common55 embed BillingPointOfSaleInfo as a struct field.
	// Inspect that shared field by name so all generated request types can use
	// the same fallback without changing WSDL-generated types or explicit values.
	billing := reflect.ValueOf(input).Elem().FieldByName("BillingPointOfSaleInfo")
	if billing.IsValid() && billing.Kind() == reflect.Struct {
		origin := billing.FieldByName("OriginApplication")
		if origin.IsValid() && origin.CanSet() && origin.Kind() == reflect.String && strings.TrimSpace(origin.String()) == "" {
			origin.SetString(originApplication)
		}
	}
	return nil
}

// errorResult reports operation failures as MCP tool results so the agent
// can read the message and correlate it with gateway and SOAP logs.
func errorResult(traceID string, err error) *mcp.CallToolResult {
	response := map[string]string{"message": err.Error(), "trace_id": traceID}
	data, _ := json.Marshal(response)
	return &mcp.CallToolResult{
		Meta:              mcp.Meta{"trace_id": traceID},
		Content:           []mcp.Content{&mcp.TextContent{Text: string(data)}},
		StructuredContent: response,
		IsError:           true,
	}
}
