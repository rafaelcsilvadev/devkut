package ops_test

import (
	"slices"
	"testing"
)

func TestHasLine_MatchesWholeLinesOnly(t *testing.T) {
	cases := []struct {
		text, want string
		ok         bool
	}{
		{"    build: ./front-end", "build: ./front-end", true},
		{"build: ./front-end-old", "build: ./front-end", false},
		{"build: ./front-end # note", "build: ./front-end", false},
		{"  - api", "- api", true},
		{"  - api2", "- api", false},
		{"API_URL: http://api:8080", "API_URL: http://api:8080", true},
		{"API_URL: http://api:80801", "API_URL: http://api:8080", false},
		{"use ./back-end\nuse ./front-end", "use ./front-end", true},
		{"use ./back-end-x", "use ./back-end", false},
	}
	for _, c := range cases {
		if got := hasLine(c.text, c.want); got != c.ok {
			t.Errorf("hasLine(%q, %q) = %v, want %v", c.text, c.want, got, c.ok)
		}
	}
}

func TestRunCommands_StripsCommentAndSplitsOnAnd(t *testing.T) {
	cases := []struct {
		line string
		want []string
	}{
		{"RUN go mod download", []string{"go mod download"}},
		{"RUN a && b  &&  c", []string{"a", "b", "c"}},
		{"RUN true # go tool templ generate", []string{"true"}},
		{"RUN go build ./x && echo ok # ./y", []string{"go build ./x", "echo ok"}},
		{"RUN # only a comment", nil},
		{"run go build ./x", []string{"go build ./x"}},
		{"COPY a b", nil},
		{"# RUN go build ./x", nil},
		{"", nil},
	}
	for _, c := range cases {
		if got := runCommands(c.line); !slices.Equal(got, c.want) {
			t.Errorf("runCommands(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

func TestServiceLines_EndsAtAnyUnindentedLine(t *testing.T) {
	cases := []struct {
		name, text string
		want       []string
		ok         bool
	}{
		{"last service", "services:\n  web:\n    a: 1\n    b: 2\n", []string{"    a: 1", "    b: 2", ""}, true},
		{"next service ends it", "services:\n  web:\n    a: 1\n  api:\n    b: 2\n", []string{"    a: 1"}, true},
		{"top-level key ends it", "services:\n  web:\n    a: 1\nx-notes:\n  - \"3000:3000\"\n", []string{"    a: 1"}, true},
		{"other service is not web", "services:\n  api:\n    b: 2\n", nil, false},
		{"similar name is not web", "services:\n  web2:\n    b: 2\n", nil, false},
	}
	for _, c := range cases {
		got, ok := serviceLines(c.text, "web")
		if ok != c.ok || !slices.Equal(got, c.want) {
			t.Errorf("%s: serviceLines = %q, %v; want %q, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

func TestChildLines_ReturnsOnlyDirectChildrenOfKey(t *testing.T) {
	cases := []struct {
		name  string
		block []string
		key   string
		want  []string
	}{
		{"list items", []string{"    ports:", "      - \"3000:3000\"", "    build: x"}, "ports", []string{"- \"3000:3000\""}},
		{"stops at next sibling", []string{"    environment:", "      A: 1", "    labels:", "      B: 2"}, "environment", []string{"A: 1"}},
		{"renamed key is not found", []string{"    labels:", "      A: 1"}, "environment", nil},
		{"inline value is not a block", []string{"    depends_on: [api]"}, "depends_on", nil},
		{"block scalar content is skipped", []string{"    environment:", "      API_URL: http://localhost:8080", "      NOTES: |", "        API_URL: http://api:8080"}, "environment", []string{"API_URL: http://localhost:8080", "NOTES: |"}},
		{"comments and blanks are skipped", []string{"    environment:", "      # note", "", "      A: 1"}, "environment", []string{"A: 1"}},
		{"nested key of another block is not a child", []string{"    depends_on:", "      postgres:", "        ports:", "          - x"}, "ports", nil},
		{"key text inside a value is not a key", []string{"    labels:", "      ports:", "        - \"3000:3000\""}, "ports", nil},
	}
	for _, c := range cases {
		if got := childLines(c.block, c.key); !slices.Equal(got, c.want) {
			t.Errorf("%s: childLines(%q) = %q, want %q", c.name, c.key, got, c.want)
		}
	}
}

func TestStripHTMLComments_RemovesEverySpanAcrossLines(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"no comment", "a\nb", "a\nb"},
		{"one line", "a <!-- x --> b", "a  b"},
		{"multi line", "a\n<!--\nx\ny\n-->\nb", "a\n\nb"},
		{"two spans", "<!-- 1 -->a<!--\n2\n-->b", "ab"},
		{"unclosed span drops the rest", "a\n<!-- x\nb", "a\n"},
		{"dashes without opener stay", "a --> b", "a --> b"},
	}
	for _, c := range cases {
		if got := stripHTMLComments(c.in); got != c.want {
			t.Errorf("%s: stripHTMLComments(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}
