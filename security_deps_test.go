package main

import (
	"go/version"
	"os"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
)

// Minimum patched versions of dependencies with known vulnerabilities that the
// CLI reaches (govulncheck). Ported from toneclone/toneclone 339dc6b40 (#801)
// and raised to the current fixed releases. Lower a floor only if the advisory
// is withdrawn.
var minPatchedModules = map[string]string{
	"github.com/go-viper/mapstructure/v2": "v2.4.0",  // GO-2025-3787, GO-2025-3900
	"github.com/ulikunitz/xz":             "v0.5.15", // GO-2025-3922
	"golang.org/x/crypto":                 "v0.62.0", // GO-2026-5932 and earlier x/crypto advisories
	"golang.org/x/oauth2":                 "v0.27.0", // GO-2025-3488
	"golang.org/x/sys":                    "v0.44.0",
	"golang.org/x/text":                   "v0.41.0",
}

// Release builds use the go.mod toolchain (setup-go go-version-file), so it
// must include the latest net/http and encoding/json stdlib fixes
// (GO-2026-7038, GO-2026-7049, GO-2026-7051, GO-2026-7052).
const minToolchain = "go1.27.5"

func TestDependenciesMeetPatchedMinimums(t *testing.T) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("no build info in test binary")
	}
	linked := map[string]string{}
	for _, dep := range info.Deps {
		if dep.Replace != nil {
			dep = dep.Replace
		}
		linked[dep.Path] = dep.Version
	}

	for path, minVersion := range minPatchedModules {
		got, ok := linked[path]
		if !ok {
			// Not linked into the binary at all, so not reachable.
			continue
		}
		if compareSemver(got, minVersion) < 0 {
			t.Errorf("%s is %s, need at least %s", path, got, minVersion)
		}
	}
}

func TestGoModToolchainMeetsPatchedMinimum(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^toolchain\s+(\S+)`).FindSubmatch(data)
	if m == nil {
		t.Fatalf("go.mod has no toolchain directive; need at least %s", minToolchain)
	}
	if got := string(m[1]); version.Compare(got, minToolchain) < 0 {
		t.Errorf("go.mod toolchain is %s, need at least %s", got, minToolchain)
	}
}

// compareSemver compares vMAJOR.MINOR.PATCH versions, ignoring any
// pre-release or build suffix.
func compareSemver(a, b string) int {
	pa, pb := semverParts(a), semverParts(b)
	for i := range pa {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func semverParts(v string) [3]int {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	for i, p := range strings.SplitN(v, ".", 3) {
		out[i], _ = strconv.Atoi(p)
	}
	return out
}
