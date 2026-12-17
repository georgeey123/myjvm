package shell_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/georgeey123/myjvm/internal/shell"
)

func TestGenerateExports(t *testing.T) {
	for _, p := range []string{
		"/Library/Java/JavaVirtualMachines/jdk-17.jdk/Contents/Home",
		"/usr/lib/jvm/java-17-openjdk",
		"",
	} {
		got := shell.GenerateExports(p)
		if !strings.Contains(got, "export JAVA_HOME=") || !strings.Contains(got, "export PATH=") {
			t.Errorf("GenerateExports(%q) = %q, missing exports", p, got)
		}
	}
}

func TestGenerateExportsWithPath_ReplacesOldJDK(t *testing.T) {
	got := shell.GenerateExportsWithPath(
		"/jvm/21",
		"/jvm/17/bin:/usr/bin::/usr/bin:/bin",
		[]string{"/jvm/17"},
	)
	want := "export JAVA_HOME='/jvm/21'\nexport PATH='/jvm/21/bin:/usr/bin:/bin'\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestGenerateExportsWithPath_Idempotent(t *testing.T) {
	once := shell.GenerateExportsWithPath("/jvm/21", "/usr/bin", nil)
	twice := shell.GenerateExportsWithPath("/jvm/21", "/jvm/21/bin:/usr/bin", []string{"/jvm/21"})
	if once != twice {
		t.Errorf("switching twice changed PATH:\n%s\nvs\n%s", once, twice)
	}
}

// Evaluate the generated exports in a real shell and check nothing is
// expanded or executed, whatever the path contains.
func TestGenerateExportsNoInjection(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not available")
	}
	for _, evil := range []string{
		"17; rm -rf /",
		`/tmp/$(touch /tmp/myjvm-pwned)`,
		"/tmp/`id`",
		`/tmp/it's "quoted" \ $HOME`,
		"/tmp/ünïcode",
	} {
		script := shell.GenerateExportsWithPath(evil, "/usr/bin:/bin", nil) + `printf %s "$JAVA_HOME"`
		out, err := exec.Command(sh, "-c", script).Output()
		if err != nil {
			t.Fatalf("eval failed for %q: %v", evil, err)
		}
		if string(out) != evil {
			t.Errorf("JAVA_HOME = %q, want literal %q", out, evil)
		}
	}
}

func TestWrapperParses(t *testing.T) {
	for _, name := range []string{"bash", "zsh"} {
		bin, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		if out, err := exec.Command(bin, "-n", "-c", shell.Wrapper()).CombinedOutput(); err != nil {
			t.Errorf("%s rejected wrapper: %v\n%s", name, err, out)
		}
	}
}
