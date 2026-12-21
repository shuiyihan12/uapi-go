package mcpgateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shuiyihan12/uapi-go/pkg/logging"
	"github.com/shuiyihan12/uapi-go/pkg/manager"
	"github.com/shuiyihan12/uapi-go/pkg/usecase"
)

type bearerTransport struct{ key string }

func (t bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	copy := req.Clone(req.Context())
	copy.Header.Set("Authorization", "Bearer "+t.key)
	return http.DefaultTransport.RoundTrip(copy)
}

func TestGatewayRoundTrip(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if got := r.Header.Get("Authorization"); got != "Basic test-gds-account" {
			t.Errorf("wrong upstream Authorization: %q", got)
		}
		if r.Header.Get("X-Trace-Id") == "" {
			t.Error("missing upstream trace ID")
		}
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/xml")
		switch {
		case strings.Contains(string(body), "ReferenceDataRetrieveReq"):
			if !strings.Contains(string(body), `OriginApplication="EXAMPLE"`) || !strings.Contains(string(body), `TypeCode="Country"`) {
				t.Errorf("reference data request did not preserve explicit parameters: %s", body)
			}
			_, _ = io.WriteString(w, `<SOAP:Envelope xmlns:SOAP="http://schemas.xmlsoap.org/soap/envelope/"><SOAP:Body><ReferenceDataRetrieveRsp xmlns="http://www.travelport.com/schema/util_v55_0" MoreResults="false"><ReferenceDataItem Deprecated="false" Code="CN" Name="China"/></ReferenceDataRetrieveRsp></SOAP:Body></SOAP:Envelope>`)
		case strings.Contains(string(body), "PingReq"):
			if !strings.Contains(string(body), `OriginApplication="UAPI"`) || !strings.Contains(string(body), "mcp-check") {
				t.Errorf("ping should contain caller payload and default origin: %s", body)
			}
			_, _ = io.WriteString(w, `<SOAP:Envelope xmlns:SOAP="http://schemas.xmlsoap.org/soap/envelope/"><SOAP:Body><PingRsp xmlns="http://www.travelport.com/schema/system_v32_0"><Payload>mcp-check</Payload></PingRsp></SOAP:Body></SOAP:Envelope>`)
		default:
			t.Errorf("unexpected upstream call: %s", body)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer upstream.Close()
	config := manager.DefaultServiceConfig()
	config.BaseEndpoint = upstream.URL
	config.Logger = logging.Noop()
	mgr, err := manager.NewServiceManager(config)
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()
	server := httptest.NewServer(NewHandler(Config{
		APIKeys: []string{"test-agent-key-one", "test-agent-key-two"}, Authorization: "Basic test-gds-account", OriginApplication: "UAPI",
	}, "test", logging.Noop(), Facades{
		Hotel: usecase.NewHotelFacade(mgr), Universal: usecase.NewUniversalFacade(mgr),
		Util: usecase.NewUtilFacade(mgr), System: usecase.NewSystemFacade(mgr),
	}))
	defer server.Close()
	unauthenticated, err := http.Post(server.URL, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	unauthenticated.Body.Close()
	if unauthenticated.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token should be rejected, got %d", unauthenticated.StatusCode)
	}
	wrongKey, err := (&http.Client{Transport: bearerTransport{"wrong-key"}}).Post(server.URL, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	wrongKey.Body.Close()
	if wrongKey.StatusCode != http.StatusUnauthorized {
		t.Fatalf("invalid token should be rejected, got %d", wrongKey.StatusCode)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "integration-test", Version: "1"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: server.URL, HTTPClient: &http.Client{Transport: bearerTransport{"test-agent-key-two"}}, MaxRetries: -1}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 16 {
		t.Fatalf("expected 16 tools: %v", err)
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "system_ping", Arguments: map[string]any{"payload": "mcp-check"}})
	if err != nil || result.IsError {
		t.Fatalf("ping failed: %v, %#v", err, result)
	}
	data, _ := json.Marshal(result.StructuredContent)
	if !strings.Contains(string(data), `"payload":"mcp-check"`) {
		t.Fatalf("ping response missing SDK payload: %s", data)
	}
	result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "reference_data_retrieve", Arguments: map[string]any{
		"typeCode": "Country", "billingPointOfSaleInfo": map[string]any{"originApplication": "EXAMPLE"},
	}})
	if err != nil || result.IsError {
		t.Fatalf("reference data failed: %v, %#v", err, result)
	}
	data, _ = json.Marshal(result.StructuredContent)
	if !strings.Contains(string(data), `"code":"CN"`) {
		t.Fatalf("reference data missing SDK result: %s", data)
	}
	result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "system_ping", Arguments: map[string]any{"unknownField": true}})
	if err != nil || !result.IsError || calls.Load() != 2 {
		t.Fatalf("unknown argument should fail before SOAP, got %v, %v, %d calls", err, result, calls.Load())
	}
}
