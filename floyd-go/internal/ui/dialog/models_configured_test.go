package dialog

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/catwalk/pkg/catwalk"
	"github.com/legacy-ai/floyd/internal/config"
	"github.com/legacy-ai/floyd/internal/csync"
	"github.com/legacy-ai/floyd/internal/ui/common"
	"github.com/legacy-ai/floyd/internal/ui/styles"
	"github.com/legacy-ai/floyd/internal/workspace"
	"github.com/stretchr/testify/require"
)

func listedProviderIDs(m *Models) []string {
	var ids []string
	for _, group := range m.list.groups {
		if group.Title == "Recently used" {
			continue
		}
		for _, item := range group.Items {
			if !slices.Contains(ids, string(item.prov.ID)) {
				ids = append(ids, string(item.prov.ID))
			}
		}
	}
	return ids
}

func offlineConfig() *config.Config {
	cfg := &config.Config{Options: &config.Options{DisableProviderAutoUpdate: true}}
	cfg.Providers = csync.NewMap[string, config.ProviderConfig]()
	return cfg
}

// modelsTestWorkspace records config writes, so a test can tell whether the
// picker changed the saved history.
type modelsTestWorkspace struct {
	workspace.Workspace
	cfg    *config.Config
	writes []string
}

func (w *modelsTestWorkspace) Config() *config.Config { return w.cfg }

func (w *modelsTestWorkspace) SetConfigField(scope config.Scope, key string, value any) error {
	w.writes = append(w.writes, key)
	return nil
}

// hiddenProviderModel returns the first model of the first catalog provider
// the config does not set up.
func hiddenProviderModel(cfg *config.Config) (string, string) {
	known, err := config.Providers(cfg)
	if err != nil || len(known) == 0 {
		return "", ""
	}
	for _, provider := range known {
		if _, configured := cfg.Providers.Get(string(provider.ID)); configured || len(provider.Models) == 0 {
			continue
		}
		return string(provider.ID), provider.Models[0].ID
	}
	return "", ""
}

// TestModelsDialogListsOnlyConfiguredProviders pins that the model list shows
// the owner's own providers, and offers the rest only on request.
func TestModelsDialogListsOnlyConfiguredProviders(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	st := styles.CharmtonePantera()
	cfg := offlineConfig()
	cfg.Providers.Set("deepseek", config.ProviderConfig{
		ID:     "deepseek",
		Name:   "DeepSeek",
		Models: []catwalk.Model{{ID: "deepseek-flash", Name: "DeepSeek-V4.1-Flash-1017"}},
	})
	cfg.Models = map[config.SelectedModelType]config.SelectedModel{
		config.SelectedModelTypeLarge: {Provider: "deepseek", Model: "deepseek-flash"},
	}
	com := &common.Common{Workspace: &commandsTestWorkspace{cfg: cfg}, Styles: &st}

	m, err := NewModelsForType(com, false, ModelTypeLarge)
	require.NoError(t, err)
	require.Equal(t, []string{"deepseek"}, listedProviderIDs(m), "providers without credentials stay out of the list")

	m.HandleMsg(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	require.Contains(t, listedProviderIDs(m), "openai", "the add-provider toggle lists providers that can be added")
	require.Contains(t, listedProviderIDs(m), "deepseek")

	m.HandleMsg(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	require.Equal(t, []string{"deepseek"}, listedProviderIDs(m), "the toggle returns to the configured providers")

	fresh, err := NewModelsForType(&common.Common{Workspace: &commandsTestWorkspace{cfg: offlineConfig()}, Styles: &st}, true, ModelTypeLarge)
	require.NoError(t, err)
	require.Contains(t, listedProviderIDs(fresh), "openai", "first-run setup lists every provider to choose from")
}

// TestModelsDialogKeepsRecentModelsOfHiddenProviders pins that hiding a
// provider without credentials does not erase its models from the history.
func TestModelsDialogKeepsRecentModelsOfHiddenProviders(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	st := styles.CharmtonePantera()
	cfg := offlineConfig()
	cfg.Providers.Set("deepseek", config.ProviderConfig{
		ID:     "deepseek",
		Name:   "DeepSeek",
		Models: []catwalk.Model{{ID: "deepseek-flash", Name: "DeepSeek-V4.1-Flash-1017"}},
	})
	cfg.Models = map[config.SelectedModelType]config.SelectedModel{
		config.SelectedModelTypeLarge: {Provider: "deepseek", Model: "deepseek-flash"},
	}
	hiddenProvider, hiddenModel := hiddenProviderModel(cfg)
	require.NotEmpty(t, hiddenModel, "the catalog must offer a provider the config does not set up")
	cfg.RecentModels = map[config.SelectedModelType][]config.SelectedModel{
		config.SelectedModelTypeLarge: {
			{Provider: "deepseek", Model: "deepseek-flash"},
			{Provider: hiddenProvider, Model: hiddenModel},
		},
	}
	ws := &modelsTestWorkspace{cfg: cfg}

	m, err := NewModelsForType(&common.Common{Workspace: ws, Styles: &st}, false, ModelTypeLarge)
	require.NoError(t, err)
	require.Equal(t, []string{"deepseek"}, listedProviderIDs(m), "the provider without credentials stays hidden")
	require.Empty(t, ws.writes, "opening the picker must not shorten the history")

	m.HandleMsg(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	require.Contains(t, listedProviderIDs(m), hiddenProvider, "the toggle reveals the hidden provider")
	require.Empty(t, ws.writes, "showing all providers must not change the history either")

	cfg.RecentModels[config.SelectedModelTypeLarge] = append(cfg.RecentModels[config.SelectedModelTypeLarge], config.SelectedModel{Provider: "ghost", Model: "missing"})
	require.NoError(t, m.setProviderItems())
	require.Equal(t, []string{"recent_models.large"}, ws.writes, "a model the catalog no longer has anywhere is still dropped")
}

// TestModelsDialogKeepsTheSearchAcrossTheProviderToggle pins that revealing
// the hidden providers keeps a typed search in effect.
func TestModelsDialogKeepsTheSearchAcrossTheProviderToggle(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	st := styles.CharmtonePantera()
	cfg := offlineConfig()
	cfg.Providers.Set("fixture", config.ProviderConfig{
		ID:   "fixture",
		Name: "Fixture",
		Models: []catwalk.Model{
			{ID: "fixture-needle-model", Name: "Fixture Needle Model"},
			{ID: "fixture-other-model", Name: "Fixture Other Model"},
		},
	})
	cfg.Models = map[config.SelectedModelType]config.SelectedModel{
		config.SelectedModelTypeLarge: {Provider: "fixture", Model: "fixture-needle-model"},
	}
	m, err := NewModelsForType(&common.Common{Workspace: &commandsTestWorkspace{cfg: cfg}, Styles: &st}, false, ModelTypeLarge)
	require.NoError(t, err)

	total := m.list.List.Len()
	m.input.SetValue("needle")
	m.list.SetFilter("needle")
	shown := m.list.List.Len()
	require.Positive(t, shown)
	require.Less(t, shown, total, "sanity: the search leaves something out")

	m.HandleMsg(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})

	require.Contains(t, listedProviderIDs(m), "openai", "the toggle revealed the hidden providers")
	require.Equal(t, len(m.list.VisibleItems()), m.list.List.Len(), "the list shows exactly what the typed search leaves visible")
}
