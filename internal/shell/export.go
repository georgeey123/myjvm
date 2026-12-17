// Package shell provides shell integration utilities.
package shell

import (
	"os"
	"path/filepath"
	"strings"
)

// Quote returns s as a single-quoted POSIX shell word.
// Inside single quotes the shell expands nothing ($, `, \, " are literal),
// so the only character that needs handling is the single quote itself.
func Quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// GenerateExports generates shell export commands for switching JDK,
// prepending the JDK's bin directory to the current process PATH and
// dropping the previous JAVA_HOME/bin.
func GenerateExports(jdkPath string) string {
	return GenerateExportsWithPath(jdkPath, os.Getenv("PATH"), []string{os.Getenv("JAVA_HOME")})
}

// GenerateExportsWithPath builds the export lines for jdkPath.
//
// currentPath is the caller's PATH. staleHomes are JDK homes whose bin
// directories should be removed from PATH (e.g. the previous JAVA_HOME and
// every other known JDK), so switching repeatedly doesn't stack old JDKs.
// Empty and duplicate PATH entries are also dropped.
func GenerateExportsWithPath(jdkPath, currentPath string, staleHomes []string) string {
	newBin := filepath.Join(jdkPath, "bin")

	stale := map[string]bool{}
	for _, h := range staleHomes {
		if h == "" {
			continue
		}
		stale[filepath.Clean(filepath.Join(h, "bin"))] = true
	}

	parts := []string{newBin}
	seen := map[string]bool{filepath.Clean(newBin): true}
	for _, p := range filepath.SplitList(currentPath) {
		if p == "" {
			continue
		}
		c := filepath.Clean(p)
		if seen[c] || stale[c] {
			continue
		}
		seen[c] = true
		parts = append(parts, p)
	}

	var b strings.Builder
	b.WriteString("export JAVA_HOME=" + Quote(jdkPath) + "\n")
	b.WriteString("export PATH=" + Quote(strings.Join(parts, string(os.PathListSeparator))) + "\n")
	return b.String()
}

// Wrapper returns a shell function (bash and zsh) that makes `myjvm use <v>`
// change the current shell. Intended for: eval "$(myjvm shell-init)".
// It finds the binary via `command`, so it works wherever myjvm is installed,
// and it only evals output when myjvm succeeded.
func Wrapper() string {
	return `myjvm() {
  if [ "$1" = "use" ]; then
    local __myjvm_out
    __myjvm_out="$(command myjvm "$@")" || return $?
    eval "$__myjvm_out"
  else
    command myjvm "$@"
  fi
}
`
}
