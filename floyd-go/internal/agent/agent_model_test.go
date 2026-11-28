package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/legacy-ai/floyd/internal/agent/prompt"
	"github.com/legacy-ai/floyd/internal/config"
	"github.com/stretchr/testify/require"
)

// TestBuildAgentRunsOnTheAgentsModel pins that an agent marked for the small
// model runs there. The subagent tool builds the task agent through this path;
// ignoring the choice put every subagent on the large model and its rate limit.
func TestBuildAgentRunsOnTheAgentsModel(t *testing.T) {
	env := testEnv(t)
	model := func(id string) string {
		return `{"id": "` + id + `", "name": "` + id + `", "context_window": 8192, "default_max_tokens": 128}`
	}
	floydJSON := `{
  "options": {"disable_default_providers": true, "disable_provider_auto_update": true},
  "providers": {"mock": {"id": "mock", "name": "Mock", "type": "openai",
    "base_url": "http://127.0.0.1:9/v1", "api_key": "test-key",
    "models": [` + model("mock-large") + `,` + model("mock-small") + `]}},
  "models": {"large": {"provider": "mock", "model": "mock-large"},
             "small": {"provider": "mock", "model": "mock-small"}}
}`
	require.NoError(t, os.WriteFile(filepath.Join(env.workingDir, "floyd.json"), []byte(floydJSON), 0o644))

	cfg, err := config.Init(env.workingDir, "", false)
	require.NoError(t, err)
	cfg.SetupAgents()
	require.Equal(t, config.SelectedModelTypeSmall, cfg.Config().Agents[config.AgentTask].Model, "subagents use the small model unless configured otherwise")

	coord := &coordinator{
		cfg:         cfg,
		sessions:    env.sessions,
		messages:    env.messages,
		permissions: env.permissions,
		history:     env.history,
		filetracker: *env.filetracker,
		agents:      make(map[string]SessionAgent),
		interactive: true,
	}
	ctx := context.Background()

	taskTemplate, err := taskPrompt(prompt.WithWorkingDir(env.workingDir))
	require.NoError(t, err)
	subagent, err := coord.buildAgent(ctx, taskTemplate, cfg.Config().Agents[config.AgentTask], true)
	require.NoError(t, err)
	require.Equal(t, "mock-small", subagent.Model().ModelCfg.Model, "the subagent runs on the small model")
	require.Equal(t, "mock-small", subagent.Model().CatwalkCfg.ID)

	coderTemplate, err := coderPrompt(prompt.WithWorkingDir(env.workingDir))
	require.NoError(t, err)
	coder, err := coord.buildAgent(ctx, coderTemplate, cfg.Config().Agents[config.AgentCoder], false)
	require.NoError(t, err)
	require.Equal(t, "mock-large", coder.Model().ModelCfg.Model, "the main agent keeps the large model")
}
