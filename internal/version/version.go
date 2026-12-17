// Package version provides semantic versioning for JDK versions.
package version

import (
	"fmt"
	"strconv"
	"strings"
)

// Version represents a semantic version number (e.g., 17.0.8, 21, 1.8.0).
type Version struct {
	Major int
	Minor int
	Patch int
	Raw   string
}

// Parse parses a version string into a Version struct.
// Supports formats: "17", "17.0", "17.0.8". Extra components
// (e.g. "17.0.8.1") are accepted and ignored. Every component must be a
// plain non-negative integer, so "17abc", "17." and "-1" are rejected.
func Parse(input string) (Version, error) {
	if input == "" {
		return Version{}, fmt.Errorf("invalid version: empty")
	}
	nums := make([]int, 0, 3)
	for i, f := range strings.Split(input, ".") {
		if f == "" || strings.TrimLeft(f, "0123456789") != "" {
			return Version{}, fmt.Errorf("invalid version: %s", input)
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			return Version{}, fmt.Errorf("invalid version: %s", input)
		}
		if i < 3 {
			nums = append(nums, n)
		}
	}
	for len(nums) < 3 {
		nums = append(nums, 0)
	}
	return Version{Major: nums[0], Minor: nums[1], Patch: nums[2], Raw: input}, nil
}

// Precision returns how many components input specifies (1 for "17", 2 for "17.0", ...).
func Precision(input string) int {
	if input == "" {
		return 0
	}
	return strings.Count(input, ".") + 1
}

// NormalizeLegacy converts pre-JDK-9 versions (1.8.0 update 392 -> 8.0.392)
// so that `myjvm use 8` works. Other versions are returned unchanged.
func NormalizeLegacy(v Version, update int) Version {
	if v.Major == 1 && v.Minor >= 2 && v.Minor <= 8 {
		return Version{Major: v.Minor, Minor: 0, Patch: update, Raw: v.Raw}
	}
	return v
}

// String returns the string representation of the version.
// Prefers the original Raw input if available.
func (v Version) String() string {
	if v.Raw != "" {
		return v.Raw
	}
	if v.Patch > 0 {
		return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	}
	if v.Minor > 0 {
		return fmt.Sprintf("%d.%d", v.Major, v.Minor)
	}
	return fmt.Sprintf("%d", v.Major)
}

// Less returns true if v is less than other.
func (v Version) Less(other Version) bool {
	return v.Compare(other) < 0
}

// Compare compares two versions.
// Returns negative if v < other, zero if v == other, positive if v > other.
func (v Version) Compare(other Version) int {
	if v.Major != other.Major {
		return v.Major - other.Major
	}
	if v.Minor != other.Minor {
		return v.Minor - other.Minor
	}
	return v.Patch - other.Patch
}

// Matches checks if v matches the input version specifier, comparing only
// the components the input actually specifies:
// "17" matches 17.x.x, "17.0" matches 17.0.x (not 17.1.x), "17.0.8" exactly.
func (v Version) Matches(input string) bool {
	target, err := Parse(input)
	if err != nil {
		return false
	}
	p := Precision(input)
	if target.Major != v.Major {
		return false
	}
	if p >= 2 && target.Minor != v.Minor {
		return false
	}
	if p >= 3 && target.Patch != v.Patch {
		return false
	}
	return true
}
