// Package detect provides JDK detection utilities.
package detect

import (
	"os"
	"path/filepath"
)

// ValidRoots filters a list of candidate roots to only those containing JDKs.
// Returns only directories that actually exist and contain at least one JDK.
func ValidRoots(candidates []string) []string {
	result := make([]string, 0, len(candidates))
	for _, r := range candidates {
		if r == "" {
			continue
		}
		if _, err := os.Stat(r); err != nil {
			continue
		}
		if RootContainsJDK(r) {
			result = append(result, r)
		}
	}
	return result
}

func RootContainsJDK(root string) bool {
	if root == "" {
		return false
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Linux style: root/jdk-name/bin/java
		linuxPath := filepath.Join(root, entry.Name(), "bin", "java")
		if _, err := os.Stat(linuxPath); err == nil {
			return true
		}

		// macOS style: root/jdk-name/Contents/Home/bin/java
		macPath := filepath.Join(root, entry.Name(), "Contents", "Home", "bin", "java")
		if _, err := os.Stat(macPath); err == nil {
			return true
		}
	}

	return false
}
