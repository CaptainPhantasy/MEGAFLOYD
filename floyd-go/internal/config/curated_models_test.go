package config

import (
	"context"
	"testing"

	"charm.land/catwalk/pkg/catwalk"
	"github.com/legacy-ai/floyd/internal/env"
	"github.com/stretchr/testify/require"
)

func TestWithCuratedModelsAddsGLM54AheadOfCatalog(t *testing.T) {
	for _, tc := range []struct {
		provider catwalk.InferenceProvider
		effort   string
		levels   []string
	}{
		{catwalk.InferenceProviderZAI, "max", []string{"low", "high", "max"}},
		{catwalk.InferenceProviderZhipuCoding, "xhigh", []string{"low", "high", "xhigh"}},
	} {
		providers := []catwalk.Provider{{
			ID:                  tc.provider,
			DefaultLargeModelID: "glm-5.2",
			Models:              []catwalk.Model{{ID: "glm-5.3"}, {ID: "glm-5.2"}},
		}}

		out := withCuratedModels(providers)

		require.Len(t, out[0].Models, 3, "the curated model is added once")
		require.Equal(t, "glm-5.4", out[0].Models[0].ID, "newest model is listed first")
		model := out[0].Models[0]
		require.Equal(t, int64(1_000_000), model.ContextWindow)
		require.Equal(t, int64(131_072), model.DefaultMaxTokens)
		require.True(t, model.CanReason)
		require.True(t, model.SupportsImages, "GLM-5.4 accepts image and video input")
		require.Equal(t, tc.levels, model.ReasoningLevels)
		require.Equal(t, tc.effort, model.DefaultReasoningEffort)
		require.Equal(t, "glm-5.4", out[0].DefaultLargeModelID, "GLM-5.4 is the default large model")
		require.Empty(t, out[0].DefaultSmallModelID, "the small default is left alone")
		require.Len(t, providers[0].Models, 2, "the caller's slice is not modified")
		require.Equal(t, "glm-5.2", providers[0].DefaultLargeModelID, "the caller's default is not modified")
	}
}

func TestWithCuratedModelsKeepsCatalogEntry(t *testing.T) {
	catalog := catwalk.Model{ID: "glm-5.4", Name: "GLM-5.4", ContextWindow: 2_000_000}
	providers := []catwalk.Provider{{
		ID:     catwalk.InferenceProviderZAI,
		Models: []catwalk.Model{catalog},
	}}

	out := withCuratedModels(providers)

	require.Len(t, out[0].Models, 1, "a published catalog entry wins over the curated one")
	require.Equal(t, int64(2_000_000), out[0].Models[0].ContextWindow)
	require.Equal(t, "glm-5.4", out[0].DefaultLargeModelID, "the default follows the curated choice")
}

func TestWithCuratedModelsDefinesDeepSeekFlash1017AsDefaultSmall(t *testing.T) {
	providers := []catwalk.Provider{{
		ID:                  catwalk.InferenceProviderDeepSeek,
		DefaultLargeModelID: "deepseek-v4-pro",
		DefaultSmallModelID: "deepseek-v4-flash",
		Models:              []catwalk.Model{{ID: "deepseek-v4-pro"}, {ID: "deepseek-v4-flash"}},
	}}

	out := withCuratedModels(providers)

	require.Equal(t, []string{"deepseek-flash", "deepseek-v4-pro"}, modelIDs(out[0].Models), "the retired name is gone")
	model := out[0].Models[0]
	require.Equal(t, "DeepSeek-V4.1-Flash-1017", model.Name)
	require.Equal(t, int64(1_000_000), model.ContextWindow)
	require.Equal(t, int64(384_000), model.DefaultMaxTokens)
	require.True(t, model.CanReason)
	require.Equal(t, []string{"low", "high", "max"}, model.ReasoningLevels)
	require.True(t, model.SupportsImages, "deepseek-flash accepts images")
	require.Equal(t, "deepseek-flash", out[0].DefaultSmallModelID, "the 1017 build is the default small model")
	require.Equal(t, "deepseek-v4-pro", out[0].DefaultLargeModelID, "the large default is left alone")
}

func TestWithCuratedModelsKeepsMiniMaxChinaOffTheInternationalKey(t *testing.T) {
	shared := []catwalk.Provider{
		{ID: catwalk.InferenceProviderMiniMax, APIKey: "$MINIMAX_API_KEY"},
		{ID: catwalk.InferenceProviderMiniMaxChina, APIKey: "$MINIMAX_API_KEY"},
	}

	out := withCuratedModels(shared)

	require.Equal(t, "$MINIMAX_API_KEY", out[0].APIKey, "the international provider keeps its key")
	require.Equal(t, "$MINIMAX_CHINA_API_KEY", out[1].APIKey, "an international key must not switch on the China provider")
	require.Equal(t, "$MINIMAX_API_KEY", shared[1].APIKey, "the caller's provider is not modified")

	separated := []catwalk.Provider{{ID: catwalk.InferenceProviderMiniMaxChina, APIKey: "$MINIMAX_CHINA_API_KEY"}}
	require.Equal(t, separated, withCuratedModels(separated), "a catalog that already separates the keys is left alone")
}

func TestWithCuratedModelsLeavesOtherProvidersAlone(t *testing.T) {
	providers := []catwalk.Provider{{
		ID:     catwalk.InferenceProviderOpenAI,
		Models: []catwalk.Model{{ID: "gpt-x"}},
	}}

	out := withCuratedModels(providers)

	require.Equal(t, providers, out)
}

func TestWithCuratedModelsRetiresRenamedModelsWithoutTouchingTheCaller(t *testing.T) {
	catalog := []catwalk.Provider{{
		ID:     catwalk.InferenceProviderDeepSeek,
		Models: []catwalk.Model{{ID: "deepseek-v4-flash"}, {ID: "deepseek-v4-pro"}},
	}}

	out := withCuratedModels(catalog)

	require.Equal(t, []string{"deepseek-flash", "deepseek-v4-pro"}, modelIDs(out[0].Models))
	require.Equal(t, []string{"deepseek-v4-flash", "deepseek-v4-pro"}, modelIDs(catalog[0].Models), "the caller's list is not modified")
}

func TestCuratedModelsResolveWithoutFallback(t *testing.T) {
	shipped := []catwalk.Provider{
		{
			ID:                  catwalk.InferenceProviderZhipuCoding,
			APIKey:              "abc",
			DefaultLargeModelID: "glm-5.3",
			DefaultSmallModelID: "glm-5-turbo",
			Models:              []catwalk.Model{{ID: "glm-5.3"}, {ID: "glm-5-turbo"}},
		},
		{
			ID:                  catwalk.InferenceProviderDeepSeek,
			APIKey:              "abc",
			DefaultLargeModelID: "deepseek-v4-pro",
			DefaultSmallModelID: "deepseek-v4-flash",
			Models:              []catwalk.Model{{ID: "deepseek-v4-pro"}, {ID: "deepseek-v4-flash"}},
		},
	}
	e := env.NewFromMap(map[string]string{})
	resolver := NewShellVariableResolver(e)
	resolve := func(t *testing.T, known []catwalk.Provider, saved map[SelectedModelType]SelectedModel) resolvedModels {
		t.Helper()
		cfg := &Config{Models: saved}
		cfg.setDefaults(t.TempDir(), "")
		require.NoError(t, cfg.configureProviders(context.Background(), testStore(cfg), e, resolver, known))
		resolved, err := resolveSelectedModels(cfg, known)
		require.NoError(t, err)
		return resolved
	}

	t.Run("no saved choice behind a GLM coding entry", func(t *testing.T) {
		resolved := resolve(t, withCuratedModels(shipped), nil)

		require.False(t, resolved.LargeFallback)
		require.Equal(t, SelectedModel{Provider: "zhipu-coding", Model: "glm-5.4", MaxTokens: 131_072, ReasoningEffort: "high"}, resolved.Large)
	})
	t.Run("no saved choice behind DeepSeek", func(t *testing.T) {
		resolved := resolve(t, withCuratedModels(shipped[1:]), nil)

		require.False(t, resolved.SmallFallback)
		require.Equal(t, SelectedModel{Provider: "deepseek", Model: "deepseek-flash", MaxTokens: 384_000, ReasoningEffort: "high"}, resolved.Small)
	})
	t.Run("saved choice names the curated models", func(t *testing.T) {
		resolved := resolve(t, withCuratedModels(shipped), map[SelectedModelType]SelectedModel{
			SelectedModelTypeLarge: {Provider: "zhipu-coding", Model: "glm-5.4", MaxTokens: 131_072, ReasoningEffort: "high"},
			SelectedModelTypeSmall: {Provider: "deepseek", Model: "deepseek-flash"},
		})

		require.False(t, resolved.LargeFallback, "the app must not rewrite the large choice back")
		require.False(t, resolved.SmallFallback, "the app must not rewrite the small choice back")
		require.Equal(t, SelectedModel{Provider: "zhipu-coding", Model: "glm-5.4", MaxTokens: 131_072, ReasoningEffort: "high"}, resolved.Large)
		require.Equal(t, SelectedModel{Provider: "deepseek", Model: "deepseek-flash", MaxTokens: 384_000, ReasoningEffort: "high"}, resolved.Small)
	})
}

func modelIDs(models []catwalk.Model) []string {
	ids := make([]string, len(models))
	for i, model := range models {
		ids[i] = model.ID
	}
	return ids
}
