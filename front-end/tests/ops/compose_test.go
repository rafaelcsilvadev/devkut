package ops_test

import (
	"strings"
	"testing"
)

const composePath = "docker-compose.yml"

// serviceBlock returns the lines of one top-level service of the compose file.
func serviceBlock(t *testing.T, name string) string {
	t.Helper()
	lines := strings.Split(readRepoFile(t, composePath), "\n")
	header := "  " + name + ":"
	var block []string
	in := false
	for _, l := range lines {
		isServiceHeader := strings.HasPrefix(l, "  ") && !strings.HasPrefix(l, "   ") && strings.HasSuffix(strings.TrimRight(l, " "), ":")
		if isServiceHeader {
			in = strings.TrimRight(l, " ") == header
			continue
		}
		if in {
			block = append(block, l)
		}
	}
	if len(block) == 0 {
		t.Fatalf("compose file has no %q service", name)
	}
	return strings.Join(block, "\n")
}

func TestCompose_WebBuildsFrontEndAndPublishes3000(t *testing.T) {
	web := serviceBlock(t, "web")
	if !strings.Contains(web, "build: ./front-end") {
		t.Error("web service does not set `build: ./front-end`")
	}
	if !strings.Contains(web, `"3000:3000"`) {
		t.Error("web service does not publish \"3000:3000\"")
	}
}

func TestCompose_WebEnvironment(t *testing.T) {
	web := serviceBlock(t, "web")
	for _, want := range []string{
		"API_URL: http://api:8080",
		`PORT: "3000"`,
		`COOKIE_SECURE: "false"`,
	} {
		if !strings.Contains(web, want) {
			t.Errorf("web service does not set %s", want)
		}
	}
}

func TestCompose_WebDependsOnApiWithoutCondition(t *testing.T) {
	web := serviceBlock(t, "web")
	if !strings.Contains(web, "depends_on:") || !strings.Contains(web, "- api") {
		t.Error("web service does not declare `depends_on` for api")
	}
	if strings.Contains(web, "condition") {
		t.Error("web depends_on must not carry a condition")
	}
}

func TestCompose_ApiTrustsForwardedFor(t *testing.T) {
	api := serviceBlock(t, "api")
	if !strings.Contains(api, `TRUST_FORWARDED_FOR: "true"`) {
		t.Error(`api service does not set TRUST_FORWARDED_FOR: "true"`)
	}
}
