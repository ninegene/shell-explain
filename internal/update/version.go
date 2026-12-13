// Package update tells users that a newer explain release exists and how to
// install it the way they installed this one. It never downloads or replaces
// the binary: it only reads the public "latest release" redirect, at most once
// a day, and only when asked or from the interactive browser.
package update

import (
	"strconv"
	"strings"
)

// Version is a semantic version such as 1.2.3 or 1.2.3-rc.1 (build metadata is rejected).
type Version struct {
	Major, Minor, Patch int
	Pre                 string
}

// ParseVersion parses "1.2.3", "v1.2.3" and "1.2.3-rc.1". It returns false for
// anything else, including "dev", "0.1.0-dev+dirty" and partial versions.
func ParseVersion(s string) (Version, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if strings.Contains(s, "+") {
		return Version{}, false
	}
	core, pre, hasPre := strings.Cut(s, "-")
	if hasPre && pre == "" {
		return Version{}, false
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, false
	}
	var n [3]int
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 || p != strconv.Itoa(v) {
			return Version{}, false
		}
		n[i] = v
	}
	return Version{n[0], n[1], n[2], pre}, true
}

// Release reports whether v is a stable release (no prerelease part).
func (v Version) Release() bool { return v.Pre == "" }

// String returns the tag form, such as v1.2.3.
func (v Version) String() string {
	s := "v" + strconv.Itoa(v.Major) + "." + strconv.Itoa(v.Minor) + "." + strconv.Itoa(v.Patch)
	if v.Pre != "" {
		s += "-" + v.Pre
	}
	return s
}

// Compare returns -1, 0 or 1 as v is older than, equal to or newer than o.
func (v Version) Compare(o Version) int {
	for _, d := range []int{v.Major - o.Major, v.Minor - o.Minor, v.Patch - o.Patch} {
		if d != 0 {
			if d < 0 {
				return -1
			}
			return 1
		}
	}
	switch {
	case v.Pre == o.Pre:
		return 0
	case v.Pre == "": // a release is newer than its prereleases
		return 1
	case o.Pre == "":
		return -1
	}
	return comparePre(v.Pre, o.Pre)
}

// comparePre orders prerelease identifiers as semver does: numbers compare as
// numbers and sort before words, and a longer list wins when all else is equal.
func comparePre(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		an, aerr := strconv.Atoi(as[i])
		bn, berr := strconv.Atoi(bs[i])
		switch {
		case aerr == nil && berr == nil && an != bn:
			return sign(an - bn)
		case aerr == nil && berr != nil:
			return -1
		case aerr != nil && berr == nil:
			return 1
		case aerr != nil && berr != nil && as[i] != bs[i]:
			return sign(strings.Compare(as[i], bs[i]))
		}
	}
	return sign(len(as) - len(bs))
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// Result compares the running build with the newest published release.
type Result struct {
	// Current is the running version as stamped into the binary ("dev" for a local build).
	Current string `json:"current"`
	// Latest is the newest stable release tag, such as v0.3.0.
	Latest string `json:"latest"`
	// Available is true when Latest is newer than Current.
	Available bool `json:"update_available"`
	// Dev is true for a development, dirty or unparseable build, which is never told to upgrade.
	Dev bool `json:"development_build"`
}

// IsDev reports whether a version is not a clean release or prerelease:
// "dev", "0.1.0-dev", anything dirty, or anything unparseable.
func IsDev(current string) bool {
	cur, ok := ParseVersion(current)
	pre := strings.ToLower(cur.Pre)
	return !ok || strings.Contains(pre, "dev") || strings.Contains(pre, "dirty")
}

// Evaluate compares the running version with the latest release tag. A build
// whose version is not a clean semantic version (dev, 0.1.0-dev, dirty) is
// never told to upgrade. A stable build is only compared with stable
// releases; a prerelease build is compared with them too, so it moves to a
// newer stable release.
func Evaluate(current, latest string) Result {
	r := Result{Current: current, Latest: latest, Dev: IsDev(current)}
	if r.Dev {
		return r
	}
	cur, _ := ParseVersion(current)
	lat, ok := ParseVersion(latest)
	if !ok || !lat.Release() {
		return r
	}
	r.Available = lat.Compare(cur) > 0
	return r
}
