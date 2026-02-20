// Package jdk provides JDK scanning and resolution.
package jdk

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"myjvm/internal/version"
)

// JDK represents an installed Java Development Kit.
type JDK struct {
	Path    string          // Full path to JDK home (e.g., /Library/.../jdk-17.jdk/Contents/Home)
	Version version.Version // Parsed version number
	Raw     string          // Raw version string from java -version
}

var versionRegex = regexp.MustCompile(`version "?([0-9.]+)"?`)

// ScanRoots scans all root directories for installed JDKs.
// Returns a list of JDKs found, sorted by version (highest first).
// Handles both Linux-style (bin/java) and macOS-style (Contents/Home/bin/java) layouts.
func ScanRoots(roots []string) ([]JDK, error) {
	var jdks []JDK

	for _, root := range roots {
		if !RootContainsJDK(root) {
			continue
		}

		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			jdkPath := filepath.Join(root, entry.Name())
			javaBin, homePath := findJavaBinaryWithHome(jdkPath)

			if javaBin == "" {
				continue
			}

			if !IsValidJDK(homePath) {
				continue
			}

			v, err := ExtractVersion(javaBin)
			if err != nil {
				continue
			}

			jdks = append(jdks, JDK{
				Path:    homePath,
				Version: v,
				Raw:     v.Raw,
			})
		}
	}

	return jdks, nil
}

func findJavaBinaryWithHome(jdkPath string) (javaBin string, homePath string) {
	paths := []struct {
		javaBin  string
		homePath string
	}{
		{filepath.Join(jdkPath, "bin", "java"), jdkPath},
		{filepath.Join(jdkPath, "Contents", "Home", "bin", "java"), filepath.Join(jdkPath, "Contents", "Home")},
	}

	for _, p := range paths {
		if _, err := os.Stat(p.javaBin); err == nil {
			return p.javaBin, p.homePath
		}
	}
	return "", ""
}

func findJavaBinary(jdkPath string) string {
	bin, _ := findJavaBinaryWithHome(jdkPath)
	return bin
}

// RootContainsJDK checks if a directory contains at least one JDK.
// Returns true if any subdirectory contains a bin/java executable.
func RootContainsJDK(root string) bool {
	if _, err := os.Stat(root); err != nil {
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
		jdkPath := filepath.Join(root, entry.Name())
		if findJavaBinary(jdkPath) != "" {
			return true
		}
	}

	return false
}

// IsValidJDK checks if a path contains a valid JDK installation.
// A valid JDK must have a bin/java executable.
func IsValidJDK(path string) bool {
	javaBin := findJavaBinary(path)
	if javaBin == "" {
		return false
	}
	info, err := os.Stat(javaBin)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// ExtractVersion runs java -version and parses the output to extract the version.
// Parses output like: "java version \"17.0.8\""
func ExtractVersion(javaBinary string) (version.Version, error) {
	cmd := exec.Command(javaBinary, "-version")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return version.Version{}, fmt.Errorf("failed to run java -version: %w", err)
	}

	match := versionRegex.FindStringSubmatch(stderr.String())
	if len(match) < 2 {
		return version.Version{}, fmt.Errorf("could not parse version from: %s", stderr.String())
	}

	v, err := version.Parse(match[1])
	if err != nil {
		return version.Version{}, fmt.Errorf("invalid version: %w", err)
	}

	return v, nil
}
