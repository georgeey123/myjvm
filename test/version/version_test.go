package config_test

import (
	"testing"

	"github.com/georgeey123/myjvm/internal/version"
)

func TestParse(t *testing.T) {
	tests := []struct {
		input     string
		wantMajor int
		wantMinor int
		wantPatch int
		wantRaw   string
		wantErr   bool
	}{
		{"17", 17, 0, 0, "17", false},
		{"17.0", 17, 0, 0, "17.0", false},
		{"17.0.8", 17, 0, 8, "17.0.8", false},
		{"21.0.2", 21, 0, 2, "21.0.2", false},
		{"11.0.1", 11, 0, 1, "11.0.1", false},
		{"1.8.0", 1, 8, 0, "1.8.0", false},
		{"", 0, 0, 0, "", true},
		{"abc", 0, 0, 0, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := version.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if got.Major != tt.wantMajor || got.Minor != tt.wantMinor || got.Patch != tt.wantPatch {
				t.Errorf("Parse(%q) = %d.%d.%d, want %d.%d.%d",
					tt.input, got.Major, got.Minor, got.Patch, tt.wantMajor, tt.wantMinor, tt.wantPatch)
			}
			if got.Raw != tt.wantRaw {
				t.Errorf("Parse(%q).Raw = %q, want %q", tt.input, got.Raw, tt.wantRaw)
			}
		})
	}
}

func TestVersion_String(t *testing.T) {
	tests := []struct {
		v    version.Version
		want string
	}{
		{version.Version{Major: 17, Minor: 0, Patch: 0, Raw: "17"}, "17"},
		{version.Version{Major: 17, Minor: 0, Patch: 8, Raw: "17.0.8"}, "17.0.8"},
		{version.Version{Major: 21, Minor: 0, Patch: 2, Raw: "21.0.2"}, "21.0.2"},
		{version.Version{Major: 1, Minor: 8, Patch: 0, Raw: "1.8.0"}, "1.8.0"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.v.String(); got != tt.want {
				t.Errorf("Version.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_Compare(t *testing.T) {
	tests := []struct {
		v     version.Version
		other version.Version
		want  int
	}{
		{version.Version{Major: 17, Minor: 0, Patch: 8}, version.Version{Major: 17, Minor: 0, Patch: 8}, 0},
		{version.Version{Major: 17, Minor: 0, Patch: 8}, version.Version{Major: 17, Minor: 0, Patch: 7}, 1},
		{version.Version{Major: 17, Minor: 0, Patch: 7}, version.Version{Major: 17, Minor: 0, Patch: 8}, -1},
		{version.Version{Major: 21, Minor: 0, Patch: 0}, version.Version{Major: 17, Minor: 0, Patch: 0}, 4},
		{version.Version{Major: 17, Minor: 0, Patch: 0}, version.Version{Major: 21, Minor: 0, Patch: 0}, -4},
		{version.Version{Major: 17, Minor: 0, Patch: 0}, version.Version{Major: 17, Minor: 1, Patch: 0}, -1},
		{version.Version{Major: 17, Minor: 2, Patch: 0}, version.Version{Major: 17, Minor: 1, Patch: 5}, 1},
	}

	for _, tt := range tests {
		name := tt.v.String() + "_vs_" + tt.other.String()
		t.Run(name, func(t *testing.T) {
			got := tt.v.Compare(tt.other)
			if got != tt.want {
				t.Errorf("Compare() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestVersion_Less(t *testing.T) {
	tests := []struct {
		v     version.Version
		other version.Version
		want  bool
	}{
		{version.Version{Major: 17, Minor: 0, Patch: 7}, version.Version{Major: 17, Minor: 0, Patch: 8}, true},
		{version.Version{Major: 17, Minor: 0, Patch: 8}, version.Version{Major: 17, Minor: 0, Patch: 8}, false},
		{version.Version{Major: 17, Minor: 0, Patch: 8}, version.Version{Major: 17, Minor: 0, Patch: 7}, false},
		{version.Version{Major: 11, Minor: 0, Patch: 0}, version.Version{Major: 17, Minor: 0, Patch: 0}, true},
		{version.Version{Major: 21, Minor: 0, Patch: 0}, version.Version{Major: 17, Minor: 0, Patch: 0}, false},
	}

	for _, tt := range tests {
		name := tt.v.String() + "_less_" + tt.other.String()
		t.Run(name, func(t *testing.T) {
			got := tt.v.Less(tt.other)
			if got != tt.want {
				t.Errorf("Less() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_Matches(t *testing.T) {
	v := version.Version{Major: 17, Minor: 0, Patch: 8, Raw: "17.0.8"}

	tests := []struct {
		input string
		want  bool
	}{
		{"17", true},
		{"17.0", true},
		{"17.0.8", true},
		{"17.0.7", false},
		{"8", false},
		{"21", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(v.Raw+"_matches_"+tt.input, func(t *testing.T) {
			got := v.Matches(tt.input)
			if got != tt.want {
				t.Errorf("Matches(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestVersion_MatchesRespectsPrecision(t *testing.T) {
	v := version.Version{Major: 17, Minor: 1, Patch: 2}
	if v.Matches("17.0") {
		t.Error(`17.1.2 should not match "17.0"`)
	}
	if !v.Matches("17.1") {
		t.Error(`17.1.2 should match "17.1"`)
	}
	if (version.Version{Major: 17, Minor: 0, Patch: 2}).Matches("17.0.0") {
		t.Error(`17.0.2 should not match "17.0.0"`)
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	for _, in := range []string{"17abc", "17.", ".17", "17..0", "-1", "+17"} {
		if _, err := version.Parse(in); err == nil {
			t.Errorf("Parse(%q) should fail", in)
		}
	}
}
