// Package mcpgateway exposes existing UAPI operations as remote MCP tools.
package mcpgateway

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/shuiyihan12/uapi-go/pkg/requestctx"
)

// Config contains static MCP caller keys and the Travelport account used by
// every authenticated MCP call. It is loaded once at daemon startup.
type Config struct {
	APIKeys           []string // Inbound MCP bearer keys.
	Authorization     string   // Complete outbound Travelport Authorization value.
	Region            string   // Empty uses the service manager's default endpoint.
	OriginApplication string   // Fallback for an omitted billing application.
}

// FromEnvironment enables MCP when UAPI_MCP_API_KEYS contains at least one key.
func FromEnvironment() (Config, error) {
	var config Config
	if keys := strings.TrimSpace(os.Getenv("UAPI_MCP_API_KEYS")); keys != "" {
		if err := json.Unmarshal([]byte(keys), &config.APIKeys); err != nil || config.APIKeys == nil {
			return Config{}, fmt.Errorf("UAPI_MCP_API_KEYS must be a JSON array of strings")
		}
	}
	if !config.Enabled() {
		return config, nil
	}
	seen := make(map[string]bool, len(config.APIKeys))
	for _, key := range config.APIKeys {
		if len(strings.Fields(key)) != 1 || key != strings.TrimSpace(key) || strings.IndexFunc(key, unicode.IsControl) >= 0 {
			return Config{}, fmt.Errorf("UAPI_MCP_API_KEYS contains an empty key, whitespace, or control character")
		}
		if seen[key] {
			return Config{}, fmt.Errorf("UAPI_MCP_API_KEYS contains a duplicate key")
		}
		seen[key] = true
	}
	config.Authorization = strings.TrimSpace(os.Getenv("TRAVELPORT_AUTHORIZATION"))
	if config.Authorization == "" {
		return Config{}, fmt.Errorf("TRAVELPORT_AUTHORIZATION is required when MCP is enabled")
	}
	region := strings.TrimSpace(os.Getenv("TRAVELPORT_REGION"))
	config.Region = requestctx.NormalizeRegion(region)
	if region != "" && config.Region == "" {
		return Config{}, fmt.Errorf("TRAVELPORT_REGION must be apac, emea, or americas")
	}
	config.OriginApplication = strings.TrimSpace(os.Getenv("UAPI_ORIGIN_APPLICATION"))
	if config.OriginApplication == "" {
		config.OriginApplication = "UAPI"
	}
	return config, nil
}

// Enabled reports whether the daemon should register the MCP endpoint.
func (c Config) Enabled() bool { return len(c.APIKeys) > 0 }
