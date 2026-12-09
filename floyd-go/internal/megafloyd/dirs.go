package megafloyd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Dirs is the megafloyd directory layout.
type Dirs struct {
	// Home is the root, ~/.megafloyd by default.
	Home string
	// Config holds the global floydrc/floyd.json and prompts.
	Config string
	// Data holds global data and per-invocation state (via --data-dir).
	Data string
	// Cache holds regenerable caches and server logs.
	Cache string
	// State holds credentials and other private state.
	State string
	// Logs holds launcher-visible log output.
	Logs string
}

// HomeDir returns the megafloyd home directory. MEGAFLOYD_HOME wins, then the
// default of ~/.megafloyd. A leading ~ in the override is expanded.
func HomeDir() (string, error) {
	if home := os.Getenv(HomeEnv); home != "" {
		return expandHome(home)
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home directory: %w", err)
	}
	return filepath.Join(userHome, DefaultHomeDirName), nil
}

// ConfigDir returns the global configuration directory. Precedence:
// MEGAFLOYD_CONFIG_DIR, then
// $MEGAFLOYD_HOME/config.
func ConfigDir(home string) string {
	if dir := os.Getenv(ConfigEnv); dir != "" {
		return mustExpand(dir)
	}
	return filepath.Join(home, "config")
}

// DataDir returns the global data directory. Precedence: MEGAFLOYD_DATA_DIR,
// then $MEGAFLOYD_HOME/data.
func DataDir(home string) string {
	if dir := os.Getenv(DataEnv); dir != "" {
		return mustExpand(dir)
	}
	return filepath.Join(home, "data")
}

// CacheDir returns the cache directory. Precedence: MEGAFLOYD_CACHE_DIR,
// then $MEGAFLOYD_HOME/cache. An inherited FLOYD_CACHE_DIR is ignored; that
// chassis mirror is written from this value by [ChassisEnv].
func CacheDir(home string) string {
	if dir := os.Getenv(CacheEnv); dir != "" {
		return mustExpand(dir)
	}
	return filepath.Join(home, "cache")
}

// Resolve returns the full directory layout for the current environment.
//
// Every directory must be absolute. An override that is not (for example a
// Windows-style "C:/..." or a bare folder name) is reported instead of being
// resolved against whatever directory the process happens to be started from,
// which would make state appear to move for no visible reason.
func Resolve() (Dirs, error) {
	home, err := HomeDir()
	if err != nil {
		return Dirs{}, err
	}
	dirs := Dirs{
		Home:   home,
		Config: ConfigDir(home),
		Data:   DataDir(home),
		Cache:  CacheDir(home),
		State:  filepath.Join(home, "state"),
		Logs:   filepath.Join(home, "logs"),
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"home", dirs.Home},
		{"config", dirs.Config},
		{"data", dirs.Data},
		{"cache", dirs.Cache},
	} {
		if !filepath.IsAbs(field.value) {
			return Dirs{}, fmt.Errorf("%s directory %q is not an absolute path; set an absolute MEGAFLOYD_HOME or MEGAFLOYD_*_DIR override", field.name, field.value)
		}
	}
	return dirs, nil
}

// Ensure creates every directory in the layout.
func (d Dirs) Ensure() error {
	for _, dir := range d.All() {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}
	return nil
}

// All returns every directory in the layout, in display order.
func (d Dirs) All() []string {
	return []string{d.Home, d.Config, d.Data, d.Cache, d.State, d.Logs}
}

func expandHome(p string) (string, error) {
	if p != "~" && !strings.HasPrefix(p, "~/") && !strings.HasPrefix(p, `~\`) {
		cleaned := filepath.Clean(p)
		if !filepath.IsAbs(cleaned) {
			return "", fmt.Errorf("%q is not an absolute path", p)
		}
		return cleaned, nil
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %q: %w", p, err)
	}
	if p == "~" {
		return userHome, nil
	}
	return filepath.Join(userHome, p[2:]), nil
}

// mustExpand expands ~ when possible and otherwise returns the cleaned path.
// The launcher has already validated writability by this point.
func mustExpand(p string) string {
	expanded, err := expandHome(p)
	if err != nil {
		return filepath.Clean(p)
	}
	return expanded
}
