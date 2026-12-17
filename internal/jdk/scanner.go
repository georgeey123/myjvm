// Package jdk provides JDK scanning and resolution.
package jdk

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/georgeey123/myjvm/internal/version"
)

// JDK represents an installed Java Development Kit.
type JDK struct {
	Path    string          // Full path to JDK home (e.g., /Library/.../jdk-17.jdk/Contents/Home)
	Version version.Version // Parsed version number
	Raw     string          // Raw version string (from release file or java -version)
}

// Matches `version "17.0.8"`, `version "1.8.0_392"`, `version "21" 2023-09-19`, `version "22-ea"`.
var versionOutputRegex = regexp.MustCompile(`version "([0-9][0-9._]*)`)

// ScanRoots scans all root directories for installed JDKs.
// A root may be a directory of JDKs (/usr/lib/jvm, /Library/Java/JavaVirtualMachines,
// /opt/homebrew/opt) or a JDK home itself (/usr/local/opt/openjdk).
// Symlinked entries are followed; the same JDK reached twice is reported once.
// Returns JDKs sorted by version, highest first.
func ScanRoots(roots []string) ([]JDK, error) {
	var jdks []JDK
	seen := map[string]bool{}

	add := func(candidate string) {
		home := FindHome(candidate)
		if home == "" {
			return
		}
		key := home
		if real, err := filepath.EvalSymlinks(home); err == nil {
			key = real
		}
		if seen[key] {
			return
		}
		v, err := DetectVersion(home)
		if err != nil {
			return
		}
		seen[key] = true
		jdks = append(jdks, JDK{Path: home, Version: v, Raw: v.Raw})
	}

	for _, root := range roots {
		if root == "" {
			continue
		}
		// The root itself may be a JDK home (e.g. Homebrew's opt/openjdk).
		add(root)

		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			p := filepath.Join(root, entry.Name())
			if !isDir(p) { // follows symlinks, unlike entry.IsDir()
				continue
			}
			add(p)
		}
	}

	sort.SliceStable(jdks, func(i, j int) bool {
		return jdks[i].Version.Compare(jdks[j].Version) > 0
	})
	return jdks, nil
}

// FindHome returns the JAVA_HOME for a JDK install directory, or "" if
// dir doesn't contain a JDK. Handles:
//   - Linux / plain:  dir/bin/java                              -> dir
//   - macOS bundle:   dir/Contents/Home/bin/java                -> dir/Contents/Home
//   - Homebrew keg:   dir/libexec/openjdk.jdk/Contents/Home     -> that Home
func FindHome(dir string) string {
	candidates := []string{
		filepath.Join(dir, "Contents", "Home"),
		filepath.Join(dir, "libexec", "openjdk.jdk", "Contents", "Home"),
		dir,
	}
	for _, home := range candidates {
		if isExecutable(filepath.Join(home, "bin", "java")) {
			return home
		}
	}
	return ""
}

// RootContainsJDK checks if a directory is, or directly contains, a JDK.
func RootContainsJDK(root string) bool {
	if root == "" {
		return false
	}
	if FindHome(root) != "" {
		return true
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		p := filepath.Join(root, entry.Name())
		if isDir(p) && FindHome(p) != "" {
			return true
		}
	}
	return false
}

// IsValidJDK checks if a path is a JDK home with an executable bin/java.
func IsValidJDK(path string) bool {
	return path != "" && isExecutable(filepath.Join(path, "bin", "java"))
}

// DetectVersion reads the version of the JDK at home. It prefers the
// `release` file (fast, no process spawn) and falls back to `java -version`.
func DetectVersion(home string) (version.Version, error) {
	if v, err := versionFromRelease(filepath.Join(home, "release")); err == nil {
		return v, nil
	}
	return ExtractVersion(filepath.Join(home, "bin", "java"))
}

// ExtractVersion runs java -version and parses the output to extract the version.
// Parses output like: `openjdk version "17.0.8" 2023-07-18`.
func ExtractVersion(javaBinary string) (version.Version, error) {
	cmd := exec.Command(javaBinary, "-version")
	var out bytes.Buffer
	cmd.Stderr = &out
	cmd.Stdout = &out
	// Don't let a user's JAVA_TOOL_OPTIONS etc. break parsing.
	cmd.Env = append(os.Environ(), "JAVA_TOOL_OPTIONS=", "_JAVA_OPTIONS=")

	if err := cmd.Run(); err != nil {
		return version.Version{}, fmt.Errorf("failed to run java -version: %w", err)
	}

	match := versionOutputRegex.FindStringSubmatch(out.String())
	if len(match) < 2 {
		return version.Version{}, fmt.Errorf("could not parse version from: %s", out.String())
	}
	return ParseJavaVersion(match[1])
}

// ParseJavaVersion parses a Java version string as printed by the JDK,
// including legacy "1.8.0_392" forms (normalized to 8.0.392).
func ParseJavaVersion(s string) (version.Version, error) {
	s = strings.TrimSpace(s)
	// Cut off build/pre-release suffixes: 17.0.8+7, 22-ea
	if i := strings.IndexAny(s, "+- "); i >= 0 {
		s = s[:i]
	}
	update := 0
	base := s
	if i := strings.IndexByte(s, '_'); i >= 0 {
		base = s[:i]
		update, _ = strconv.Atoi(s[i+1:])
	}
	v, err := version.Parse(strings.TrimSuffix(base, "."))
	if err != nil {
		return version.Version{}, fmt.Errorf("invalid version: %w", err)
	}
	v.Raw = s
	return version.NormalizeLegacy(v, update), nil
}

func versionFromRelease(path string) (version.Version, error) {
	f, err := os.Open(path)
	if err != nil {
		return version.Version{}, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "JAVA_VERSION=") {
			continue
		}
		val := strings.Trim(strings.TrimPrefix(line, "JAVA_VERSION="), `"' `)
		return ParseJavaVersion(val)
	}
	return version.Version{}, fmt.Errorf("no JAVA_VERSION in %s", path)
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func isExecutable(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0111 != 0
}
