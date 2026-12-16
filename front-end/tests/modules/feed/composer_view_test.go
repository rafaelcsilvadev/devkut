package feed_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/shared/i18n"
	"devkurt/front-end/tests/testutil"
)

func renderComposer(t *testing.T, vm feed.ComposerVM) *html.Node {
	t.Helper()
	return testutil.RenderDoc(t, context.Background(), feed.Composer(vm))
}

func catalogText(t *testing.T, key string) string {
	t.Helper()
	want := i18n.T(context.Background(), key)
	if want == "" || want == key {
		t.Fatalf("catalog key %s missing, got %q", key, want)
	}
	return want
}

func submitButton(t *testing.T, doc *html.Node) *html.Node {
	t.Helper()
	button := testutil.Find(doc, func(n *html.Node) bool {
		kind, _ := testutil.Attr(n, "type")
		return n.Data == "button" && kind == "submit"
	})
	if button == nil {
		t.Fatal("no submit button")
	}
	return button
}

func TestComposer_FormCarriesThePlainAndHtmxAttributes(t *testing.T) {
	doc := renderComposer(t, feed.NewComposerVM("", "", ""))

	form := testutil.Find(doc, testutil.Tag("form"))
	if form == nil {
		t.Fatal("no form")
	}
	want := map[string]string{
		"id":        "composer",
		"method":    "post",
		"action":    "/posts",
		"hx-post":   "/posts",
		"hx-target": "#feed",
		"hx-swap":   "afterbegin",
	}
	for key, value := range want {
		if got, _ := testutil.Attr(form, key); got != value {
			t.Errorf("form %s = %q, want %q", key, got, value)
		}
	}
	for _, class := range []string{"card", "composer"} {
		if !testutil.HasClass(form, class) {
			t.Errorf("form lost class %q", class)
		}
	}
	button := submitButton(t, doc)
	id, _ := testutil.Attr(button, "id")
	if id == "" {
		t.Fatal("submit button has no id for hx-disabled-elt to point at")
	}
	if got, _ := testutil.Attr(form, "hx-disabled-elt"); got != "#"+id {
		t.Errorf("hx-disabled-elt = %q, want %q", got, "#"+id)
	}
	if !testutil.HasClass(button, "btn") {
		t.Error("submit button lost class btn")
	}
	if got := strings.TrimSpace(testutil.TextContent(button)); got != catalogText(t, "post.submit") {
		t.Errorf("button text = %q, want the post.submit catalog text", got)
	}
}

func TestComposer_TextareaIsLabelledAndDescribedByTheCounter(t *testing.T) {
	doc := renderComposer(t, feed.NewComposerVM("", "", ""))

	area := testutil.Find(doc, testutil.Tag("textarea"))
	if area == nil {
		t.Fatal("no textarea")
	}
	if got, _ := testutil.Attr(area, "name"); got != "text" {
		t.Errorf("textarea name = %q, want text", got)
	}
	id, _ := testutil.Attr(area, "id")
	label := testutil.Find(doc, func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "for")
		return n.Data == "label" && id != "" && v == id
	})
	if label == nil {
		t.Fatalf("no <label for=%q>", id)
	}
	if !testutil.HasClass(label, "sr-only") {
		t.Error("label is not screen-reader-only (sr-only)")
	}
	if got := strings.TrimSpace(testutil.TextContent(label)); got != catalogText(t, "post.label") {
		t.Errorf("label text = %q, want the post.label catalog text", got)
	}
	if got, _ := testutil.Attr(area, "placeholder"); got != catalogText(t, "post.placeholder") {
		t.Errorf("placeholder = %q, want the post.placeholder catalog text", got)
	}
	describedBy, _ := testutil.Attr(area, "aria-describedby")
	counter := testutil.Find(doc, testutil.Class("counter"))
	if counter == nil {
		t.Fatal("no counter element")
	}
	counterID, _ := testutil.Attr(counter, "id")
	if counterID == "" || strings.Join(strings.Fields(describedBy), ",") != counterID {
		t.Errorf("aria-describedby = %q, want only the counter id %q", describedBy, counterID)
	}
	if _, ok := testutil.Attr(area, "aria-invalid"); ok {
		t.Error("aria-invalid present without an error")
	}
}

func TestComposer_ErrorKeyShowsCatalogTextAndMarksTheField(t *testing.T) {
	doc := renderComposer(t, feed.NewComposerVM("", "post.error.empty", ""))

	errEl := testutil.Find(doc, func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "data-error-for")
		return v == "text"
	})
	if errEl == nil {
		t.Fatal("no data-error-for=text element")
	}
	if got := strings.TrimSpace(testutil.TextContent(errEl)); got != catalogText(t, "post.error.empty") {
		t.Errorf("error text = %q, want the post.error.empty catalog text", got)
	}
	area := testutil.Find(doc, testutil.Tag("textarea"))
	if got, _ := testutil.Attr(area, "aria-invalid"); got != "true" {
		t.Errorf("aria-invalid = %q, want true", got)
	}
	errID, _ := testutil.Attr(errEl, "id")
	describedBy, _ := testutil.Attr(area, "aria-describedby")
	if errID == "" || !strings.Contains(" "+describedBy+" ", " "+errID+" ") {
		t.Errorf("aria-describedby = %q does not list the error id %q", describedBy, errID)
	}
	counterID, _ := testutil.Attr(testutil.Find(doc, testutil.Class("counter")), "id")
	if !strings.Contains(" "+describedBy+" ", " "+counterID+" ") {
		t.Errorf("aria-describedby = %q lost the counter id %q", describedBy, counterID)
	}

	clean := renderComposer(t, feed.NewComposerVM("", "", ""))
	if e := testutil.Find(clean, func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "data-error-for")
		return v == "text"
	}); e != nil && strings.TrimSpace(testutil.TextContent(e)) != "" {
		t.Errorf("error element not empty without an error key: %q", testutil.TextContent(e))
	}
}

func TestComposer_AlertKeyShowsCatalogTextInARoleAlert(t *testing.T) {
	isAlert := func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "role")
		return v == "alert"
	}
	doc := renderComposer(t, feed.NewComposerVM("", "", "post.alert.failed"))

	alert := testutil.Find(doc, isAlert)
	if alert == nil {
		t.Fatal("no role=alert element")
	}
	if got := strings.TrimSpace(testutil.TextContent(alert)); got != catalogText(t, "post.alert.failed") {
		t.Errorf("alert text = %q, want the post.alert.failed catalog text", got)
	}
	if testutil.Find(renderComposer(t, feed.NewComposerVM("", "", "")), isAlert) != nil {
		t.Error("alert rendered without an alert key")
	}
}

func TestComposer_TypedTextIsEscapedAndCounterShowsRemaining(t *testing.T) {
	const typed = "<script>alert(1)</script>"
	doc := renderComposer(t, feed.NewComposerVM(typed, "", ""))

	if testutil.Find(doc, testutil.Tag("script")) != nil {
		t.Fatal("typed text became a <script> element")
	}
	area := testutil.Find(doc, testutil.Tag("textarea"))
	if got := testutil.TextContent(area); got != typed {
		t.Errorf("textarea text = %q, want %q", got, typed)
	}
	counter := testutil.Find(doc, testutil.Class("counter"))
	if got := strings.TrimSpace(testutil.TextContent(counter)); got != "255" {
		t.Errorf("counter = %q, want 255 (280 - 25)", got)
	}
	over := renderComposer(t, feed.NewComposerVM(strings.Repeat("a", 281), "", ""))
	if got := strings.TrimSpace(testutil.TextContent(testutil.Find(over, testutil.Class("counter")))); got != "-1" {
		t.Errorf("counter over the limit = %q, want -1", got)
	}
}

func TestComposer_SubmitIsEnabledAndNoScriptOrInlineHandlerExists(t *testing.T) {
	doc := renderComposer(t, feed.NewComposerVM("", "", ""))

	if _, ok := testutil.Attr(submitButton(t, doc), "disabled"); ok {
		t.Error("submit button has the disabled attribute")
	}
	if testutil.Find(doc, testutil.Tag("script")) != nil {
		t.Error("composer renders a <script>")
	}
	testutil.Walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		for _, a := range n.Attr {
			if strings.HasPrefix(a.Key, "on") {
				t.Errorf("inline handler %s on <%s>", a.Key, n.Data)
			}
		}
	})

	sentinel := testutil.RenderDoc(t, testutil.SentinelContext(context.Background()), feed.Composer(feed.NewComposerVM("", "post.error.empty", "post.alert.failed")))
	text := testutil.TextContent(sentinel)
	for _, key := range []string{"post.label", "post.submit", "post.error.empty", "post.alert.failed"} {
		if !strings.Contains(text, testutil.Sentinel+key+testutil.Sentinel) {
			t.Errorf("visible text lacks catalog key %s", key)
		}
	}
	area := testutil.Find(sentinel, testutil.Tag("textarea"))
	if got, _ := testutil.Attr(area, "placeholder"); got != testutil.Sentinel+"post.placeholder"+testutil.Sentinel {
		t.Errorf("placeholder = %q, want the catalog sentinel", got)
	}
}
