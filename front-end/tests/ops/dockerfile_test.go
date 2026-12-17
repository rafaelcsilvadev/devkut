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
