package providers

import "strings"

const (
	AIMLAPIDefaultAPIBase = "https://api.aimlapi.com/v1"
	AIMLAPIDefaultModel   = "openai/gpt-5-chat"
)

var aimlapiChatModels = []string{
	AIMLAPIDefaultModel,
	"openai/gpt-4o-mini",
	"anthropic/claude-sonnet-4.5",
	"google/gemini-2.5-flash",
}

// AIMLAPIChatModels returns the curated text model catalog shown in provider setup.
func AIMLAPIChatModels() []string {
	return append([]string(nil), aimlapiChatModels...)
}

// NewAIMLAPIProvider creates the branded OpenAI-compatible provider and applies
// the attribution headers required on every inference request.
//
// A custom api_base means the provider actually talks to a gateway (9router,
// LiteLLM, ...) rather than AIML API itself. Such gateways keep the upstream KV
// prefix cache and forward prompt_cache_key, so prompt caching is enabled there
// by default; the branded endpoint stays opt-in through provider settings.
func NewAIMLAPIProvider(name, apiKey, apiBase string) *OpenAIProvider {
	customBase := apiBase != "" && !strings.HasPrefix(strings.TrimRight(apiBase, "/"), strings.TrimRight(AIMLAPIDefaultAPIBase, "/"))
	if apiBase == "" {
		apiBase = AIMLAPIDefaultAPIBase
	}
	return NewOpenAIProvider(name, apiKey, apiBase, AIMLAPIDefaultModel).
		WithPromptCache(customBase).
		WithExtraHeaders(map[string]string{
			"X-AIMLAPI-Partner-ID":          "nextlevelbuilder",
			"X-AIMLAPI-Integration-Repo":    "nextlevelbuilder/goclaw",
			"X-AIMLAPI-Integration-Version": "1.0.0",
		})
}
