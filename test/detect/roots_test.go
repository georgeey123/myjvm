package detect_test

import (
	"testing"

	"github.com/georgeey123/myjvm/internal/detect"
)

func TestValidRoots(t *testing.T) {
	tests := []struct {
		name  string
		roots []string
	}{
		{
			name:  "nonexistent",
			roots: []string{"/nonexistent/path"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detect.ValidRoots(tt.roots)
			if got == nil {
				t.Error("ValidRoots() should not return nil")
			}
		})
	}
}

func TestRootContainsJDK(t *testing.T) {
	tests := []struct {
		name string
		root string
		want bool
	}{
		{
			name: "empty",
			root: "",
			want: false,
		},
		{
			name: "nonexistent",
			root: "/nonexistent/path",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detect.RootContainsJDK(tt.root)
			if got != tt.want {
				t.Errorf("RootContainsJDK(%q) = %v, want %v", tt.root, got, tt.want)
			}
		})
	}
}
