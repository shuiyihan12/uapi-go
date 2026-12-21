package mcpgateway

import (
	"strings"
	"testing"
)

func TestFromEnvironment(t *testing.T) {
	t.Setenv("UAPI_MCP_API_KEYS", "")
	t.Setenv("TRAVELPORT_AUTHORIZATION", "")
	t.Setenv("TRAVELPORT_REGION", "")
	t.Setenv("UAPI_ORIGIN_APPLICATION", "")
	config, err := FromEnvironment()
	if err != nil || config.Enabled() {
		t.Fatalf("unset keys must leave MCP disabled: %v", err)
	}
	t.Setenv("UAPI_MCP_API_KEYS", ` ["agent-key-one", "agent-key-two"] `)
	if _, err := FromEnvironment(); err == nil {
		t.Fatal("MCP cannot start without upstream credentials")
	}
	t.Setenv("TRAVELPORT_AUTHORIZATION", "Basic synthetic-credential")
	t.Setenv("TRAVELPORT_REGION", " EMEA ")
	config, err = FromEnvironment()
	if err != nil || !config.Enabled() || len(config.APIKeys) != 2 || config.Region != "emea" || config.OriginApplication != "UAPI" {
		t.Fatalf("unexpected MCP configuration: %v", err)
	}
	t.Setenv("TRAVELPORT_REGION", "typo")
	if _, err := FromEnvironment(); err == nil {
		t.Fatal("invalid region accepted")
	}
	for _, keys := range []string{`[" "]`, `["abc\u0000def"]`, `["same","same"]`, `null`, `not-json`} {
		t.Setenv("UAPI_MCP_API_KEYS", keys)
		if _, err := FromEnvironment(); err == nil {
			t.Fatalf("invalid key configuration accepted: %s", keys)
		}
	}
}

func TestRedactedJSON(t *testing.T) {
	input := []byte(`{"targetBranch":"P123456","creditCard":{"number":"synthetic-card","cVV":"synthetic-cvv"},"creditCardNumber":"synthetic-pan","debitCard":{"number":"synthetic-debit"},"X-UAPI-Authorization":"synthetic-secret","providerCode":"1G"}`)
	logged := redactedJSON(input)
	for _, secret := range []string{"synthetic-card", "synthetic-cvv", "synthetic-pan", "synthetic-debit", "synthetic-secret"} {
		if strings.Contains(logged, secret) {
			t.Fatal("sensitive value in MCP log")
		}
	}
	if !strings.Contains(logged, `"targetBranch":"P123456"`) || !strings.Contains(logged, `"providerCode":"1G"`) {
		t.Fatalf("business fields lost: %s", logged)
	}
}
