package ops_test

import (
	"slices"
	"strings"
	"testing"
)

const composePath = "docker-compose.yml"

// serviceBlock returns the lines of one top-level service of the compose file.
func serviceBlock(t *testing.T, name string) []string {
	t.Helper()
	block, ok := serviceLines(readRepoFile(t, composePath), name)
	if !ok {
		t.Fatalf("compose file has no %q service", name)
	}
	return block
}

// wantChild fails unless want is a direct child line of key in the block.
func wantChild(t *testing.T, block []string, key, want string) {
	t.Helper()
	if !slices.Contains(childLines(block, key), want) {
		t.Errorf("%s does not hold %s as a direct child", key, want)
	}
}

func TestCompose_WebBuildsFrontEndAndPublishes3000(t *testing.T) {
	web := serviceBlock(t, "web")
	if !hasLine(strings.Join(web, "\n"), "build: ./front-end") {
		t.Error("web service does not set `build: ./front-end`")
	}
	wantChild(t, web, "ports", `- "3000:3000"`)
}

func TestCompose_WebEnvironment(t *testing.T) {
	web := serviceBlock(t, "web")
	for _, want := range []string{
		"API_URL: http://api:8080",
		`PORT: "3000"`,
		`COOKIE_SECURE: "false"`,
	} {
		wantChild(t, web, "environment", want)
	}
}

func TestCompose_WebDependsOnApiWithoutCondition(t *testing.T) {
	web := serviceBlock(t, "web")
	wantChild(t, web, "depends_on", "- api")
	if strings.Contains(strings.Join(web, "\n"), "condition") {
		t.Error("web depends_on must not carry a condition")
	}
}

func TestCompose_ApiTrustsForwardedFor(t *testing.T) {
	wantChild(t, serviceBlock(t, "api"), "environment", `TRUST_FORWARDED_FOR: "true"`)
}

func TestCompose_WebHasNoOverridesThatChangeHowItRuns(t *testing.T) {
	for _, line := range serviceBlock(t, "web") {
		trimmed := strings.TrimSpace(line)
		for _, key := range []string{"profiles:", "user:", "command:", "entrypoint:"} {
			if strings.HasPrefix(trimmed, key) {
				t.Errorf("web service must not set %s", key)
			}
		}
	}
}

func TestCompose_ApiPublishes8080(t *testing.T) {
	wantChild(t, serviceBlock(t, "api"), "ports", `- "8080:8080"`)
}
