package version

import (
	"fmt"
	"strconv"
	"strings"
)

// Version represents a semantic version
type Version struct {
	Major int
	Minor int
	Patch int
	Pre   string
	Build string
}

// ToolSpec represents a tool specification (tool@version)
type ToolSpec struct {
	Tool    string
	Version string
}

// Parse parses a version string
func Parse(v string) (*Version, error) {
	v = strings.TrimPrefix(v, "v")

	// Split build metadata
	parts := strings.SplitN(v, "+", 2)
	v = parts[0]
	build := ""
	if len(parts) > 1 {
		build = parts[1]
	}

	// Split pre-release
	parts = strings.SplitN(v, "-", 2)
	v = parts[0]
	pre := ""
	if len(parts) > 1 {
		pre = parts[1]
	}

	// Parse version numbers
	nums := strings.Split(v, ".")
	if len(nums) < 1 {
		return nil, fmt.Errorf("invalid version: %s", v)
	}

	ver := &Version{
		Pre:   pre,
		Build: build,
	}

	if len(nums) >= 1 {
		major, err := strconv.Atoi(nums[0])
		if err != nil {
			return nil, fmt.Errorf("invalid major version: %s", nums[0])
		}
		ver.Major = major
	}

	if len(nums) >= 2 {
		minor, err := strconv.Atoi(nums[1])
		if err != nil {
			return nil, fmt.Errorf("invalid minor version: %s", nums[1])
		}
		ver.Minor = minor
	}

	if len(nums) >= 3 {
		patch, err := strconv.Atoi(nums[2])
		if err != nil {
			return nil, fmt.Errorf("invalid patch version: %s", nums[2])
		}
		ver.Patch = patch
	}

	return ver, nil
}

// String returns the string representation
func (v *Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		s += "-" + v.Pre
	}
	if v.Build != "" {
		s += "+" + v.Build
	}
	return s
}

// Compare compares two versions
// Returns -1 if v < other, 0 if v == other, 1 if v > other
func (v *Version) Compare(other *Version) int {
	if v.Major != other.Major {
		if v.Major < other.Major {
			return -1
		}
		return 1
	}

	if v.Minor != other.Minor {
		if v.Minor < other.Minor {
			return -1
		}
		return 1
	}

	if v.Patch != other.Patch {
		if v.Patch < other.Patch {
			return -1
		}
		return 1
	}

	// Pre-release versions have lower precedence
	if v.Pre == "" && other.Pre != "" {
		return 1
	}
	if v.Pre != "" && other.Pre == "" {
		return -1
	}
	if v.Pre != other.Pre {
		return strings.Compare(v.Pre, other.Pre)
	}

	return 0
}

// ParseToolSpec parses a tool@version string into a ToolSpec
// Examples: "node@20.10.0", "python@3.12.1", "go@1.21.5"
func ParseToolSpec(spec string) (*ToolSpec, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, fmt.Errorf("empty tool specification")
	}

	parts := strings.SplitN(spec, "@", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid format: expected tool@version, got %q", spec)
	}

	tool := strings.TrimSpace(parts[0])
	version := strings.TrimSpace(parts[1])

	if tool == "" {
		return nil, fmt.Errorf("tool name cannot be empty")
	}
	if version == "" {
		return nil, fmt.Errorf("version cannot be empty")
	}

	return &ToolSpec{
		Tool:    tool,
		Version: version,
	}, nil
}

// String returns the string representation of a ToolSpec
func (ts *ToolSpec) String() string {
	return fmt.Sprintf("%s@%s", ts.Tool, ts.Version)
}
