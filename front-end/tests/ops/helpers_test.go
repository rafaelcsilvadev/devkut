package ops_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// readRepoFile returns the content of a file addressed from the repository root.
func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	root := filepath.Join(filepath.Dir(here), "..", "..", "..")
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

// markdownSection returns the body of the "## <heading>" section, up to the
// next "## " heading. It fails the test when the heading is missing.
func markdownSection(t *testing.T, doc, heading string) string {
	t.Helper()
	marker := "## " + heading + "\n"
	start := strings.Index(doc, marker)
	if start < 0 {
		t.Fatalf("README.md has no %q section", "## "+heading)
	}
	body := doc[start+len(marker):]
	if end := strings.Index(body, "\n## "); end >= 0 {
		body = body[:end]
	}
	return body
}

// hasLine reports whether some line of the text equals want once surrounding
// whitespace is trimmed. It never matches by prefix or substring.
func hasLine(text, want string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == want {
			return true
		}
	}
	return false
}

// lineWithPrefix returns the first line whose trimmed text starts with prefix.
func lineWithPrefix(text, prefix string) (string, bool) {
	for _, line := range strings.Split(text, "\n") {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, prefix) {
			return t, true
		}
	}
	return "", false
}

// runCommands returns the commands of a RUN instruction: the shell comment
// (" #" onward) is dropped and the rest is split on "&&". Other instructions
// return nil.
func runCommands(line string) []string {
	line = strings.TrimSpace(line)
	fields := strings.Fields(line)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "RUN") {
		return nil
	}
	rest := " " + strings.TrimSpace(line[len(fields[0]):])
	if i := strings.Index(rest, " #"); i >= 0 {
		rest = rest[:i]
	}
	var out []string
	for _, c := range strings.Split(rest, "&&") {
		if c = strings.TrimSpace(c); c != "" {
			out = append(out, c)
		}
	}
	return out
}
