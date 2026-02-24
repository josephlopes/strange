package version

import (
	"testing"
)

func TestParseToolSpec(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    *ToolSpec
		wantErr bool
	}{
		{
			name:  "valid node version",
			input: "node@20.10.0",
			want:  &ToolSpec{Tool: "node", Version: "20.10.0"},
		},
		{
			name:  "valid python version",
			input: "python@3.12.1",
			want:  &ToolSpec{Tool: "python", Version: "3.12.1"},
		},
		{
			name:  "valid go version",
			input: "go@1.21.5",
			want:  &ToolSpec{Tool: "go", Version: "1.21.5"},
		},
		{
			name:  "version with v prefix",
			input: "node@v20.10.0",
			want:  &ToolSpec{Tool: "node", Version: "v20.10.0"},
		},
		{
			name:  "version with pre-release",
			input: "node@20.10.0-beta.1",
			want:  &ToolSpec{Tool: "node", Version: "20.10.0-beta.1"},
		},
		{
			name:  "with spaces",
			input: " node @ 20.10.0 ",
			want:  &ToolSpec{Tool: "node", Version: "20.10.0"},
		},
		{
			name:    "missing @",
			input:   "node20.10.0",
			wantErr: true,
		},
		{
			name:    "missing version",
			input:   "node@",
			wantErr: true,
		},
		{
			name:    "missing tool",
			input:   "@20.10.0",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:  "multiple @",
			input: "node@20@10",
			want:  &ToolSpec{Tool: "node", Version: "20@10"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseToolSpec(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseToolSpec() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Tool != tt.want.Tool {
					t.Errorf("ParseToolSpec() tool = %v, want %v", got.Tool, tt.want.Tool)
				}
				if got.Version != tt.want.Version {
					t.Errorf("ParseToolSpec() version = %v, want %v", got.Version, tt.want.Version)
				}
			}
		})
	}
}

func TestToolSpecString(t *testing.T) {
	spec := &ToolSpec{
		Tool:    "node",
		Version: "20.10.0",
	}
	want := "node@20.10.0"
	if got := spec.String(); got != want {
		t.Errorf("ToolSpec.String() = %v, want %v", got, want)
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    *Version
		wantErr bool
	}{
		{
			name:  "simple version",
			input: "1.2.3",
			want:  &Version{Major: 1, Minor: 2, Patch: 3},
		},
		{
			name:  "version with v prefix",
			input: "v1.2.3",
			want:  &Version{Major: 1, Minor: 2, Patch: 3},
		},
		{
			name:  "version with pre-release",
			input: "1.2.3-beta.1",
			want:  &Version{Major: 1, Minor: 2, Patch: 3, Pre: "beta.1"},
		},
		{
			name:  "version with build metadata",
			input: "1.2.3+20230101",
			want:  &Version{Major: 1, Minor: 2, Patch: 3, Build: "20230101"},
		},
		{
			name:  "version with pre-release and build",
			input: "1.2.3-beta.1+20230101",
			want:  &Version{Major: 1, Minor: 2, Patch: 3, Pre: "beta.1", Build: "20230101"},
		},
		{
			name:  "major only",
			input: "20",
			want:  &Version{Major: 20, Minor: 0, Patch: 0},
		},
		{
			name:  "major.minor only",
			input: "20.10",
			want:  &Version{Major: 20, Minor: 10, Patch: 0},
		},
		{
			name:    "invalid major",
			input:   "abc.2.3",
			wantErr: true,
		},
		{
			name:    "invalid minor",
			input:   "1.abc.3",
			wantErr: true,
		},
		{
			name:    "invalid patch",
			input:   "1.2.abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Major != tt.want.Major {
					t.Errorf("Parse() Major = %v, want %v", got.Major, tt.want.Major)
				}
				if got.Minor != tt.want.Minor {
					t.Errorf("Parse() Minor = %v, want %v", got.Minor, tt.want.Minor)
				}
				if got.Patch != tt.want.Patch {
					t.Errorf("Parse() Patch = %v, want %v", got.Patch, tt.want.Patch)
				}
				if got.Pre != tt.want.Pre {
					t.Errorf("Parse() Pre = %v, want %v", got.Pre, tt.want.Pre)
				}
				if got.Build != tt.want.Build {
					t.Errorf("Parse() Build = %v, want %v", got.Build, tt.want.Build)
				}
			}
		})
	}
}

func TestVersionString(t *testing.T) {
	tests := []struct {
		name    string
		version *Version
		want    string
	}{
		{
			name:    "simple version",
			version: &Version{Major: 1, Minor: 2, Patch: 3},
			want:    "1.2.3",
		},
		{
			name:    "with pre-release",
			version: &Version{Major: 1, Minor: 2, Patch: 3, Pre: "beta.1"},
			want:    "1.2.3-beta.1",
		},
		{
			name:    "with build",
			version: &Version{Major: 1, Minor: 2, Patch: 3, Build: "20230101"},
			want:    "1.2.3+20230101",
		},
		{
			name:    "with pre-release and build",
			version: &Version{Major: 1, Minor: 2, Patch: 3, Pre: "beta.1", Build: "20230101"},
			want:    "1.2.3-beta.1+20230101",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.version.String(); got != tt.want {
				t.Errorf("Version.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersionCompare(t *testing.T) {
	tests := []struct {
		name string
		v1   *Version
		v2   *Version
		want int
	}{
		{
			name: "equal versions",
			v1:   &Version{Major: 1, Minor: 2, Patch: 3},
			v2:   &Version{Major: 1, Minor: 2, Patch: 3},
			want: 0,
		},
		{
			name: "v1 > v2 by major",
			v1:   &Version{Major: 2, Minor: 0, Patch: 0},
			v2:   &Version{Major: 1, Minor: 9, Patch: 9},
			want: 1,
		},
		{
			name: "v1 < v2 by major",
			v1:   &Version{Major: 1, Minor: 9, Patch: 9},
			v2:   &Version{Major: 2, Minor: 0, Patch: 0},
			want: -1,
		},
		{
			name: "v1 > v2 by minor",
			v1:   &Version{Major: 1, Minor: 3, Patch: 0},
			v2:   &Version{Major: 1, Minor: 2, Patch: 9},
			want: 1,
		},
		{
			name: "v1 < v2 by minor",
			v1:   &Version{Major: 1, Minor: 2, Patch: 9},
			v2:   &Version{Major: 1, Minor: 3, Patch: 0},
			want: -1,
		},
		{
			name: "v1 > v2 by patch",
			v1:   &Version{Major: 1, Minor: 2, Patch: 4},
			v2:   &Version{Major: 1, Minor: 2, Patch: 3},
			want: 1,
		},
		{
			name: "v1 < v2 by patch",
			v1:   &Version{Major: 1, Minor: 2, Patch: 3},
			v2:   &Version{Major: 1, Minor: 2, Patch: 4},
			want: -1,
		},
		{
			name: "release > pre-release",
			v1:   &Version{Major: 1, Minor: 2, Patch: 3},
			v2:   &Version{Major: 1, Minor: 2, Patch: 3, Pre: "beta.1"},
			want: 1,
		},
		{
			name: "pre-release < release",
			v1:   &Version{Major: 1, Minor: 2, Patch: 3, Pre: "beta.1"},
			v2:   &Version{Major: 1, Minor: 2, Patch: 3},
			want: -1,
		},
		{
			name: "pre-release alpha < beta",
			v1:   &Version{Major: 1, Minor: 2, Patch: 3, Pre: "alpha"},
			v2:   &Version{Major: 1, Minor: 2, Patch: 3, Pre: "beta"},
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v1.Compare(tt.v2); got != tt.want {
				t.Errorf("Version.Compare() = %v, want %v", got, tt.want)
			}
		})
	}
}
