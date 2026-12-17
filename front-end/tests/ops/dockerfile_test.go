package ops_test

import (
	"strings"
	"testing"
)

const dockerfilePath = "front-end/Dockerfile"

// instructionLines returns the Dockerfile lines that are not blank or comments.
func instructionLines(df string) []string {
	var out []string
	for _, line := range strings.Split(df, "\n") {
		if t := strings.TrimSpace(line); t != "" && !strings.HasPrefix(t, "#") {
			out = append(out, t)
		}
	}
	return out
}

func TestDockerfile_TemplGenerateRunsBeforeBuild(t *testing.T) {
	gen, build := -1, -1
	for i, line := range instructionLines(readRepoFile(t, dockerfilePath)) {
		if !strings.HasPrefix(line, "RUN ") {
			continue
		}
		if gen < 0 && strings.Contains(line, "go tool templ generate") {
			gen = i
		}
		if build < 0 && strings.Contains(line, "go build") {
			build = i
		}
	}
	if gen < 0 {
		t.Fatal("Dockerfile has no RUN line with `go tool templ generate`")
	}
	if build < 0 {
		t.Fatal("Dockerfile has no RUN line with `go build`")
	}
	if gen > build {
		t.Errorf("templ generate (line %d) must come before go build (line %d)", gen, build)
	}
}

func TestDockerfile_BuildsWebCommand(t *testing.T) {
	df := readRepoFile(t, dockerfilePath)
	if !hasInstruction(df, "RUN", "./src/cmd/web") {
		t.Error("Dockerfile does not build ./src/cmd/web")
	}
}

const runtimeImage = "gcr.io/distroless/static-debian12:nonroot"

// runtimeStage returns the last stage of a Dockerfile, starting at its last
// FROM line. Earlier stages do not ship, so runtime properties belong here.
func runtimeStage(df string) string {
	lines := strings.Split(df, "\n")
	last := 0
	for i, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 0 && strings.EqualFold(fields[0], "FROM") {
			last = i
		}
	}
	return strings.Join(lines[last:], "\n")
}

func TestDockerfile_RuntimeStageIsNonRootImage(t *testing.T) {
	stage := runtimeStage(readRepoFile(t, dockerfilePath))
	first := strings.SplitN(strings.TrimSpace(stage), "\n", 2)[0]
	if strings.TrimSpace(first) != "FROM "+runtimeImage {
		t.Errorf("last stage starts with %q, want FROM %s", first, runtimeImage)
	}
}

func TestRuntimeStage_AnchorsOnLastFrom(t *testing.T) {
	cases := []struct {
		name, df, wantFirst string
	}{
		{"distroless last", "FROM golang AS build\nRUN x\nFROM " + runtimeImage + "\nEXPOSE 3000\n", "FROM " + runtimeImage},
		{"extra alpine stage after", "FROM golang AS build\nFROM " + runtimeImage + "\nFROM alpine:3.20\nENTRYPOINT [\"/web\"]\n", "FROM alpine:3.20"},
		{"single stage", "FROM scratch\nEXPOSE 1\n", "FROM scratch"},
	}
	for _, c := range cases {
		first := strings.SplitN(strings.TrimSpace(runtimeStage(c.df)), "\n", 2)[0]
		if first != c.wantFirst {
			t.Errorf("%s: last stage starts with %q, want %q", c.name, first, c.wantFirst)
		}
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

// hasInstruction reports whether some line of the text is the given
// instruction carrying the given argument as one whole field.
func hasInstruction(text, instruction, arg string) bool {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], instruction) {
			continue
		}
		for _, f := range fields[1:] {
			if f == arg {
				return true
			}
		}
	}
	return false
}

func TestHasInstruction_MatchesWholeFieldsOnly(t *testing.T) {
	cases := []struct {
		text, instruction, arg string
		want                   bool
	}{
		{"EXPOSE 3000", "EXPOSE", "3000", true},
		{"EXPOSE 3000/tcp", "EXPOSE", "3000", false},
		{"EXPOSE 30000", "EXPOSE", "3000", false},
		{"EXPOSE 13000", "EXPOSE", "3000", false},
		{"EXPOSE 8080 3000", "EXPOSE", "3000", true},
		{"expose 3000", "EXPOSE", "3000", true},
		{"RUN echo EXPOSE 3000", "EXPOSE", "3000", false},
		{"RUN go build ./src/cmd/web", "RUN", "./src/cmd/web", true},
		{"RUN go build ./src/cmd/webx", "RUN", "./src/cmd/web", false},
		{"RUN go build ./src/cmd/web/sub", "RUN", "./src/cmd/web", false},
	}
	for _, c := range cases {
		if got := hasInstruction(c.text, c.instruction, c.arg); got != c.want {
			t.Errorf("hasInstruction(%q, %q, %q) = %v, want %v", c.text, c.instruction, c.arg, got, c.want)
		}
	}
}

func TestDockerfile_RuntimeStageExposesPort3000(t *testing.T) {
	stage := runtimeStage(readRepoFile(t, dockerfilePath))
	if !hasInstruction(stage, "EXPOSE", "3000") {
		t.Error("runtime stage does not EXPOSE 3000")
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
