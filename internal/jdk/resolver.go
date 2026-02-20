package jdk

import (
	"fmt"
	"sort"

	"myjvm/internal/version"
)

// Resolve finds a JDK matching the input version specifier.
// Resolution order:
// 1. Exact match (e.g., "17.0.8" matches "17.0.8")
// 2. Major version match (e.g., "17" matches "17.0.8")
// 3. Highest patch version within major
// Returns error if no matching JDK is found.
func Resolve(jdks []JDK, input string) (*JDK, error) {
	if input == "" {
		return nil, fmt.Errorf("resolve: empty input")
	}

	inputVersion, err := version.Parse(input)
	if err != nil {
		return nil, fmt.Errorf("resolve: invalid version: %w", err)
	}

	sorted := make([]JDK, len(jdks))
	copy(sorted, jdks)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Version.Less(sorted[j].Version)
	})

	var exact *JDK
	var majorMatch *JDK

	for i := range sorted {
		jdk := &sorted[i]

		if jdk.Version.Compare(inputVersion) == 0 {
			if exact == nil || jdk.Version.Patch > exact.Version.Patch {
				exact = jdk
			}
		}

		if jdk.Version.Matches(input) {
			if majorMatch == nil || jdk.Version.Patch > majorMatch.Version.Patch {
				majorMatch = jdk
			}
		}
	}

	if exact != nil {
		return exact, nil
	}

	if majorMatch != nil {
		return majorMatch, nil
	}

	return nil, fmt.Errorf("resolve: no matching JDK found for %s", input)
}
