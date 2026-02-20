// Package version provides semantic versioning for JDK versions.
package version

import "fmt"

// Version represents a semantic version number (e.g., 17.0.8, 21, 1.8.0).
type Version struct {
	Major int
	Minor int
	Patch int
	Raw   string
}

// Parse parses a version string into a Version struct.
// Supports formats: "17", "17.0", "17.0.8".
// Returns an error for invalid version strings.
func Parse(input string) (Version, error) {
	var v Version
	parts := 0
	parts, _ = fmt.Sscanf(input, "%d.%d.%d", &v.Major, &v.Minor, &v.Patch)
	if parts == 3 {
		v.Raw = input
		return v, nil
	}
	parts, _ = fmt.Sscanf(input, "%d.%d", &v.Major, &v.Minor)
	if parts == 2 {
		v.Raw = input
		return v, nil
	}
	parts, _ = fmt.Sscanf(input, "%d", &v.Major)
	if parts == 1 {
		v.Raw = input
		return v, nil
	}
	return Version{}, fmt.Errorf("invalid version: %s", input)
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

// Matches checks if v matches the input version specifier.
// "17" matches "17.x.x", "17.0" matches "17.0.x", "17.0.8" matches exactly.
func (v Version) Matches(input string) bool {
	target, err := Parse(input)
	if err != nil {
		return false
	}
	if target.Major != v.Major {
		return false
	}
	if target.Minor > 0 && v.Minor != target.Minor {
		return false
	}
	if target.Patch > 0 && v.Patch != target.Patch {
		return false
	}
	return true
}
