package ops_test

import (
	"slices"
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

// stage is one build stage of a Dockerfile: its lowercase name (empty when it
// has no AS) and its instruction lines, FROM included.
type stage struct {
	name  string
	lines []string
}

func dockerStages(df string) []stage {
	var stages []stage
	for _, line := range instructionLines(df) {
		fields := strings.Fields(line)
		if strings.EqualFold(fields[0], "FROM") {
			s := stage{}
			for i, f := range fields {
				if strings.EqualFold(f, "AS") && i+1 < len(fields) {
					s.name = strings.ToLower(fields[i+1])
				}
			}
			stages = append(stages, s)
		}
		if len(stages) > 0 {
			stages[len(stages)-1].lines = append(stages[len(stages)-1].lines, line)
		}
	}
	return stages
}

// copiedStageCommands returns, in order, every RUN command of the stage that
// the last (runtime) stage copies from with COPY --from=<name>. Stages that
// never reach the runtime image contribute nothing.
func copiedStageCommands(df string) []string {
	stages := dockerStages(df)
	if len(stages) == 0 {
		return nil
	}
	var source string
	for _, line := range stages[len(stages)-1].lines {
		fields := strings.Fields(line)
		if !strings.EqualFold(fields[0], "COPY") {
			continue
		}
		for _, f := range fields[1:] {
			if name, ok := strings.CutPrefix(f, "--from="); ok {
				source = strings.ToLower(name)
			}
		}
	}
	var cmds []string
	for _, s := range stages[:len(stages)-1] {
		if s.name != "" && s.name == source {
			for _, line := range s.lines {
				cmds = append(cmds, runCommands(line)...)
			}
		}
	}
	return cmds
}

// isTemplGenerate reports whether the command starts with `go tool templ generate`.
func isTemplGenerate(cmd string) bool {
	f := strings.Fields(cmd)
	return len(f) >= 4 && slices.Equal(f[:4], []string{"go", "tool", "templ", "generate"})
}

// isWebBuild reports whether the command is a `go build` (after optional
// VAR=value words) whose last field is the web package.
func isWebBuild(cmd string) bool {
	f := strings.Fields(cmd)
	for len(f) > 0 && strings.Contains(f[0], "=") {
		f = f[1:]
	}
	return len(f) >= 3 && f[0] == "go" && f[1] == "build" && f[len(f)-1] == "./src/cmd/web"
}

// buildSteps reports whether the copied stage runs templ generate, and whether
// it runs the web build after it (webAfterGen) or at all (anyWebBuild).
func buildSteps(df string) (gen, webAfterGen, anyWebBuild bool) {
	for _, cmd := range copiedStageCommands(df) {
		if isTemplGenerate(cmd) {
			gen = true
		}
		if isWebBuild(cmd) {
			anyWebBuild = true
			if gen {
				webAfterGen = true
			}
		}
	}
	return gen, webAfterGen, anyWebBuild
}

func TestDockerfile_TemplGenerateRunsBeforeBuild(t *testing.T) {
	gen, after, _ := buildSteps(readRepoFile(t, dockerfilePath))
	if !gen {
		t.Fatal("copied stage has no command starting with `go tool templ generate`")
	}
	if !after {
		t.Error("copied stage has no `go build ... ./src/cmd/web` after templ generate")
	}
}

func TestDockerfile_BuildsWebCommand(t *testing.T) {
	if _, _, anyBuild := buildSteps(readRepoFile(t, dockerfilePath)); !anyBuild {
		t.Error("copied stage does not build ./src/cmd/web")
	}
}

func TestBuildSteps_FindsCommandsInTheCopiedStageOnly(t *testing.T) {
	const runtime = "FROM " + runtimeImage + "\nCOPY --from=build /out/web /web\n"
	const gen = "RUN go tool templ generate\n"
	const web = "RUN CGO_ENABLED=0 go build -trimpath -o /out/web ./src/cmd/web\n"
	cases := []struct {
		name, df                string
		gen, afterGen, anyBuild bool
	}{
		{"real shape", "FROM golang AS build\n" + gen + web + runtime, true, true, true},
		{"chained with &&", "FROM golang AS build\nRUN go tool templ generate && go build -o /out/web ./src/cmd/web\n" + runtime, true, true, true},
		{"build before templ", "FROM golang AS build\n" + web + gen + runtime, true, false, true},
		{"H1 echo", "FROM golang AS build\nRUN echo go tool templ generate\n" + web + runtime, false, false, true},
		{"H2 shell comment", "FROM golang AS build\nRUN true # go tool templ generate\n" + web + runtime, false, false, true},
		{"H3 templ in unused stage", "FROM golang AS gen\n" + gen + "FROM golang AS build\n" + web + runtime, false, false, true},
		{"build in unused stage", "FROM golang AS other\n" + gen + web + "FROM golang AS build\nRUN true\n" + runtime, false, false, false},
		{"H4 api build, web after &&", "FROM golang AS build\n" + gen + "RUN go build -o /out/web ./src/cmd/api && echo ./src/cmd/web\n" + runtime, true, false, false},
		{"H5 api build, web after #", "FROM golang AS build\n" + gen + "RUN go build -o /out/web ./src/cmd/api # ./src/cmd/web\n" + runtime, true, false, false},
		{"web build of a sub package", "FROM golang AS build\n" + gen + "RUN go build ./src/cmd/web/sub\n" + runtime, true, false, false},
		{"no copy from", "FROM golang AS build\n" + gen + web + "FROM " + runtimeImage + "\n", false, false, false},
	}
	for _, c := range cases {
		gotGen, after, anyBuild := buildSteps(c.df)
		if gotGen != c.gen || after != c.afterGen || anyBuild != c.anyBuild {
			t.Errorf("%s: got gen=%v afterGen=%v anyBuild=%v, want %v %v %v", c.name, gotGen, after, anyBuild, c.gen, c.afterGen, c.anyBuild)
		}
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

// dockerignoreNegations returns every line that re-includes one of the given
// entries with a leading "!". A negation undoes the ignore it follows.
func dockerignoreNegations(text string, entries []string) []string {
	var bad []string
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(trimmed, "!")
		if !ok {
			continue
		}
		for _, e := range entries {
			if strings.TrimSpace(rest) == e {
				bad = append(bad, trimmed)
			}
		}
	}
	return bad
}

var dockerignoreEntries = []string{"bin/", ".specs/", "*_templ.go"}

func TestDockerignore_DoesNotNegateListedPaths(t *testing.T) {
	for _, line := range dockerignoreNegations(readRepoFile(t, "front-end/.dockerignore"), dockerignoreEntries) {
		t.Errorf(".dockerignore re-includes a listed path: %q", line)
	}
}

func TestDockerignoreNegations_FlagsOnlyNegatedListedEntries(t *testing.T) {
	cases := []struct {
		name, text string
		want       int
	}{
		{"clean", "bin/\n.specs/\n*_templ.go\n", 0},
		{"negated bin", "bin/\n.specs/\n*_templ.go\n!bin/\n", 1},
		{"negated templ", "bin/\n!*_templ.go\n", 1},
		{"negated specs with spaces", "  ! .specs/ \n", 1},
		{"all three", "!bin/\n!.specs/\n!*_templ.go\n", 3},
		{"negation of another path", "!keep.txt\n", 0},
		{"comment mentioning negation", "# !bin/\n", 0},
	}
	for _, c := range cases {
		if got := len(dockerignoreNegations(c.text, dockerignoreEntries)); got != c.want {
			t.Errorf("%s: %d negations, want %d", c.name, got, c.want)
		}
	}
}
