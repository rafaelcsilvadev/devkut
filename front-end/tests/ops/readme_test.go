package ops_test

import (
	"strings"
	"testing"
)

func TestReadme_DockerRunAndURLs(t *testing.T) {
	readme := markdownSection(t, readRepoFile(t, "README.md"), "Run with Docker")
	for _, want := range []string{"docker compose up --build", "http://localhost:3000", "http://localhost:8080"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md does not contain %q", want)
		}
	}
}

func TestReadme_LocalRunAndWebVariables(t *testing.T) {
	readme := readRepoFile(t, "README.md")
	for _, want := range []string{"make run", "go run ./src/cmd/api", "`PORT`", "`API_URL`", "`COOKIE_SECURE`"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md does not contain %q", want)
		}
	}
}

func TestReadme_TestCommandsForBothServices(t *testing.T) {
	readme := readRepoFile(t, "README.md")
	for _, want := range []string{"make check", "go test ./..."} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md does not contain %q", want)
		}
	}
}

func TestReadme_WarnsAboutTrustForwardedForAndPublishedPort(t *testing.T) {
	readme := readRepoFile(t, "README.md")
	var warning string
	for _, line := range strings.Split(readme, "\n") {
		if strings.Contains(line, "TRUST_FORWARDED_FOR") && strings.Contains(line, "published") {
			warning = line
		}
	}
	if warning == "" {
		t.Fatal("README.md has no line naming TRUST_FORWARDED_FOR and the published api port")
	}
	for _, want := range []string{"`api`", "directly"} {
		if !strings.Contains(warning, want) {
			t.Errorf("warning line does not contain %q: %s", want, warning)
		}
	}
}
