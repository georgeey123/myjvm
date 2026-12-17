package scanner_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/georgeey123/myjvm/internal/detect"
	"github.com/georgeey123/myjvm/internal/jdk"
)

// fakeJDK creates home/bin/java (executable) and a release file.
func fakeJDK(t *testing.T, home, ver string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(home, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "bin", "java"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	rel := "IMPLEMENTOR=\"Test\"\nJAVA_VERSION=\"" + ver + "\"\n"
	if err := os.WriteFile(filepath.Join(home, "release"), []byte(rel), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanRootsLayouts(t *testing.T) {
	tmp := t.TempDir()
	linux := filepath.Join(tmp, "jvm")
	mac := filepath.Join(tmp, "JavaVirtualMachines")
	brew := filepath.Join(tmp, "brew", "opt")

	fakeJDK(t, filepath.Join(linux, "java-17-openjdk"), "17.0.8")
	fakeJDK(t, filepath.Join(linux, "java-8-openjdk"), "1.8.0_392")
	fakeJDK(t, filepath.Join(mac, "temurin-21.jdk", "Contents", "Home"), "21.0.2")
	keg := filepath.Join(tmp, "brew", "Cellar", "openjdk@11", "11.0.20")
	fakeJDK(t, filepath.Join(keg, "libexec", "openjdk.jdk", "Contents", "Home"), "11.0.20")
	os.MkdirAll(brew, 0o755)
	if err := os.Symlink(keg, filepath.Join(brew, "openjdk@11")); err != nil {
		t.Fatal(err)
	}
	// Symlinked duplicate (like Debian's default-java) must not be listed twice.
	os.Symlink(filepath.Join(linux, "java-17-openjdk"), filepath.Join(linux, "default-java"))

	jdks, err := jdk.ScanRoots([]string{linux, mac, brew})
	if err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, j := range jdks {
		got = append(got, j.Version.Major)
	}
	want := []int{21, 17, 11, 8}
	if len(got) != len(want) {
		t.Fatalf("majors = %v, want %v (%+v)", got, want, jdks)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("majors = %v, want %v (sorted descending)", got, want)
		}
	}
	if jdks[0].Path != filepath.Join(mac, "temurin-21.jdk", "Contents", "Home") {
		t.Errorf("mac JAVA_HOME = %s, want .../Contents/Home", jdks[0].Path)
	}
	if r, _ := jdk.Resolve(jdks, "8"); r == nil {
		t.Error("`use 8` should resolve legacy 1.8.0")
	}
}

func TestRootForHome(t *testing.T) {
	tests := map[string]string{
		"/usr/lib/jvm/java-17-openjdk":                                             "/usr/lib/jvm",
		"/Library/Java/JavaVirtualMachines/temurin-21.jdk/Contents/Home":           "/Library/Java/JavaVirtualMachines",
		"/opt/homebrew/Cellar/openjdk@17/17.0.8/libexec/openjdk.jdk/Contents/Home": "/opt/homebrew/Cellar/openjdk@17",
	}
	for home, want := range tests {
		if got := detect.RootForHome(home); got != want {
			t.Errorf("RootForHome(%s) = %s, want %s", home, got, want)
		}
	}
}

func TestDetectCurrentPrefersJAVA_HOME(t *testing.T) {
	home := filepath.Join(t.TempDir(), "jdk-21")
	fakeJDK(t, home, "21")
	t.Setenv("JAVA_HOME", home)
	got, err := detect.DetectCurrentJDKHome()
	if err != nil || got != home {
		t.Errorf("DetectCurrentJDKHome() = %q, %v; want %q", got, err, home)
	}
}
