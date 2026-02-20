// Package config provides configuration management for myjvm.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Config holds the myjvm configuration.
type Config struct {
	JDKRoots            []string `json:"jdk_roots"`             // User-added JDK root directories
	CommonRoots         []string `json:"common_roots"`          // OS-specific common JDK locations
	DetectedFromCurrent string   `json:"detected_from_current"` // Current JDK detected from PATH
	DefaultVersion      string   `json:"default_version"`       // Default version to use
}

// ConfigPath returns the path to the configuration file (~/.myjvm/config.json).
func ConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".myjvm", "config.json")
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

	return &cfg, nil
}

// Save writes the configuration to disk.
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

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("config: write file: %w", err)
	}

	return nil
}

// DefaultCommonRoots returns OS-specific default JDK root directories.
func DefaultCommonRoots() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{
			"/Library/Java/JavaVirtualMachines",
			"/System/Library/Java/JavaVirtualMachines",
			"/usr/local/opt/openjdk",
		}
	case "linux":
		return []string{
			"/usr/lib/jvm",
			"/usr/java",
			"/opt/java",
			"/opt/jdk",
		}
	default:
		return []string{}
	}
}

// NormalizeAndDeduplicate removes duplicates and cleans paths.
// Uses filepath.Clean to resolve relative paths and remove trailing slashes.
func NormalizeAndDeduplicate(paths []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(paths))

	for _, p := range paths {
		if p == "" {
			continue
		}
		clean := filepath.Clean(p)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		result = append(result, clean)
	}

	return result
}
