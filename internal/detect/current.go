package detect

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
)

// DetectCurrentJDKRoot finds the JDK home for the java currently in PATH.
// Follows symlinks and handles macOS .jdk bundle structure (/Contents/Home).
func DetectCurrentJDKRoot() (string, error) {
	path, err := exec.LookPath("java")
	if err != nil {
		return "", fmt.Errorf("java not found in PATH: %w", err)
	}

	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("failed to resolve symlinks: %w", err)
	}

	jdkHome := filepath.Dir(realPath)
	if filepath.Base(jdkHome) == "bin" {
		jdkHome = filepath.Dir(jdkHome)
	}

	if runtime.GOOS == "darwin" {
		if filepath.Base(jdkHome) == "Home" {
			jdkHome = filepath.Dir(jdkHome)
		}
	}

	return jdkHome, nil
}
