package ops_test

import "testing"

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
