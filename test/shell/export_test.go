package shell_test

import (
	"myjvm/internal/shell"
	"testing"
)

func TestGenerateExports(t *testing.T) {
	tests := []struct {
		name     string
		jdkPath  string
		wantJAVA bool
		wantPATH bool
	}{
		{
			name:     "standard path",
			jdkPath:  "/Library/Java/JavaVirtualMachines/jdk-17.jdk/Contents/Home",
			wantJAVA: true,
			wantPATH: true,
		},
		{
			name:     "linux path",
			jdkPath:  "/usr/lib/jvm/java-17-openjdk",
			wantJAVA: true,
			wantPATH: true,
		},
		{
			name:     "empty path",
			jdkPath:  "",
			wantJAVA: true,
			wantPATH: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shell.GenerateExports(tt.jdkPath)

			if tt.wantJAVA && !contains(got, "JAVA_HOME") {
				t.Error("GenerateExports() should contain JAVA_HOME")
			}
			if tt.wantPATH && !contains(got, "PATH=") {
				t.Error("GenerateExports() should contain PATH")
			}
		})
	}
}

func TestGenerateExportsNoInjection(t *testing.T) {
	malicious := "17; rm -rf /"
	got := shell.GenerateExports(malicious)

	if !contains(got, `"`) {
		t.Error("GenerateExports() should quote the path")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
