package providers

// CacheMiddleware injects OpenAI prompt caching params for endpoints that keep
// an automatic prefix cache: native OpenAI, plus any proxy/gateway that declares
// PromptCache (9router, LiteLLM, ...). prompt_cache_key is safe on those because
// they either forward it upstream or ignore it.
//
// prompt_cache_retention stays native-only: it selects an OpenAI-specific
// retention tier and proxies reject or misinterpret it.
func CacheMiddleware(body map[string]any, cfg MiddlewareConfig) map[string]any {
	cacheKey, hasKey := cfg.Options[OptPromptCacheKey]
	retention, hasRetention := cfg.Options[OptPromptCacheRetention]

	if !hasKey && !hasRetention {
		return body // no cache options requested
	}

	native := isOpenAINativeEndpoint(cfg.APIBase)
	if !native && !cfg.Caps.PromptCache {
		return body
	}

	if hasKey {
		body["prompt_cache_key"] = cacheKey
	}
	// Retention tiers are an OpenAI server feature; a proxy would only pass an
	// unknown field upstream.
	if hasRetention && native {
		body["prompt_cache_retention"] = retention
	}

	return body
}
