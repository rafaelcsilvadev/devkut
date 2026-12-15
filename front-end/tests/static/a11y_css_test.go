package static_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

type rule struct {
	selectors []string
	body      string
}

var rulePattern = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)

func parseRules(t *testing.T, path string) []rule {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(raw), "")
	var rules []rule
	for _, m := range rulePattern.FindAllStringSubmatch(css, -1) {
		var selectors []string
		for s := range strings.SplitSeq(m[1], ",") {
			selectors = append(selectors, strings.Join(strings.Fields(s), " "))
		}
		rules = append(rules, rule{selectors: selectors, body: m[2]})
	}
	return rules
}

func declarations(body string) map[string]string {
	out := map[string]string{}
	for d := range strings.SplitSeq(body, ";") {
		name, value, ok := strings.Cut(d, ":")
		if !ok {
			continue
		}
		out[strings.TrimSpace(name)] = strings.Join(strings.Fields(value), " ")
	}
	return out
}

func rulesFor(rules []rule, selector string) []map[string]string {
	var found []map[string]string
	for _, r := range rules {
		for _, s := range r.selectors {
			if s == selector {
				found = append(found, declarations(r.body))
			}
		}
	}
	return found
}

const a11yPath = "../../static/a11y.css"
const stylesPath = "../../ui/css/styles.css"

func TestSkipLinkIsOffScreenUntilFocused(t *testing.T) {
	rules := parseRules(t, a11yPath)

	base := rulesFor(rules, ".skip-link")
	if len(base) == 0 {
		t.Fatal("no .skip-link rule")
	}
	if base[0]["position"] != "absolute" {
		t.Errorf(".skip-link position = %q, want absolute", base[0]["position"])
	}
	if !strings.HasPrefix(base[0]["left"], "-") {
		t.Errorf(".skip-link left = %q, want a negative offset (off-screen)", base[0]["left"])
	}

	focused := rulesFor(rules, ".skip-link:focus")
	if len(focused) == 0 {
		t.Fatal("no .skip-link:focus rule")
	}
	if left := focused[0]["left"]; left == "" || strings.HasPrefix(left, "-") {
		t.Errorf(".skip-link:focus left = %q, want an on-screen offset", left)
	}
}

func TestFocusVisibleIsSolid3pxBrandOutline(t *testing.T) {
	rules := parseRules(t, a11yPath)

	found := rulesFor(rules, ":focus-visible")
	if len(found) == 0 {
		t.Fatal("no :focus-visible rule")
	}
	if got := found[0]["outline"]; got != "3px solid var(--brand)" {
		t.Errorf(":focus-visible outline = %q, want %q", got, "3px solid var(--brand)")
	}
}

func TestInteractiveElementsHave24pxMinimumHitArea(t *testing.T) {
	rules := parseRules(t, a11yPath)

	for _, selector := range []string{".btn", ".like", ".topbar a"} {
		found := rulesFor(rules, selector)
		if len(found) == 0 {
			t.Errorf("no %s rule", selector)
			continue
		}
		for _, prop := range []string{"min-width", "min-height"} {
			if got := found[0][prop]; got != "24px" {
				t.Errorf("%s %s = %q, want 24px", selector, prop, got)
			}
		}
	}
}

func TestNoStylesheetRemovesTheFocusRing(t *testing.T) {
	for _, path := range []string{a11yPath, stylesPath} {
		for _, r := range parseRules(t, path) {
			for _, s := range r.selectors {
				if !strings.Contains(s, ":focus-visible") {
					continue
				}
				outline := declarations(r.body)["outline"]
				if outline == "none" || outline == "0" || strings.HasPrefix(outline, "0 ") {
					t.Errorf("%s: %q sets outline: %s", path, s, outline)
				}
			}
		}
	}
}
