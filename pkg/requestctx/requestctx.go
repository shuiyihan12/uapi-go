// Package requestctx carries the Travelport Authorization and Region for one
// SOAP call chain. REST supplies them from request headers, SDK callers set
// them directly, and MCP supplies its deployment-level configuration. The
// values flow through context to pkg/client, allowing the same SOAP services
// to handle requests with different upstream accounts and endpoints.
package requestctx

import (
	"context"
	"strings"
)

type ctxKey string

const (
	authKey   ctxKey = "uapi_authorization"
	regionKey ctxKey = "uapi_region"
)

// HeaderAuthorization is the HTTP header carrying the caller's Travelport
// auth header.
const HeaderAuthorization = "Authorization"

// HeaderRegion is the HTTP header in which the caller selects the region.
const HeaderRegion = "X-UAPI-Region"

// validProductionRegions lists the region subdomains available in the
// Production environment (case-insensitive). Source: Travelport UAPI
// endpoint documentation (Production only; the sharedUprofile special path
// is ignored).
var validProductionRegions = map[string]string{
	"americas": "americas",
	"apac":     "apac",
	"emea":     "emea",
}

// WithAuthorization stores the outbound Travelport Authorization value in the
// context.
func WithAuthorization(ctx context.Context, auth string) context.Context {
	return context.WithValue(ctx, authKey, auth)
}

// Authorization returns the Authorization value from the context, or an
// empty string if absent.
func Authorization(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(authKey).(string); ok {
		return v
	}
	return ""
}

// WithRegion stores the upstream region in the context.
func WithRegion(ctx context.Context, region string) context.Context {
	return context.WithValue(ctx, regionKey, region)
}

// Region returns the raw (un-normalized) region from the context, or an
// empty string if absent.
func Region(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(regionKey).(string); ok {
		return v
	}
	return ""
}

// NormalizeRegion validates and normalizes a region name, accepting only the
// Production regions americas / apac / emea (case-insensitive,
// whitespace-trimmed). An empty return value means "no region specified; use
// the default endpoint (UAPI_ENDPOINT or the apac production environment)".
func NormalizeRegion(region string) string {
	region = strings.TrimSpace(strings.ToLower(region))
	if region == "" {
		return ""
	}
	if v, ok := validProductionRegions[region]; ok {
		return v
	}
	return ""
}
