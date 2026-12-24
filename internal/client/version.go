package client

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Version is a RouterOS release number. Pre-releases count as the release they
// lead to, because renames land in the first beta or rc of a branch.
type Version struct {
	Major, Minor, Patch int
}

var versionRe = regexp.MustCompile(`^\s*v?(\d+)\.(\d+)(?:\.(\d+))?`)

func ParseVersion(s string) (Version, bool) {
	m := versionRe.FindStringSubmatch(s)
	if m == nil {
		return Version{}, false
	}
	parts := [3]int{}
	for i, p := range m[1:] {
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return Version{}, false
		}
		parts[i] = n
	}
	return Version{parts[0], parts[1], parts[2]}, true
}

func (v Version) Compare(o Version) int {
	for _, d := range [3]int{v.Major - o.Major, v.Minor - o.Minor, v.Patch - o.Patch} {
		if d < 0 {
			return -1
		}
		if d > 0 {
			return 1
		}
	}
	return 0
}

// versionMatches evaluates a range such as ">=7.24" or ">=7.10 <7.20". An empty
// range matches everything; an unreadable device version matches only that.
func versionMatches(constraint, device string) (bool, error) {
	terms := strings.Fields(constraint)
	if len(terms) == 0 {
		return true, nil
	}
	have, known := ParseVersion(device)
	for _, t := range terms {
		op := strings.TrimRight(t, "0123456789.")
		want, ok := ParseVersion(strings.TrimPrefix(t, op))
		if !ok {
			return false, fmt.Errorf("bad version constraint %q", constraint)
		}
		cmp := have.Compare(want)
		var hit bool
		switch op {
		case ">=":
			hit = cmp >= 0
		case "<":
			hit = cmp < 0
		default:
			return false, fmt.Errorf("bad operator in version constraint %q", constraint)
		}
		if !known || !hit {
			return false, nil
		}
	}
	return true, nil
}
