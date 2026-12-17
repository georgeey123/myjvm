// Package config provides configuration management for myjvm.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Config holds the myjvm configuration.
type Config struct {
	JDKRoots            []string `json:"jdk_roots"`             // User-added JDK root directories
	CommonRoots         []string `json:"common_roots"`          // OS-specific common JDK locations
	DetectedFromCurrent string   `json:"detected_from_current"` // Root of the JDK detected at init
	DefaultVersion      string   `json:"default_version"`       // Default version to use
}

// homeDir returns the user's home directory, preferring $HOME so that
// tests (and users) can override it.
func homeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return h
}

// ConfigPath returns the path to the configuration file (~/.myjvm/config.json).
func ConfigPath() string {
	home := homeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".myjvm", "config.json")
}

// Exists reports whether the config file is present.
func Exists() bool {
	p := ConfigPath()
	if p == "" {
		return false
	}
	_, err := os.Stat(p)
	return err == nil
}

// Load reads the configuration from disk.
// Returns an empty Config if no config file exists.
func Load() (*Config, error) {
	path := ConfigPath()
	if path == "" {
		return &Config{}, fmt.Errorf("config: cannot determine home directory")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("config: read file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: parse json: %w", err)
	}

	cfg.JDKRoots = NormalizeAndDeduplicate(cfg.JDKRoots)
	cfg.CommonRoots = NormalizeAndDeduplicate(cfg.CommonRoots)
	if cfg.DetectedFromCurrent != "" {
		cfg.DetectedFromCurrent = ExpandPath(cfg.DetectedFromCurrent)
	}

	return &cfg, nil
}

// Save writes the configuration to disk atomically.
// Creates the config directory if it doesn't exist.
func Save(cfg *Config) error {
	path := ConfigPath()
	if path == "" {
		return fmt.Errorf("config: cannot determine home directory")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("config: create directory: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("config: marshal json: %w", err)
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("config: write file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("config: write file: %w", err)
	}
	return nil
}

// DefaultCommonRoots returns OS-specific default JDK root directories,
// including per-user locations under $HOME (IntelliJ, SDKMAN!, asdf).
func DefaultCommonRoots() []string {
	var roots []string
	switch runtime.GOOS {
	case "darwin":
		roots = []string{
			"/Library/Java/JavaVirtualMachines",
			"/System/Library/Java/JavaVirtualMachines",
			"/opt/homebrew/opt", // Homebrew on Apple Silicon: openjdk, openjdk@17, ...
			"/usr/local/opt",    // Homebrew on Intel
			"~/Library/Java/JavaVirtualMachines",
		}
	case "linux":
		roots = []string{
			"/usr/lib/jvm",
			"/usr/java",
			"/opt/java",
			"/opt/jdk",
			"~/.jdks",
		}
	default:
		return []string{}
	}
	roots = append(roots, "~/.sdkman/candidates/java", "~/.asdf/installs/java")
	return NormalizeAndDeduplicate(roots)
}

// ExpandPath expands a leading ~ and $VAR / ${VAR} references and cleans the path.
// Relative paths are made absolute against the current directory.
func ExpandPath(p string) string {
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h := homeDir(); h != "" {
			p = filepath.Join(h, strings.TrimPrefix(p, "~"))
		}
	}
	p = os.Expand(p, func(k string) string {
		if k == "HOME" {
			return homeDir()
		}
		return os.Getenv(k)
	})
	if !filepath.IsAbs(p) {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
	}
	return filepath.Clean(p)
}

// NormalizeAndDeduplicate expands ~ / $HOME, cleans paths (removing trailing
// slashes) and removes duplicates while preserving order.
func NormalizeAndDeduplicate(paths []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(paths))

	for _, p := range paths {
		if strings.TrimSpace(p) == "" {
			continue
		}
		clean := ExpandPath(p)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		result = append(result, clean)
	}

	return result
}
