package providers

import (
	"reflect"
	"testing"
)

func TestCanonicalizeSchemaArraysSortsEnumAndRequired(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"action": map[string]any{
				"type": "string",
				"enum": []string{"zeta", "alpha", "mu"},
			},
		},
		"required": []string{"zeta", "alpha"},
	}

	out := CanonicalizeSchemaArrays(schema)

	props := out["properties"].(map[string]any)
	action := props["action"].(map[string]any)
	if got := action["enum"]; !reflect.DeepEqual(got, []string{"alpha", "mu", "zeta"}) {
		t.Fatalf("enum = %v, want sorted", got)
	}
	if got := out["required"]; !reflect.DeepEqual(got, []string{"alpha", "zeta"}) {
		t.Fatalf("required = %v, want sorted", got)
	}
}

func TestCanonicalizeSchemaArraysDoesNotMutateInput(t *testing.T) {
	enum := []string{"zeta", "alpha"}
	schema := map[string]any{"enum": enum}

	_ = CanonicalizeSchemaArrays(schema)

	if !reflect.DeepEqual(enum, []string{"zeta", "alpha"}) {
		t.Fatalf("input slice mutated: %v", enum)
	}
}

func TestCanonicalizeSchemaArraysHandlesAnySlices(t *testing.T) {
	schema := map[string]any{
		"required": []any{"b", "a"},
		"enum":     []any{"y", "x"},
	}

	out := CanonicalizeSchemaArrays(schema)

	if got := out["required"]; !reflect.DeepEqual(got, []any{"a", "b"}) {
		t.Fatalf("required = %v, want sorted", got)
	}
	if got := out["enum"]; !reflect.DeepEqual(got, []any{"x", "y"}) {
		t.Fatalf("enum = %v, want sorted", got)
	}
}

func TestCanonicalizeSchemaArraysKeepsNonStringOrder(t *testing.T) {
	// Literal enums (objects) keep their declared order: sorting them would be
	// arbitrary, and anyOf variants are author-ordered.
	variants := []any{
		map[string]any{"const": "second"},
		map[string]any{"const": "first"},
	}
	schema := map[string]any{"anyOf": variants}

	out := CanonicalizeSchemaArrays(schema)

	got := out["anyOf"]
	if !reflect.DeepEqual(got, variants) {
		t.Fatalf("anyOf = %#v, want original order", got)
	}
}

func TestCanonicalizeSchemaArraysRecursesIntoNestedItems(t *testing.T) {
	schema := map[string]any{
		"type": "array",
		"items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mode": map[string]any{"type": "string", "enum": []string{"two", "one"}},
			},
		},
	}

	out := CanonicalizeSchemaArrays(schema)

	items := out["items"].(map[string]any)
	props := items["properties"].(map[string]any)
	mode := props["mode"].(map[string]any)
	if got := mode["enum"]; !reflect.DeepEqual(got, []string{"one", "two"}) {
		t.Fatalf("nested enum = %v, want sorted", got)
	}
}

func TestCanonicalizeSchemaArraysNil(t *testing.T) {
	if got := CanonicalizeSchemaArrays(nil); got != nil {
		t.Fatalf("nil schema = %#v, want nil", got)
	}
}
