package jdk

import (
	"fmt"

	"github.com/georgeey123/myjvm/internal/version"
)

// Resolve finds the highest JDK matching the input version specifier.
// "17.0.8" matches exactly, "17.0" matches 17.0.x, "17" matches 17.x.x;
// among the matches the highest full version wins.
// Returns error if no matching JDK is found.
func Resolve(jdks []JDK, input string) (*JDK, error) {
	if input == "" {
		return nil, fmt.Errorf("resolve: empty input")
	}
	if _, err := version.Parse(input); err != nil {
		return nil, fmt.Errorf("resolve: invalid version: %w", err)
	}

	var best *JDK
	for i := range jdks {
		j := &jdks[i]
		if !j.Version.Matches(input) {
			continue
		}
		if best == nil || j.Version.Compare(best.Version) > 0 {
			best = j
		}
	}

	if best == nil {
		return nil, fmt.Errorf("resolve: no matching JDK found for %s", input)
	}
	out := *best
	return &out, nil
}
