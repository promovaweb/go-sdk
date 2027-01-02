package updater

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidSemver is returned when a version string cannot be parsed as SemVer.
var ErrInvalidSemver = errors.New("updater: invalid semver")

// Semver represents a parsed Semantic Version 2.0.0 string.
type Semver struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
}

// ParseSemver parses a version string such as "1.2.3", "v1.2.3", or
// "v1.2.3-beta.1+build.42".
func ParseSemver(raw string) (Semver, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return Semver{}, fmt.Errorf("%w: empty version", ErrInvalidSemver)
	}
	if s[0] == 'v' || s[0] == 'V' {
		s = s[1:]
	}

	var build string
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		build = s[idx+1:]
		s = s[:idx]
		if build == "" {
			return Semver{}, fmt.Errorf("%w: empty build metadata in %q", ErrInvalidSemver, raw)
		}
	}

	var pre string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
		if pre == "" {
			return Semver{}, fmt.Errorf("%w: empty prerelease in %q", ErrInvalidSemver, raw)
		}
	}

	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Semver{}, fmt.Errorf("%w: expected MAJOR.MINOR.PATCH in %q", ErrInvalidSemver, raw)
	}

	major, err := parseNonNegInt(parts[0])
	if err != nil {
		return Semver{}, fmt.Errorf("%w: invalid major in %q", ErrInvalidSemver, raw)
	}
	minor, err := parseNonNegInt(parts[1])
	if err != nil {
		return Semver{}, fmt.Errorf("%w: invalid minor in %q", ErrInvalidSemver, raw)
	}
	patch, err := parseNonNegInt(parts[2])
	if err != nil {
		return Semver{}, fmt.Errorf("%w: invalid patch in %q", ErrInvalidSemver, raw)
	}

	return Semver{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: pre,
		Build:      build,
	}, nil
}

func parseNonNegInt(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, errors.New("non-digit")
		}
	}
	return strconv.Atoi(s)
}

// Compare returns -1 if v < other, 0 if v == other, and +1 if v > other
// following SemVer 2.0.0 precedence rules (build metadata is ignored).
func (v Semver) Compare(other Semver) int {
	if v.Major != other.Major {
		return cmpInt(v.Major, other.Major)
	}
	if v.Minor != other.Minor {
		return cmpInt(v.Minor, other.Minor)
	}
	if v.Patch != other.Patch {
		return cmpInt(v.Patch, other.Patch)
	}
	return comparePrerelease(v.Prerelease, other.Prerelease)
}

// CompareSemver parses both version strings and returns -1 if a < b, 0 if
// a == b, or +1 if a > b.
func CompareSemver(a, b string) (int, error) {
	va, err := ParseSemver(a)
	if err != nil {
		return 0, err
	}
	vb, err := ParseSemver(b)
	if err != nil {
		return 0, err
	}
	return va.Compare(vb), nil
}

func comparePrerelease(a, b string) int {
	if a == b {
		return 0
	}
	// A version without prerelease has higher precedence than one with it.
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}

	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	minLen := len(pa)
	if len(pb) < minLen {
		minLen = len(pb)
	}

	for i := 0; i < minLen; i++ {
		if pa[i] == pb[i] {
			continue
		}
		na, aNum := parseUint64(pa[i])
		nb, bNum := parseUint64(pb[i])
		switch {
		case aNum && bNum:
			if na < nb {
				return -1
			}
			return 1
		case aNum && !bNum:
			return -1
		case !aNum && bNum:
			return 1
		default:
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}

	return cmpInt(len(pa), len(pb))
}

func parseUint64(s string) (uint64, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
