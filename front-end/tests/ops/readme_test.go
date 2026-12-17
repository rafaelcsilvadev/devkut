package ops_test

import (
	"strings"
	"testing"
)

func TestReadme_DockerRunAndURLs(t *testing.T) {
	section := markdownSection(t, readReadme(t), "Run with Docker")
	for _, want := range []string{"docker compose up --build", "- Web: http://localhost:3000", "- API: http://localhost:8080"} {
		if !hasLine(section, want) {
			t.Errorf("README.md section Run with Docker has no line %q", want)
		}
	}
}

func TestReadme_LocalRunAndWebVariables(t *testing.T) {
	section := markdownSection(t, readReadme(t), "Run locally")
	if !hasLine(section, "make run") {
		t.Error("README.md section Run locally has no line `make run`")
	}
	if line, ok := lineWithPrefix(section, "DATABASE_URL="); !ok || !strings.HasSuffix(line, " go run ./src/cmd/api") {
		t.Error("README.md section Run locally has no API command ending in `go run ./src/cmd/api`")
	}
	for _, name := range []string{"PORT", "API_URL", "COOKIE_SECURE"} {
		if _, ok := lineWithPrefix(section, "| `"+name+"` |"); !ok {
			t.Errorf("README.md section Run locally has no table row for `%s`", name)
		}
	}
}

func TestReadme_TestCommandsForBothServices(t *testing.T) {
	section := markdownSection(t, readReadme(t), "Tests")
	for prefix, command := range map[string]string{"- Web:": "`make check`", "- API:": "`go test ./...`"} {
		line, ok := lineWithPrefix(section, prefix)
		if !ok || !strings.Contains(line, command) {
			t.Errorf("README.md section Tests: line %q does not contain %s", prefix, command)
		}
	}
}

func TestReadme_WarnsAboutTrustForwardedForAndPublishedPort(t *testing.T) {
	readme := readReadme(t)
	var warning string
	for _, line := range strings.Split(readme, "\n") {
		if strings.Contains(line, "TRUST_FORWARDED_FOR") && strings.Contains(line, "published") {
			warning = line
		}
	}
	if warning == "" {
		t.Fatal("README.md has no line naming TRUST_FORWARDED_FOR and the published api port")
	}
	for _, want := range []string{
		"`api`",
		"directly",
		"safe only when clients cannot reach the API directly",
		"is published for local use only",
	} {
		if !strings.Contains(warning, want) {
			t.Errorf("warning line does not contain %q: %s", want, warning)
		}
	}
}
