package providers

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAIMLAPIProviderPromptCacheFollowsBase(t *testing.T) {
	custom := NewAIMLAPIProvider("9r", "key", "http://127.0.0.1:20128/v1")
	if !custom.PromptCache() {
		t.Fatal("custom base (gateway) should enable prompt cache")
	}
	if !custom.Capabilities().PromptCache {
		t.Fatal("Capabilities().PromptCache should mirror the provider flag")
	}

	branded := NewAIMLAPIProvider("aimlapi", "key", "")
	if branded.PromptCache() {
		t.Fatal("branded AIML API endpoint should keep prompt cache opt-in")
	}
	if branded.Capabilities().PromptCache {
		t.Fatal("Capabilities().PromptCache should be false for the branded endpoint")
	}
}

func TestWithPromptCacheOverridesDefault(t *testing.T) {
	p := NewAIMLAPIProvider("9r", "key", "http://127.0.0.1:20128/v1").WithPromptCache(false)
	if p.Capabilities().PromptCache {
		t.Fatal("explicit false should win over the gateway default")
	}
}

func TestSplitSystemPrefixAtCacheBoundary(t *testing.T) {
	t.Run("splits stable and dynamic halves", func(t *testing.T) {
		msgs := []map[string]any{
			{"role": "system", "content": "stable config\n" + CacheBoundaryMarker + "\ndynamic turn"},
			{"role": "user", "content": "hello"},
		}

		out := splitSystemPrefixAtCacheBoundary(msgs)

		if len(out) != 3 {
			t.Fatalf("len(messages) = %d, want 3", len(out))
		}
		if out[0]["role"] != "system" || out[0]["content"] != "stable config" {
			t.Fatalf("stable message = %#v", out[0])
		}
		if out[1]["role"] != "system" || out[1]["content"] != "dynamic turn" {
			t.Fatalf("dynamic message = %#v", out[1])
		}
		if out[2]["role"] != "user" {
			t.Fatalf("trailing message moved: %#v", out[2])
		}
		for _, m := range out {
			if content, _ := m["content"].(string); strings.Contains(content, CacheBoundaryMarker) {
				t.Fatalf("marker leaked into the wire body: %q", content)
			}
		}
	})

	t.Run("keeps a single message when only the stable half exists", func(t *testing.T) {
		msgs := []map[string]any{
			{"role": "system", "content": "stable only\n" + CacheBoundaryMarker + "\n"},
		}

		out := splitSystemPrefixAtCacheBoundary(msgs)

		if len(out) != 1 {
			t.Fatalf("len(messages) = %d, want 1", len(out))
		}
		if got := out[0]["content"]; got != "stable only" {
			t.Fatalf("content = %q, want %q", got, "stable only")
		}
	})

	t.Run("leaves prompts without a marker untouched", func(t *testing.T) {
		msgs := []map[string]any{
			{"role": "system", "content": "plain system"},
			{"role": "user", "content": "hi"},
		}

		out := splitSystemPrefixAtCacheBoundary(msgs)

		if len(out) != 2 || out[0]["content"] != "plain system" {
			t.Fatalf("unexpected rewrite: %#v", out)
		}
	})
}

func TestBuildRequestBodySplitsSystemForPromptCacheProxy(t *testing.T) {
	system := "stable config\n" + CacheBoundaryMarker + "\ndynamic turn"
	req := ChatRequest{Messages: []Message{
		{Role: "system", Content: system},
		{Role: "user", Content: "hello"},
	}}

	proxy := NewOpenAIProvider("9r", "key", "http://127.0.0.1:20128/v1", "").WithPromptCache(true)
	body := proxy.buildRequestBody("cx/gpt-6-luna", req, true)
	msgs, _ := body["messages"].([]map[string]any)
	if len(msgs) != 3 {
		t.Fatalf("proxy messages = %d, want 3 (stable + dynamic + user): %#v", len(msgs), msgs)
	}

	plain := NewOpenAIProvider("9r", "key", "http://127.0.0.1:20128/v1", "")
	body = plain.buildRequestBody("cx/gpt-6-luna", req, true)
	msgs, _ = body["messages"].([]map[string]any)
	if len(msgs) != 2 {
		t.Fatalf("non-cache provider messages = %d, want 2 (unchanged)", len(msgs))
	}
	if content, _ := msgs[0]["content"].(string); !strings.Contains(content, CacheBoundaryMarker) {
		t.Fatal("marker should stay untouched when prompt cache is off")
	}
}

func TestBuildToolsPayloadIsByteStable(t *testing.T) {
	build := func(enum []string) string {
		tools := []ToolDefinition{{
			Type: "function",
			Function: &ToolFunctionSchema{
				Name: "demo",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"action": map[string]any{"type": "string", "enum": enum},
					},
					"required": []string{"action"},
				},
			},
		}}
		payload, err := json.Marshal(buildToolsPayload("openai", tools))
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return string(payload)
	}

	first := build([]string{"zeta", "alpha", "mu"})
	second := build([]string{"mu", "zeta", "alpha"})

	if first != second {
		t.Fatalf("tool payload depends on array order:\n%s\n%s", first, second)
	}
}
