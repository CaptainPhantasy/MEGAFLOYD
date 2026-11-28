package config

import (
	"slices"

	"charm.land/catwalk/pkg/catwalk"
)

// curatedModel is a model this release knows about even when the upstream
// catalog has not published it yet.
type curatedModel struct {
	provider catwalk.InferenceProvider
	model    catwalk.Model
	// role makes the model the provider's default for that selection.
	// Empty leaves the catalog's default alone.
	role SelectedModelType
}

// curatedModels lists models that ship with this release ahead of the catalog,
// and the ones this release selects by default.
//
// Z.AI gives GLM Coding Plan subscribers access to GLM-5.4 before the Model API
// is released, so the shared catalog lags behind what the coding endpoint
// already serves. Keeping the entry here means the model stays selectable after
// a provider refresh replaces the cached catalog.
//
// Reasoning levels and default effort mirror the catalog's GLM-5.3 entry on
// each host; neither host validates the field.
//
// Sources: https://docs.z.ai/guides/llm/glm-5.4 (1M context, 128K output,
// video/image/text/file input, thinking mode, function calling) and
// https://api-docs.deepseek.com/quick_start/pricing (the deepseek-flash name is
// served by DeepSeek-V4.1-Flash-1017: 1M context, 384K output, vision).
var curatedModels = []curatedModel{
	{
		provider: catwalk.InferenceProviderZhipuCoding,
		role:     SelectedModelTypeLarge,
		model: catwalk.Model{
			ID:                     "glm-5.4",
			Name:                   "GLM-5.4",
			ContextWindow:          1_000_000,
			DefaultMaxTokens:       131_072,
			CanReason:              true,
			ReasoningLevels:        []string{"low", "high", "xhigh"},
			DefaultReasoningEffort: "xhigh",
			SupportsImages:         true,
			// Z.AI has not published GLM-5.4 pricing yet. Leave the costs at
			// zero rather than inventing a number.
		},
	},
	{
		provider: catwalk.InferenceProviderZAI,
		role:     SelectedModelTypeLarge,
		model: catwalk.Model{
			ID:                     "glm-5.4",
			Name:                   "GLM-5.4",
			ContextWindow:          1_000_000,
			DefaultMaxTokens:       131_072,
			CanReason:              true,
			ReasoningLevels:        []string{"low", "high", "max"},
			DefaultReasoningEffort: "max",
			SupportsImages:         true,
		},
	},
	{
		provider: catwalk.InferenceProviderDeepSeek,
		role:     SelectedModelTypeSmall,
		model: catwalk.Model{
			ID:   "deepseek-flash",
			Name: "DeepSeek-V4.1-Flash-1017",
			// Off-peak rates; DeepSeek bills its peak hours at double.
			CostPer1MIn:            0.15,
			CostPer1MOut:           0.6,
			CostPer1MInCached:      0.003,
			ContextWindow:          1_000_000,
			DefaultMaxTokens:       384_000,
			CanReason:              true,
			ReasoningLevels:        []string{"low", "high", "max"},
			DefaultReasoningEffort: "high",
			SupportsImages:         true,
		},
	},
}

// retiredModels lists catalog names the vendor no longer serves under that ID.
// Each has a curated replacement on the same provider.
var retiredModels = map[catwalk.InferenceProvider][]string{
	catwalk.InferenceProviderDeepSeek: {"deepseek-v4-flash"},
}

// providerKeyOverrides separates providers the catalog wires to one key
// variable, so a key for one service cannot switch on the other. MiniMax's
// international and China platforms are separate subscriptions.
var providerKeyOverrides = map[catwalk.InferenceProvider]struct{ shared, own string }{
	catwalk.InferenceProviderMiniMaxChina: {shared: "$MINIMAX_API_KEY", own: "$MINIMAX_CHINA_API_KEY"},
}

// withCuratedModels returns providers with this release's curated models added
// at the front of their model list, which keeps the catalog's newest-first
// order, and retired names removed. A catalog entry always wins: a model is
// added only when the provider has no model with the same ID. A curated default
// applies either way. The input slices are never modified.
func withCuratedModels(providers []catwalk.Provider) []catwalk.Provider {
	if len(providers) == 0 || len(curatedModels) == 0 {
		return providers
	}
	out := slices.Clone(providers)
	for i := range out {
		if override, ok := providerKeyOverrides[out[i].ID]; ok && out[i].APIKey == override.shared {
			out[i].APIKey = override.own
		}
		if retired := retiredModels[out[i].ID]; len(retired) > 0 {
			models := make([]catwalk.Model, 0, len(out[i].Models))
			for _, model := range out[i].Models {
				if !slices.Contains(retired, model.ID) {
					models = append(models, model)
				}
			}
			out[i].Models = models
		}
		for _, curated := range curatedModels {
			if curated.provider != out[i].ID {
				continue
			}
			known := slices.ContainsFunc(out[i].Models, func(model catwalk.Model) bool {
				return model.ID == curated.model.ID
			})
			if !known {
				out[i].Models = append([]catwalk.Model{curated.model}, out[i].Models...)
			}
			switch curated.role {
			case SelectedModelTypeLarge:
				out[i].DefaultLargeModelID = curated.model.ID
			case SelectedModelTypeSmall:
				out[i].DefaultSmallModelID = curated.model.ID
			}
		}
	}
	return out
}
