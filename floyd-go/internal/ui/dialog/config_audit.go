package dialog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/legacy-ai/floyd/internal/config"
	"github.com/legacy-ai/floyd/internal/megafloyd"
	"github.com/legacy-ai/floyd/internal/ui/common"
)

const (
	ConfigAuditID              = "config_audit"
	configAuditDialogMaxWidth  = 100
	configAuditDialogMaxHeight = 30
)

// ConfigAudit represents a dialog showing config audit results.
type ConfigAudit struct {
	com    *common.Common
	help   help.Model
	audit  ConfigAuditResult
	width  int
	height int

	keyMap struct {
		Close key.Binding
	}
}

// ConfigSource is one file MegaFloyd consults, in load order.
type ConfigSource struct {
	// Role is where the file sits in the configuration chain.
	Role string
	// Path is the resolved absolute file path.
	Path string
	// Exists reports whether the file is present as a regular file.
	Exists bool
	// Servers lists the MCP server names the file defines.
	Servers []string
}

// ConfigAuditResult contains the results of a config audit.
type ConfigAuditResult struct {
	Sources          []ConfigSource
	Warnings         []ConfigWarning
	DuplicateServers []DuplicateServer
	// LegacyFiles are MegaFloyd-family files this version does not read.
	LegacyFiles []string
}

// ConfigWarning represents a configuration issue.
type ConfigWarning struct {
	Level   string // "error", "warn", "info"
	Message string
	Source  string
}

// DuplicateServer represents a duplicate MCP server definition.
type DuplicateServer struct {
	Name      string
	Locations []string
}

var _ Dialog = (*ConfigAudit)(nil)

// NewConfigAudit creates a new config audit dialog.
func NewConfigAudit(com *common.Common, audit ConfigAuditResult) (*ConfigAudit, error) {
	c := &ConfigAudit{
		com:   com,
		audit: audit,
	}

	help := help.New()
	help.Styles = com.Styles.DialogHelpStyles()
	c.help = help

	c.keyMap.Close = CloseKey

	return c, nil
}

// ID implements Dialog.
func (c *ConfigAudit) ID() string {
	return ConfigAuditID
}

// HandleMsg implements [Dialog].
func (c *ConfigAudit) HandleMsg(msg tea.Msg) Action {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if key.Matches(msg, c.keyMap.Close) {
			return ActionClose{}
		}
	case tea.WindowSizeMsg:
		c.width = msg.Width
		c.height = msg.Height
	}
	return nil
}

// Cursor implements [Dialog].
func (c *ConfigAudit) Cursor() *tea.Cursor {
	return nil
}

// Draw implements [Dialog].
func (c *ConfigAudit) Draw(scr uv.Screen, area uv.Rectangle) *tea.Cursor {
	t := c.com.Styles
	width := max(0, min(configAuditDialogMaxWidth, area.Dx()))
	height := max(0, min(configAuditDialogMaxHeight, area.Dy()))

	var content strings.Builder

	// Title
	content.WriteString(t.Dialog.Title.Render("Config Audit Report"))
	content.WriteString("\n\n")

	// Config sources
	sectionStyle := t.Dialog.PrimaryText.Bold(true)
	content.WriteString(sectionStyle.Render("Config Sources (in load order):"))
	content.WriteString("\n")
	if len(c.audit.Sources) == 0 {
		content.WriteString("  no configuration sources resolved\n")
	}
	for _, source := range c.audit.Sources {
		content.WriteString(fmt.Sprintf("  %-13s %s%s\n",
			source.Role+":", c.pathStatus(source.Path, source.Exists), serversSuffix(source.Servers)))
	}
	content.WriteString("\n")

	// Duplicate servers
	if len(c.audit.DuplicateServers) > 0 {
		content.WriteString(sectionStyle.Render("Duplicate MCP Servers:"))
		content.WriteString("\n")
		for _, dup := range c.audit.DuplicateServers {
			content.WriteString(fmt.Sprintf("  ⚠️  %s defined in %d locations:\n", dup.Name, len(dup.Locations)))
			for _, loc := range dup.Locations {
				content.WriteString(fmt.Sprintf("      - %s\n", loc))
			}
		}
		content.WriteString("\n")
	}

	// Warnings
	if len(c.audit.Warnings) > 0 {
		content.WriteString(sectionStyle.Render("Warnings:"))
		content.WriteString("\n")
		for _, w := range c.audit.Warnings {
			icon := "ℹ️"
			if w.Level == "error" {
				icon = "❌"
			} else if w.Level == "warn" {
				icon = "⚠️"
			}
			content.WriteString(fmt.Sprintf("  %s [%s] %s\n", icon, w.Source, w.Message))
		}
		content.WriteString("\n")
	}

	// Legacy files
	if len(c.audit.LegacyFiles) > 0 {
		content.WriteString(sectionStyle.Render("Legacy Config Files:"))
		content.WriteString("\n")
		for _, f := range c.audit.LegacyFiles {
			content.WriteString(fmt.Sprintf("  📄 %s (not read; move any servers you want into the global config)\n", f))
		}
		content.WriteString("\n")
	}

	// Summary
	content.WriteString(sectionStyle.Render("Summary:"))
	content.WriteString("\n")
	issues := len(c.audit.DuplicateServers) + len(c.audit.Warnings) + len(c.audit.LegacyFiles)
	if issues == 0 {
		content.WriteString("  ✅ No configuration issues detected\n")
	} else {
		content.WriteString(fmt.Sprintf("  ⚠️  %d duplicate servers, %d warnings, %d legacy files\n",
			len(c.audit.DuplicateServers), len(c.audit.Warnings), len(c.audit.LegacyFiles)))
	}

	innerWidth := width - t.Dialog.View.GetHorizontalFrameSize()
	help := renderDialogHelp(t, &c.help, c, innerWidth)

	fullContent := t.Dialog.View.
		Width(width).
		Height(height).
		Render(content.String() + "\n" + help)

	DrawCenter(scr, area, fullContent)
	return nil
}

func serversSuffix(servers []string) string {
	if len(servers) == 0 {
		return ""
	}
	if len(servers) == 1 {
		return " · 1 MCP server"
	}
	return fmt.Sprintf(" · %d MCP servers", len(servers))
}

func (c *ConfigAudit) pathStatus(path string, exists bool) string {
	if exists {
		return c.com.Styles.Tool.IconSuccess.Render("✓ " + path)
	}
	return c.com.Styles.Dialog.SecondaryText.Render("✗ " + path + " (not found)")
}

// ShortHelp implements [help.KeyMap].
func (c *ConfigAudit) ShortHelp() []key.Binding {
	return []key.Binding{c.keyMap.Close}
}

// FullHelp implements [help.KeyMap].
func (c *ConfigAudit) FullHelp() [][]key.Binding {
	return [][]key.Binding{{c.keyMap.Close}}
}

// RunConfigAudit performs a configuration audit for one working directory.
//
// It reports only the files MegaFloyd itself consults, in the order the loader
// consults them, and only names another file when that file is a MegaFloyd
// leftover. Configuration owned by a different application is not
// MegaFloyd's to warn about. dataDir is the workspace store directory the
// engine uses; when it is empty the canonical workspace store is resolved.
func RunConfigAudit(workingDir, dataDir string) ConfigAuditResult {
	result := ConfigAuditResult{
		Sources:          []ConfigSource{},
		Warnings:         []ConfigWarning{},
		DuplicateServers: []DuplicateServer{},
		LegacyFiles:      []string{},
	}

	globalConfig := config.GlobalConfig()
	globalData := config.GlobalConfigData()
	// The shell sibling sits beside the JSON config: floydrc next to floyd.json.
	globalShell := strings.TrimSuffix(globalConfig, ".json") + "rc"

	if dataDir == "" && megafloyd.IsActive() {
		// A workspace registry miss is not an audit failure; the loader simply
		// has no workspace data file to read.
		if resolved, err := megafloyd.WorkspaceDataDir(workingDir); err == nil {
			dataDir = resolved
		}
	}

	seen := make(map[string]bool)
	appendSource := func(path, role string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		source := ConfigSource{Role: role, Path: path}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			source.Exists = true
		}
		result.Sources = append(result.Sources, source)
	}
	for _, path := range config.ProjectConfigs(workingDir) {
		appendSource(path, configSourceRole(path, globalConfig, globalData, globalShell))
	}
	// The loader merges the workspace's own data file last, so the audit must
	// show it or it hides the file most likely to override everything else.
	if dataDir != "" {
		appendSource(filepath.Join(dataDir, filepath.Base(globalData)), "Workspace data")
	}

	// Read MCP server names from every JSON source, then report the names that
	// more than one source defines. Shell configs (floydrc) are executable and
	// are not parsed here.
	locations := make(map[string][]string)
	for i := range result.Sources {
		source := &result.Sources[i]
		if !source.Exists {
			continue
		}
		names, err := readMCPServerNames(source.Path)
		if err != nil {
			result.Warnings = append(result.Warnings, ConfigWarning{
				Level:   "warn",
				Message: fmt.Sprintf("Could not read MCP servers: %v", err),
				Source:  filepath.Base(source.Path),
			})
			continue
		}
		source.Servers = names
		for _, name := range names {
			locations[name] = append(locations[name], source.Path)
		}
	}
	for name, paths := range locations {
		if len(paths) < 2 {
			continue
		}
		sort.Strings(paths)
		result.DuplicateServers = append(result.DuplicateServers, DuplicateServer{Name: name, Locations: paths})
	}
	sort.Slice(result.DuplicateServers, func(i, j int) bool {
		return result.DuplicateServers[i].Name < result.DuplicateServers[j].Name
	})

	// Only a leftover from the earlier Floyd home is MegaFloyd's to report.
	// Other tools' config files are not "orphaned" by MegaFloyd's rules.
	if megafloyd.IsActive() {
		if home, err := megafloyd.HomeDir(); err == nil {
			legacy := filepath.Join(filepath.Dir(home), ".floyd", "mcp.json")
			if info, statErr := os.Stat(legacy); statErr == nil && info.Mode().IsRegular() {
				result.LegacyFiles = append(result.LegacyFiles, legacy)
				result.Warnings = append(result.Warnings, ConfigWarning{
					Level:   "warn",
					Message: "Legacy Floyd MCP file is not loaded by MegaFloyd; merge its servers into the global config",
					Source:  "legacy mcp.json",
				})
			}
		}
	}

	return result
}

func configSourceRole(path, globalConfig, globalData, globalShell string) string {
	switch {
	case path == globalConfig:
		return "Global"
	case path == globalShell:
		return "Global shell"
	case path == globalData:
		return "Global data"
	case strings.HasPrefix(path, string(filepath.Separator)+"etc"+string(filepath.Separator)):
		return "System"
	default:
		return "Project"
	}
}

// readMCPServerNames returns the sorted MCP server names a JSON config file
// defines. A shell config is not JSON and returns no names without an error.
func readMCPServerNames(path string) ([]string, error) {
	if base := filepath.Base(path); strings.HasSuffix(base, "rc") {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var document struct {
		MCP map[string]json.RawMessage `json:"mcp"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(document.MCP))
	for name := range document.MCP {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}
