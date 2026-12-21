package mcpgateway

import (
	"reflect"
	"strings"
)

// inputSchema derives the MCP tool argument schema from a WSDL-generated
// request struct via reflection. The generated types are only inspected and
// never modified.
//
// Top-level fields — including every field promoted by anonymous embedding,
// mirroring encoding/json promotion rules — are declared with their JSON
// types so MCP clients coerce argument values with the correct JSON shape
// (object/array stay objects instead of arriving as JSON-encoded strings).
// Nested composite values are typed as bare objects/arrays to keep each tool
// schema compact; their field semantics remain documented in the repository
// Skill.
func inputSchema(t reflect.Type) map[string]any {
	schema := map[string]any{"type": "object", "additionalProperties": true}
	if t.Kind() != reflect.Struct {
		return schema
	}
	properties := map[string]any{}
	collectProperties(t, properties, map[reflect.Type]bool{})
	if len(properties) > 0 {
		schema["properties"] = properties
	}
	return schema
}

// collectProperties flattens one struct level into properties. A visiting set
// guards against pathological self-embedding such as `type T struct{ *T }`.
func collectProperties(t reflect.Type, properties map[string]any, visiting map[reflect.Type]bool) {
	if t.Kind() != reflect.Struct || visiting[t] {
		return
	}
	visiting[t] = true
	defer delete(visiting, t)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag, hasTag := field.Tag.Lookup("json")
		name := strings.Split(tag, ",")[0]

		if name == "-" {
			continue
		}
		if field.Anonymous && name == "" {
			// Anonymous structs without a JSON name promote their fields.
			et := field.Type
			if et.Kind() == reflect.Pointer {
				et = et.Elem()
			}
			if et.Kind() == reflect.Struct {
				collectProperties(et, properties, visiting)
				continue
			}
		}

		if !field.IsExported() {
			continue
		}
		if !hasTag || name == "" {
			// Missing tag names (including json:",omitempty") use the Go name.
			name = field.Name
		}
		properties[name] = valueSchema(field.Type)
	}
}

// valueSchema maps a Go kind to the minimal JSON Schema type descriptor.
// Interface kinds stay unconstrained ({}) so clients pass through any JSON.
func valueSchema(t reflect.Type) map[string]any {
	switch t.Kind() {
	case reflect.Pointer:
		return valueSchema(t.Elem())
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.String: // covers WSDL named types and string enumerations
		return map[string]any{"type": "string"}
	case reflect.Slice, reflect.Array:
		if t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8 {
			// []byte round-trips as a base64 string in encoding/json.
			return map[string]any{"type": "string"}
		}
		return map[string]any{"type": "array", "items": valueSchema(t.Elem())}
	case reflect.Struct, reflect.Map:
		return map[string]any{"type": "object"}
	default:
		return map[string]any{}
	}
}
