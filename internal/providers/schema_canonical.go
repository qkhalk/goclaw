package providers

import "sort"

// maxSchemaSortDepth bounds recursion for hostile or self-referential schemas.
const maxSchemaSortDepth = 32

// schemaArrayKeys are the JSON Schema keywords whose array order carries no
// meaning and which toolsets often build from a Go map. Canonicalizing them
// keeps a toolset's serialized bytes identical across process starts, so the
// provider's prefix cache survives a restart and never depends on map order.
//
// Composition keywords (anyOf/oneOf/allOf) are excluded: their order is
// author-defined, so it is recursed into but never rewritten.
var schemaArrayKeys = map[string]bool{
	"required": true,
	"enum":     true,
}

// CanonicalizeSchemaArrays returns a copy of schema with unordered array
// keywords sorted, recursing into nested objects and array items. The input is
// never mutated: tool definitions are shared across providers and requests.
func CanonicalizeSchemaArrays(schema map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	return canonicalizeSchemaNode(schema, 0).(map[string]any)
}

func canonicalizeSchemaNode(node any, depth int) any {
	if depth > maxSchemaSortDepth {
		return node
	}
	switch v := node.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, value := range v {
			if schemaArrayKeys[key] {
				out[key] = sortSchemaArray(value, depth+1)
				continue
			}
			out[key] = canonicalizeSchemaNode(value, depth+1)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = canonicalizeSchemaNode(item, depth+1)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(v))
		for i, item := range v {
			out[i] = canonicalizeSchemaNode(item, depth+1).(map[string]any)
		}
		return out
	default:
		return node
	}
}

// sortSchemaArray sorts one keyword value while keeping the element type it
// arrived with. A non-string array is canonicalized but left in place: order can
// matter for literals (an enum of objects), and sorting those would be arbitrary.
func sortSchemaArray(value any, depth int) any {
	switch arr := value.(type) {
	case []string:
		out := append([]string(nil), arr...)
		sort.Strings(out)
		return out
	case []any:
		out := make([]any, len(arr))
		allStrings := true
		for i, item := range arr {
			out[i] = canonicalizeSchemaNode(item, depth)
			if _, ok := item.(string); !ok {
				allStrings = false
			}
		}
		if allStrings {
			sort.SliceStable(out, func(i, j int) bool {
				return out[i].(string) < out[j].(string)
			})
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(arr))
		for i, item := range arr {
			out[i] = canonicalizeSchemaNode(item, depth).(map[string]any)
		}
		return out
	default:
		return canonicalizeSchemaNode(value, depth)
	}
}
