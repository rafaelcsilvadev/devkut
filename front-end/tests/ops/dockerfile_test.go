package ops_test

import (
	"strings"
	"testing"
)

const dockerfilePath = "front-end/Dockerfile"

func TestDockerfile_TemplGenerateRunsBeforeBuild(t *testing.T) {
	df := readRepoFile(t, dockerfilePath)
	gen := strings.Index(df, "go tool templ generate")
	build := strings.Index(df, "go build")
	if gen < 0 {
		t.Fatal("Dockerfile does not run `go tool templ generate`")
	}
	if build < 0 {
		t.Fatal("Dockerfile does not run `go build`")
	}
	if gen > build {
		t.Errorf("templ generate (offset %d) must come before go build (offset %d)", gen, build)
	}
}

func TestDockerfile_BuildsWebCommand(t *testing.T) {
	df := readRepoFile(t, dockerfilePath)
	if !strings.Contains(df, "./src/cmd/web") {
		t.Error("Dockerfile does not build ./src/cmd/web")
	}
}

func TestDockerfile_RuntimeIsNonRoot(t *testing.T) {
	df := readRepoFile(t, dockerfilePath)
	if !strings.Contains(df, "FROM gcr.io/distroless/static-debian12:nonroot") {
		t.Error("runtime image is not distroless static nonroot")
	}
}

// disallowedUserLines returns every USER instruction that does not name
// nonroot or 65532 (an optional :group is allowed).
func disallowedUserLines(df string) []string {
	var bad []string
	for _, line := range strings.Split(df, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || !strings.EqualFold(fields[0], "USER") {
			continue
		}
		user, _, _ := strings.Cut(fields[1], ":")
		if user != "nonroot" && user != "65532" {
			bad = append(bad, line)
		}
	}
	return bad
}

func TestDockerfile_EveryUserInstructionIsNonRoot(t *testing.T) {
	for _, line := range disallowedUserLines(readRepoFile(t, dockerfilePath)) {
		t.Errorf("Dockerfile has a USER that is not nonroot/65532: %q", line)
	}
}

func TestDisallowedUserLines_AllowlistCatchesEverySpelling(t *testing.T) {
	cases := []struct {
		line string
		bad  bool
	}{
		{"USER root", true},
		{"USER root:root", true},
		{"USER 0", true},
		{"USER 0:0", true},
		{"USER 0:65532", true},
		{"USER 1000", true},
		{"user ROOT", true},
		{"USER nonroot", false},
		{"USER nonroot:nonroot", false},
		{"USER 65532", false},
		{"USER 65532:65532", false},
		{"RUN echo USER root", false},
	}
	for _, c := range cases {
		got := len(disallowedUserLines(c.line)) > 0
		if got != c.bad {
			t.Errorf("%q: flagged=%v, want %v", c.line, got, c.bad)
		}
	}
}

func TestDockerfile_ExposesPort3000(t *testing.T) {
	df := readRepoFile(t, dockerfilePath)
	if !strings.Contains(df, "EXPOSE 3000") {
		t.Error("Dockerfile does not EXPOSE 3000")
	}
}

func TestDockerignore_ListsBuildNoise(t *testing.T) {
	lines := strings.Split(readRepoFile(t, "front-end/.dockerignore"), "\n")
	for _, want := range []string{"bin/", ".specs/", "*_templ.go"} {
		found := false
		for _, l := range lines {
			if strings.TrimSpace(l) == want {
				found = true
			}
		}
		if !found {
			t.Errorf(".dockerignore does not list %q", want)
		}
	}
}
