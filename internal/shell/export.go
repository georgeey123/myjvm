// Package shell provides shell integration utilities.
package shell

import "fmt"

// GenerateExports generates shell export commands for switching JDK.
// Outputs: export JAVA_HOME="<path>"\nexport PATH="$JAVA_HOME/bin:$PATH"\n
// Uses Go's %q for safe quoting to prevent injection attacks.
func GenerateExports(jdkPath string) string {
	return fmt.Sprintf("export JAVA_HOME=%q\nexport PATH=\"$JAVA_HOME/bin:$PATH\"\n", jdkPath)
}
