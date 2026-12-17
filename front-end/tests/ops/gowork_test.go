package ops_test

import (
	"regexp"
	"strings"
	"testing"
)

var goDirective = regexp.MustCompile(`(?m)^go (\S+)\s*$`)

func goVersion(t *testing.T, path string) string {
	t.Helper()
	m := goDirective.FindStringSubmatch(readRepoFile(t, path))
	if m == nil {
		t.Fatalf("%s has no `go` directive", path)
	}
	return m[1]
}

func TestGoWork_GoVersionMatchesBothModules(t *testing.T) {
	work := goVersion(t, "go.work")
	for _, mod := range []string{"back-end/go.mod", "front-end/go.mod"} {
		if got := goVersion(t, mod); got != work {
			t.Errorf("go.work go version = %q, %s has %q", work, mod, got)
		}
	}
}

func TestGoWork_UsesBothModules(t *testing.T) {
	work := readRepoFile(t, "go.work")
	for _, want := range []string{"use ./back-end", "use ./front-end"} {
		if !strings.Contains(work, want) {
			t.Errorf("go.work does not contain %q", want)
		}
	}
}
