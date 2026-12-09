package dialog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// auditFixture builds an isolated MegaFloyd home and workspace.
func auditFixture(t *testing.T) (home, workspace string) {
	t.Helper()
	root := t.TempDir()
	home = filepath.Join(root, ".megafloyd")
	workspace = filepath.Join(root, "project")
	require.NoError(t, os.MkdirAll(filepath.Join(home, "config"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(home, "data"), 0o755))
	require.NoError(t, os.MkdirAll(workspace, 0o755))
	t.Setenv("MEGAFLOYD_HOME", home)
	t.Setenv("MEGAFLOYD_ACTIVE", "1")
	return home, workspace
}

func writeConfig(t *testing.T, path, body string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

func sourceAt(audit ConfigAuditResult, path string) (ConfigSource, bool) {
	for _, source := range audit.Sources {
		if source.Path == path {
			return source, true
		}
	}
	return ConfigSource{}, false
}

func TestRunConfigAuditReportsTheSourcesItLoads(t *testing.T) {
	home, workspace := auditFixture(t)
	global := filepath.Join(home, "config", "floyd.json")
	data := filepath.Join(home, "data", "floyd.json")
	project := filepath.Join(workspace, "megafloyd.json")
	workspaceDataDir := filepath.Join(home, "data", "workspaces", "hash")
	require.NoError(t, os.MkdirAll(workspaceDataDir, 0o755))
	workspaceData := filepath.Join(workspaceDataDir, "floyd.json")

	writeConfig(t, global, `{"mcp":{"alpha":{},"shared":{}}}`)
	writeConfig(t, data, `{"mcp":{"shared":{},"beta":{}}}`)
	writeConfig(t, project, `{"mcp":{"gamma":{}}}`)
	writeConfig(t, workspaceData, `{"mcp":{"delta":{}}}`)

	audit := RunConfigAudit(workspace, workspaceDataDir)

	for _, want := range []struct {
		path  string
		role  string
		names []string
	}{
		{global, "Global", []string{"alpha", "shared"}},
		{data, "Global data", []string{"beta", "shared"}},
		{project, "Project", []string{"gamma"}},
		{workspaceData, "Workspace data", []string{"delta"}},
	} {
		source, ok := sourceAt(audit, want.path)
		require.True(t, ok, "audit must list %s", want.path)
		require.Equal(t, want.role, source.Role)
		require.True(t, source.Exists)
		require.Equal(t, want.names, source.Servers)
	}

	require.Len(t, audit.DuplicateServers, 1)
	require.Equal(t, "shared", audit.DuplicateServers[0].Name)
	require.Equal(t, []string{global, data}, audit.DuplicateServers[0].Locations,
		"duplicates are the names more than one loaded file defines")

	require.Empty(t, audit.LegacyFiles)
	require.Empty(t, audit.Warnings, "a healthy set of sources raises no warning")
}

func TestRunConfigAuditFlagsOnlyMegaFloydLegacyFiles(t *testing.T) {
	home, workspace := auditFixture(t)
	legacyDir := filepath.Join(filepath.Dir(home), ".floyd")
	require.NoError(t, os.MkdirAll(legacyDir, 0o755))
	legacy := filepath.Join(legacyDir, "mcp.json")
	writeConfig(t, legacy, `{"mcp":{"old":{}}}`)

	audit := RunConfigAudit(workspace, "")

	require.Equal(t, []string{legacy}, audit.LegacyFiles)
	require.Len(t, audit.Warnings, 1)
	require.Contains(t, audit.Warnings[0].Message, "not loaded by MegaFloyd")
	for _, source := range audit.Sources {
		require.NotEqual(t, legacy, source.Path, "a legacy file is reported, never loaded")
	}
}

func TestRunConfigAuditWarnsOnUnreadableJSON(t *testing.T) {
	home, workspace := auditFixture(t)
	writeConfig(t, filepath.Join(home, "config", "floyd.json"), `{"mcp":`)

	audit := RunConfigAudit(workspace, "")

	require.Len(t, audit.Warnings, 1)
	require.Contains(t, audit.Warnings[0].Message, "Could not read MCP servers")
	require.Empty(t, audit.DuplicateServers)
}

func TestRunConfigAuditNeverClaimsAnotherAppsConfigIsOrphaned(t *testing.T) {
	_, workspace := auditFixture(t)
	audit := RunConfigAudit(workspace, "")
	for _, file := range audit.LegacyFiles {
		require.NotContains(t, file, ".claude")
		require.NotContains(t, file, "claude-code")
	}
}
