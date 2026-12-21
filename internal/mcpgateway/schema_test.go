package mcpgateway

import (
	"reflect"
	"testing"

	"github.com/shuiyihan12/uapi-go/pkg/generated/air"
	"github.com/shuiyihan12/uapi-go/pkg/generated/hotel"
	"github.com/shuiyihan12/uapi-go/pkg/generated/system"
	"github.com/shuiyihan12/uapi-go/pkg/generated/util"
)

func properties(t *testing.T, schema map[string]any) map[string]any {
	t.Helper()
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema has no properties object: %#v", schema)
	}
	return props
}

func assertType(t *testing.T, props map[string]any, name, want string) {
	t.Helper()
	prop, ok := props[name].(map[string]any)
	if !ok {
		t.Fatalf("missing property %q in %#v", name, props)
	}
	got, _ := prop["type"].(string)
	if got != want {
		t.Errorf("property %q type = %q, want %q", name, got, want)
	}
}

func TestInputSchemaHotelDetails(t *testing.T) {
	schema := inputSchema(reflect.TypeOf(hotel.HotelDetailsReq{}))
	if schema["type"] != "object" || schema["additionalProperties"] != true {
		t.Fatalf("root schema must stay an open object: %#v", schema)
	}
	props := properties(t, schema)
	if _, exists := props["XMLName"]; exists {
		t.Error(`XMLName with json:"-" must be skipped`)
	}
	// Direct struct fields.
	assertType(t, props, "hotelProperty", "object")
	assertType(t, props, "hotelDetailsModifiers", "object")
	assertType(t, props, "returnMediaLinks", "boolean")
	// common55.TypePolicyReference is a named string (XSD attribute).
	assertType(t, props, "policyReference", "string")
	assertType(t, props, "nextResultReference", "object")
	// Fields promoted through two levels of embedding: HotelDetailsReq ->
	// BaseHotelDetailsReq -> common55.BaseReq -> common55.BaseCoreReq.
	assertType(t, props, "targetBranch", "string")
	assertType(t, props, "billingPointOfSaleInfo", "object")
	override, ok := props["agentIDOverride"].(map[string]any)
	if !ok || override["type"] != "array" {
		t.Fatalf("agentIDOverride should be an array: %#v", props["agentIDOverride"])
	}
	if items, _ := override["items"].(map[string]any); items["type"] != "object" {
		t.Errorf("agentIDOverride items should be objects: %#v", override["items"])
	}
}

func TestInputSchemaHotelSearchAndDetailsStayOpen(t *testing.T) {
	schema := inputSchema(reflect.TypeOf(hotel.HotelSearchAvailabilityReq{}))
	props := properties(t, schema)
	assertType(t, props, "hotelSearchLocation", "object")
	assertType(t, props, "hotelStay", "object")
	assertType(t, props, "hotelSearchModifiers", "object")
	// BaseSearchReq promotes the paginating reference as an array.
	nextRef, ok := properties(t, schema)["nextResultReference"].(map[string]any)
	if !ok || nextRef["type"] != "array" {
		t.Errorf("search nextResultReference should be an array: %#v", nextRef)
	}
}

func TestInputSchemaSystemPing(t *testing.T) {
	schema := inputSchema(reflect.TypeOf(system.PingReq{}))
	assertType(t, properties(t, schema), "payload", "string")
}

func TestInputSchemaReferenceDataRetrieve(t *testing.T) {
	schema := inputSchema(reflect.TypeOf(util.ReferenceDataRetrieveReq{}))
	props := properties(t, schema)
	assertType(t, props, "typeCode", "string")
	if _, exists := props["XMLName"]; exists {
		t.Error(`XMLName with json:"-" must be skipped`)
	}
}

// Every generated request used by NewHandler must yield a typed property set.
func TestInputSchemaAllFacadesNonEmpty(t *testing.T) {
	types := []any{
		util.ReferenceDataRetrieveReq{},
		util.ReferenceDataSearchReq{},
		system.PingReq{},
		system.TimeReq{},
		system.SystemInfoReq{},
		hotel.HotelSearchAvailabilityReq{},
		hotel.HotelDetailsReq{},
		hotel.HotelRulesReq{},
		air.HotelCreateReservationReq{},
		hotel.HotelRetrieveReq{},
		air.UniversalRecordModifyReq{},
		air.HotelCancelReq{},
		air.UniversalRecordSearchReq{},
		air.UniversalRecordRetrieveReq{},
		air.UniversalRecordCancelReq{},
		air.UniversalRecordImportReq{},
	}
	for _, v := range types {
		schema := inputSchema(reflect.TypeOf(v))
		if len(properties(t, schema)) == 0 {
			t.Errorf("empty properties for %T", v)
		}
	}
}

type schemaInner struct {
	Name string `json:"name"`
	deep int
}

type schemaSelfEmbed struct{ *schemaSelfEmbed }

func TestInputSchemaStructRules(t *testing.T) {
	type sample struct {
		XMLName     struct{} `json:"-"`
		schemaInner          // promoted: name string
		Tagged      string   `json:"tagged,omitempty"`
		DefaultName string   `json:",omitempty"`
		Skipped     string   `json:"-"`
		unexported  string
		Blob        []byte            `json:"blob"`
		List        []int             `json:"list"`
		Table       map[string]string `json:"table"`
		Any         any               `json:"any"`
	}
	props := properties(t, inputSchema(reflect.TypeOf(sample{})))
	assertType(t, props, "name", "string") // promoted from the embedded struct
	assertType(t, props, "tagged", "string")
	assertType(t, props, "DefaultName", "string")
	assertType(t, props, "blob", "string") // []byte is a base64 JSON string
	assertType(t, props, "table", "object")
	list, ok := props["list"].(map[string]any)
	if !ok || list["type"] != "array" {
		t.Errorf("list should be an array: %#v", props["list"])
	} else if items, _ := list["items"].(map[string]any); items["type"] != "integer" {
		t.Errorf("list items should be integers: %#v", list["items"])
	}
	if anyProp, ok := props["any"].(map[string]any); !ok || anyProp["type"] != nil {
		t.Errorf("interface field must stay unconstrained: %#v", props["any"])
	}
	for _, missing := range []string{"XMLName", "Skipped", "unexported", "deep"} {
		if _, exists := props[missing]; exists {
			t.Errorf("%s must not be published", missing)
		}
	}
}

// Self-embedding via pointer must terminate instead of overflowing the stack.
func TestInputSchemaEmbeddingCycleGuard(t *testing.T) {
	schema := inputSchema(reflect.TypeOf(schemaSelfEmbed{}))
	if schema["properties"] != nil {
		t.Errorf("cycle-guarded schema should expose no properties: %#v", schema["properties"])
	}
}
