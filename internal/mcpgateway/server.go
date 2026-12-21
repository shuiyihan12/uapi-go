package mcpgateway

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shuiyihan12/uapi-go/pkg/logging"
	"github.com/shuiyihan12/uapi-go/pkg/usecase"
	"go.uber.org/zap"
)

// Facades are the same business entry points used by the REST daemon.
type Facades struct {
	Hotel     *usecase.HotelFacade
	Universal *usecase.UniversalFacade
	Util      *usecase.UtilFacade
	System    *usecase.SystemFacade
}

type gateway struct {
	config    Config
	logger    logging.Logger
	server    *mcp.Server
	toolCount int
}

// NewHandler registers the supported UAPI operations as stateless
// Streamable HTTP MCP tools. Each tool takes the original UAPI JSON request.
func NewHandler(config Config, version string, logger logging.Logger, facades Facades) http.Handler {
	if logger == nil {
		logger = logging.Noop()
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "travelport-uapi", Version: version}, &mcp.ServerOptions{
		Instructions: "Use the skills/travelport-mcp repository Skill for request JSON, response fields and business workflows. Tool arguments are the existing UAPI JSON request object.",
	})
	g := &gateway{config: config, logger: logger, server: server}

	registerTool(g, "reference_data_retrieve", "Retrieve reference data by type. Skill: references/reference-data/retrieve.md.", true, facades.Util.ReferenceDataRetrieve)
	registerTool(g, "reference_data_search", "Find countries, cities, airports and other reference data by code or name. Skill: references/reference-data/search.md.", true, facades.Util.ReferenceDataSearch)
	registerTool(g, "system_ping", "Check Travelport connectivity and optionally echo a payload. Skill: references/system/ping.md.", true, facades.System.Ping)
	registerTool(g, "system_time", "Get Travelport system time. Skill: references/system/time.md.", true, facades.System.Time)
	registerTool(g, "system_info", "Get Travelport system information. Skill: references/system/info.md.", true, facades.System.Info)
	registerTool(g, "hotel_search", "Search hotel availability. Skill: references/hotel/search.md.", true, facades.Hotel.SearchAvailability)
	registerTool(g, "hotel_details", "Retrieve hotel details and rate plans. Skill: references/hotel/details.md.", true, facades.Hotel.Details)
	registerTool(g, "hotel_rules", "Retrieve hotel rate, guarantee and cancellation rules. Skill: references/hotel/rules.md.", true, facades.Hotel.Rules)
	registerTool(g, "hotel_book", "Create a hotel reservation. Skill: references/hotel/book.md.", false, facades.Universal.HotelCreateReservation)
	registerTool(g, "hotel_retrieve", "Retrieve a hotel reservation by provider locator. Skill: references/hotel/retrieve.md.", true, facades.Hotel.Retrieve)
	registerTool(g, "hotel_modify", "Modify a hotel reservation through Universal Record Modify. Skill: references/hotel/modify.md.", false, facades.Universal.UniversalRecordModify)
	registerTool(g, "hotel_cancel", "Cancel a hotel reservation. Skill: references/hotel/cancel.md.", false, facades.Universal.HotelCancel)
	registerTool(g, "record_search", "Search Universal Records. Skill: references/record/search.md.", true, facades.Universal.UniversalRecordSearch)
	registerTool(g, "record_retrieve", "Retrieve a Universal Record. Skill: references/record/retrieve.md.", true, facades.Universal.UniversalRecordRetrieve)
	registerTool(g, "record_cancel", "Cancel a Universal Record. Skill: references/record/cancel.md.", false, facades.Universal.UniversalRecordCancel)
	registerTool(g, "record_import", "Import a provider record into a Universal Record. Skill: references/record/import.md.", false, facades.Universal.UniversalRecordImport)
	logger.Info("MCP tools registered", zap.Int("tools", g.toolCount))

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{
		// Each call is independent; no client session state is kept by the daemon.
		Stateless:    true,
		JSONResponse: true,
	})
	return auth.RequireBearerToken(keyVerifier(config.APIKeys, logger), &auth.RequireBearerTokenOptions{
		// Static keys are valid until removed from the deployment configuration.
		AllowMissingExpiration: true,
	})(handler)
}

type apiKey struct {
	digest [sha256.Size]byte
	prefix string
}

// keyVerifier uses the SDK's bearer middleware for all MCP HTTP requests.
// The digest identifies the caller independently of potentially shared prefixes.
func keyVerifier(keys []string, logger logging.Logger) auth.TokenVerifier {
	configured := make([]apiKey, 0, len(keys))
	for _, key := range keys {
		configured = append(configured, apiKey{
			digest: sha256.Sum256([]byte(key)),
			prefix: key[:min(6, len(key)/2)] + "***",
		})
	}
	return func(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		digest := sha256.Sum256([]byte(token))
		for _, key := range configured {
			if subtle.ConstantTimeCompare(digest[:], key.digest[:]) == 1 {
				return &auth.TokenInfo{
					UserID: hex.EncodeToString(key.digest[:]),
					Extra:  map[string]any{"key_prefix": key.prefix},
				}, nil
			}
		}
		logger.Warn("MCP API key rejected")
		return nil, auth.ErrInvalidToken
	}
}
