package detect

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/georgeey123/myjvm/internal/jdk"
)

// DetectCurrentJDKHome returns the JAVA_HOME of the JDK currently in use.
// Order: $JAVA_HOME (if valid) -> `java` on PATH (symlinks resolved) ->
// macOS /usr/libexec/java_home. On macOS, /usr/bin/java is a launcher stub,
// not a JDK, so it is never reported as a home.
func DetectCurrentJDKHome() (string, error) {
	if h := os.Getenv("JAVA_HOME"); h != "" && jdk.IsValidJDK(h) {
		return filepath.Clean(h), nil
	}

	if path, err := exec.LookPath("java"); err == nil {
		if real, err := filepath.EvalSymlinks(path); err == nil {
			if filepath.Base(filepath.Dir(real)) == "bin" {
				home := filepath.Dir(filepath.Dir(real))
				// Java 8 JREs live at <jdk>/jre/bin/java.
				if filepath.Base(home) == "jre" && jdk.IsValidJDK(filepath.Dir(home)) {
					home = filepath.Dir(home)
				}
				if !(runtime.GOOS == "darwin" && home == "/usr") && jdk.IsValidJDK(home) {
					return home, nil
				}
			}
		}
	}

	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("/usr/libexec/java_home").Output(); err == nil {
			home := strings.TrimSpace(string(bytes.TrimSpace(out)))
			if jdk.IsValidJDK(home) {
				return home, nil
			}
		}
	}

	return "", fmt.Errorf("no JDK found via JAVA_HOME, PATH or java_home")
}

// DetectCurrentJDKRoot returns the directory that contains the current JDK,
// i.e. the root that should be scanned for sibling JDKs.
//
//	/usr/lib/jvm/java-17-openjdk/                       -> /usr/lib/jvm
//	/Library/Java/JavaVirtualMachines/x.jdk/Contents/Home -> /Library/Java/JavaVirtualMachines
//	/opt/homebrew/Cellar/openjdk@17/17.0.8/libexec/openjdk.jdk/Contents/Home
//	                                                    -> /opt/homebrew/Cellar/openjdk@17
func DetectCurrentJDKRoot() (string, error) {
	home, err := DetectCurrentJDKHome()
	if err != nil {
		return "", err
	}
	return RootForHome(home), nil
}

// RootForHome maps a JAVA_HOME to the root directory containing that install.
func RootForHome(home string) string {
	install := filepath.Clean(home)
	if filepath.Base(install) == "Home" && filepath.Base(filepath.Dir(install)) == "Contents" {
		install = filepath.Dir(filepath.Dir(install)) // strip /Contents/Home -> x.jdk
		if filepath.Base(filepath.Dir(install)) == "libexec" {
			install = filepath.Dir(filepath.Dir(install)) // Homebrew: strip libexec/openjdk.jdk
		}
	}
	return filepath.Dir(install)
}
