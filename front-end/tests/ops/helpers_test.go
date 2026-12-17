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

// readReadme returns the root README.md without its HTML comments, so hidden
// text never counts as content.
func readReadme(t *testing.T) string {
	t.Helper()
	return stripHTMLComments(readRepoFile(t, "README.md"))
}

// stripHTMLComments removes every "<!--" ... "-->" span, across lines. An
// unclosed span removes the rest of the text.
func stripHTMLComments(doc string) string {
	var out strings.Builder
	for {
		start := strings.Index(doc, "<!--")
		if start < 0 {
			out.WriteString(doc)
			return out.String()
		}
		out.WriteString(doc[:start])
		end := strings.Index(doc[start+len("<!--"):], "-->")
		if end < 0 {
			return out.String()
		}
		doc = doc[start+len("<!--")+end+len("-->"):]
	}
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

// indentOf returns the number of leading spaces of a line.
func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

// isContent reports whether a line carries YAML content: not blank, not a comment.
func isContent(line string) bool {
	t := strings.TrimSpace(line)
	return t != "" && !strings.HasPrefix(t, "#")
}

// serviceLines returns the lines under the "  <name>:" service header of a
// compose file. The block ends at the next line with no indent (another
// top-level key) or at the next service header. It reports false when the
// service is missing.
func serviceLines(text, name string) ([]string, bool) {
	var block []string
	in, found := false, false
	for _, l := range strings.Split(text, "\n") {
		if isContent(l) && indentOf(l) == 0 {
			in = false
			continue
		}
		if isContent(l) && indentOf(l) == 2 && strings.HasSuffix(strings.TrimRight(l, " "), ":") {
			in = strings.TrimSpace(l) == name+":"
			found = found || in
			continue
		}
		if in {
			block = append(block, l)
		}
	}
	return block, found
}

// childLines returns the trimmed lines exactly one indent level under a
// "<key>:" line that sits at the top level of block (the service's own keys).
// Deeper lines, comments and blanks are skipped; the scan stops at the next
// line that is not indented under the key. It returns nil when the key is
// missing or carries an inline value.
func childLines(block []string, key string) []string {
	keyIndent := -1
	for _, l := range block {
		if isContent(l) {
			keyIndent = indentOf(l)
			break
		}
	}
	for i, l := range block {
		if !isContent(l) || indentOf(l) != keyIndent || strings.TrimSpace(l) != key+":" {
			continue
		}
		var out []string
		childIndent := -1
		for _, c := range block[i+1:] {
			if !isContent(c) {
				continue
			}
			if indentOf(c) <= keyIndent {
				break
			}
			if childIndent < 0 {
				childIndent = indentOf(c)
			}
			if indentOf(c) == childIndent {
				out = append(out, strings.TrimSpace(c))
			}
		}
		return out
	}
	return nil
}
