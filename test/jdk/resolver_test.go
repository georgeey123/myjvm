package jdk_test

import (
	"testing"

	"github.com/georgeey123/myjvm/internal/jdk"
	"github.com/georgeey123/myjvm/internal/version"
)

func TestResolve(t *testing.T) {
	jdk17 := jdk.JDK{Path: "/jdk17", Version: version.Version{Major: 17, Minor: 0, Patch: 8, Raw: "17.0.8"}}
	jdk21 := jdk.JDK{Path: "/jdk21", Version: version.Version{Major: 21, Minor: 0, Patch: 2, Raw: "21.0.2"}}
	jdk11 := jdk.JDK{Path: "/jdk11", Version: version.Version{Major: 11, Minor: 0, Patch: 0, Raw: "11"}}

	jdks := []jdk.JDK{jdk17, jdk21, jdk11}

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "exact match 17.0.8",
			input:   "17.0.8",
			want:    "/jdk17",
			wantErr: false,
		},
		{
			name:    "major match 17",
			input:   "17",
			want:    "/jdk17",
			wantErr: false,
		},
		{
			name:    "major match 21",
			input:   "21",
			want:    "/jdk21",
			wantErr: false,
		},
		{
			name:    "minor match 17.0",
			input:   "17.0",
			want:    "/jdk17",
			wantErr: false,
		},
		{
			name:    "not found",
			input:   "8",
			want:    "",
			wantErr: true,
		},
		{
			name:    "invalid",
			input:   "abc",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := jdk.Resolve(jdks, tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Resolve() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if got.Path != tt.want {
				t.Errorf("Resolve() = %q, want %q", got.Path, tt.want)
			}
		})
	}
}

func TestResolveHighestPatch(t *testing.T) {
	jdk17u7 := jdk.JDK{Path: "/jdk17u7", Version: version.Version{Major: 17, Minor: 0, Patch: 7, Raw: "17.0.7"}}
	jdk17u8 := jdk.JDK{Path: "/jdk17u8", Version: version.Version{Major: 17, Minor: 0, Patch: 8, Raw: "17.0.8"}}

	jdks := []jdk.JDK{jdk17u7, jdk17u8}

	got, err := jdk.Resolve(jdks, "17")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if got.Path != "/jdk17u8" {
		t.Errorf("Resolve() = %q, want highest patch /jdk17u8", got.Path)
	}
}

func TestResolveHighestAcrossMinor(t *testing.T) {
	a := jdk.JDK{Path: "/a", Version: version.Version{Major: 17, Minor: 0, Patch: 8}}
	b := jdk.JDK{Path: "/b", Version: version.Version{Major: 17, Minor: 1, Patch: 2}}
	c := jdk.JDK{Path: "/c", Version: version.Version{Major: 17, Minor: 0, Patch: 0}}
	got, err := jdk.Resolve([]jdk.JDK{a, b, c}, "17")
	if err != nil || got.Path != "/b" {
		t.Fatalf("Resolve(17) = %v, %v; want /b (17.1.2)", got, err)
	}
	got, err = jdk.Resolve([]jdk.JDK{a, b, c}, "17.0")
	if err != nil || got.Path != "/a" {
		t.Fatalf("Resolve(17.0) = %v, %v; want /a (17.0.8)", got, err)
	}
}

func TestParseJavaVersion(t *testing.T) {
	tests := []struct {
		in                  string
		major, minor, patch int
	}{
		{"1.8.0_392", 8, 0, 392},
		{"17.0.8", 17, 0, 8},
		{"21", 21, 0, 0},
		{"22-ea", 22, 0, 0},
		{"17.0.8+7", 17, 0, 8},
	}
	for _, tt := range tests {
		v, err := jdk.ParseJavaVersion(tt.in)
		if err != nil {
			t.Fatalf("ParseJavaVersion(%q): %v", tt.in, err)
		}
		if v.Major != tt.major || v.Minor != tt.minor || v.Patch != tt.patch {
			t.Errorf("ParseJavaVersion(%q) = %d.%d.%d", tt.in, v.Major, v.Minor, v.Patch)
		}
	}
}
