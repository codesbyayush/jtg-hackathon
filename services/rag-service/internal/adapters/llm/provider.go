package llm

import pkgllm "ai-sre-platform/pkg/llm"

func NewGeminiProvider(apiKey, model string) *pkgllm.GeminiProvider {
	return pkgllm.NewGeminiProvider(apiKey, model)
}
