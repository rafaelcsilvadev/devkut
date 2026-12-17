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
