// Package detect provides JDK detection utilities.
package detect

import (
	"os"

	"github.com/georgeey123/myjvm/internal/jdk"
)

// ValidRoots filters a list of candidate roots to only those containing JDKs.
// Returns only directories that actually exist and contain at least one JDK.
// Never returns nil.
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

// RootContainsJDK reports whether root is, or directly contains, a JDK.
// Shares its layout rules with the scanner so the two never disagree.
func RootContainsJDK(root string) bool {
	return jdk.RootContainsJDK(root)
}
