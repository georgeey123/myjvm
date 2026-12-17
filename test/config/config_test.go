package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/georgeey123/myjvm/internal/config"
)

func TestNormalizeAndDeduplicate(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "empty",
			input: []string{},
			want:  []string{},
		},
		{
			name:  "single",
			input: []string{"/usr/lib/jvm"},
			want:  []string{"/usr/lib/jvm"},
		},
		{
			name:  "duplicates",
			input: []string{"/a", "/b", "/a", "/c", "/b"},
			want:  []string{"/a", "/b", "/c"},
		},
		{
			name:  "with trailing slash",
			input: []string{"/a/", "/b/"},
			want:  []string{"/a", "/b"},
		},
		{
			name:  "real paths",
			input: []string{"/Library/Java/JavaVirtualMachines/jdk-17.jdk", "/Library/Java/JavaVirtualMachines/jdk-21.jdk"},
			want:  []string{"/Library/Java/JavaVirtualMachines/jdk-17.jdk", "/Library/Java/JavaVirtualMachines/jdk-21.jdk"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := config.NormalizeAndDeduplicate(tt.input)
			if len(got) != len(tt.want) {
				t.Errorf("NormalizeAndDeduplicate() len = %d, want %d", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("NormalizeAndDeduplicate()[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestDefaultCommonRoots(t *testing.T) {
	roots := config.DefaultCommonRoots()
	if len(roots) == 0 {
		t.Error("DefaultCommonRoots() should not be empty")
	}
	for _, r := range roots {
		if r == "" {
			t.Error("DefaultCommonRoots() should not contain empty paths")
		}
	}
}

func TestLoadNotExists(t *testing.T) {
	origHome := os.Getenv("HOME")
	defer os.Setenv("HOME", origHome)

	tmpDir := t.TempDir()
	os.Setenv("HOME", tmpDir)

	cfg, err := config.Load()
	if err != nil {
		t.Errorf("Load() error = %v", err)
	}
	if cfg == nil {
		t.Error("Load() should return empty config, not nil")
	}
}

func TestSaveAndLoad(t *testing.T) {
	origHome := os.Getenv("HOME")
	defer os.Setenv("HOME", origHome)

	tmpDir := t.TempDir()
	os.Setenv("HOME", tmpDir)

	cfg := &config.Config{
		JDKRoots:            []string{"/a", "/b"},
		CommonRoots:         []string{"/usr/lib/jvm"},
		DetectedFromCurrent: "/a",
		DefaultVersion:      "17",
	}

	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(loaded.JDKRoots) != len(cfg.JDKRoots) {
		t.Errorf("JDKRoots len = %d, want %d", len(loaded.JDKRoots), len(cfg.JDKRoots))
	}
	if loaded.DefaultVersion != cfg.DefaultVersion {
		t.Errorf("DefaultVersion = %q, want %q", loaded.DefaultVersion, cfg.DefaultVersion)
	}
}

func TestConfigPath(t *testing.T) {
	origHome := os.Getenv("HOME")
	defer os.Setenv("HOME", origHome)

	tmpDir := t.TempDir()
	os.Setenv("HOME", tmpDir)

	want := filepath.Join(tmpDir, ".myjvm", "config.json")
	got := config.ConfigPath()

	if got != want {
		t.Errorf("ConfigPath() = %q, want %q", got, want)
	}
}

func TestNormalizeExpandsHome(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	got := config.NormalizeAndDeduplicate([]string{"~/jdks", "$HOME/jdks/", "${HOME}/other", "~"})
	want := []string{filepath.Join(tmp, "jdks"), filepath.Join(tmp, "other"), tmp}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestDefaultCommonRootsAreAbsolute(t *testing.T) {
	for _, r := range config.DefaultCommonRoots() {
		if !filepath.IsAbs(r) {
			t.Errorf("default root %q is not absolute (~ not expanded?)", r)
		}
	}
}
