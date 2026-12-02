package handlers

import (
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/auth/copilot"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/thinking"
)

// OpenAIDecisionsEntryProtocol is the entry protocol of POST /v1/decisions.
// It must match helps.OpenAIDecisionsFormat in the executors.
const OpenAIDecisionsEntryProtocol = "openai-decisions"

// routeDecisionsToCopilot preserves account-specific Copilot model resolution,
// including Home dispatch and aliases that are not currently advertised.
func (h *BaseAPIHandler) routeDecisionsToCopilot(modelName string) bool {
	if h.AuthManager != nil && h.AuthManager.HomeEnabled() {
		return true
	}
	baseModel := thinking.ParseSuffix(modelName).ModelName
	if strings.HasPrefix(strings.ToLower(baseModel), copilot.ModelPrefix) {
		return true
	}
	providers := RegisteredModelProviders(modelName, baseModel)
	for _, provider := range providers {
		if strings.EqualFold(provider, copilot.Provider) {
			return true
		}
	}
	return len(providers) == 0
}

// openAIDecisionsExecutionProviders keeps Copilot and providers whose executors
// pass through the Decisions API: codex (API keys) and openai-compatibility.
// Other executors would try to translate the body as a chat request, fail, and
// cool down a model they serve for chat.
func openAIDecisionsExecutionProviders(providers []string) []string {
	out := make([]string, 0, len(providers))
	for _, provider := range providers {
		name := strings.ToLower(strings.TrimSpace(provider))
		if name == copilot.Provider || name == "codex" || name == "openai-compatibility" || strings.HasPrefix(name, "openai-compatible-") {
			out = append(out, provider)
		}
	}
	return out
}
