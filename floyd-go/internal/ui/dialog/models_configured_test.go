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
