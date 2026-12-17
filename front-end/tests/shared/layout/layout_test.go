package layout_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"golang.org/x/net/html"

	"devkurt/front-end/src/shared/layout"
	"devkurt/front-end/tests/testutil"
)

const titleKey = "error.404.title"

func text(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

// shell renders a layout with the sentinel catalog, one child and one action.
func shell(t *testing.T, name string) *html.Node {
	t.Helper()
	ctx := testutil.SentinelContext(context.Background())
	ctx = templ.WithChildren(ctx, text("<p>§child§</p>"))
	vm := layout.PageVM{
		TitleKey: titleKey,
		Actions:  text(`<a class="btn btn--ghost" href="/logout">§action§</a>`),
	}
	switch name {
	case "App":
		return testutil.RenderDoc(t, ctx, layout.App(vm))
	case "Auth":
		return testutil.RenderDoc(t, ctx, layout.Auth(vm))
	}
	t.Fatalf("unknown shell %q", name)
	return nil
}

var shells = []string{"App", "Auth"}

func TestAppKeepsTheMockStructure(t *testing.T) {
	doc := shell(t, "App")

	header := testutil.Find(doc, testutil.Tag("header"))
	if header == nil || !testutil.HasClass(header, "topbar") {
		t.Fatal("no header.topbar")
	}
	inner := testutil.Find(header, testutil.Class("topbar__inner"))
	if !testutil.Parent(inner, header) {
		t.Fatal("topbar__inner is not a direct child of header.topbar")
	}
	logo := testutil.Find(inner, testutil.Class("logo"))
	if logo == nil || logo.Data != "a" || !testutil.Parent(logo, inner) {
		t.Fatal("a.logo is not a direct child of topbar__inner")
	}
	if href, _ := testutil.Attr(logo, "href"); href != "/" {
		t.Errorf("logo href = %q, want /", href)
	}

	main := testutil.Find(doc, testutil.Tag("main"))
	if !testutil.HasClass(main, "container") || !testutil.HasClass(main, "stack") {
		t.Errorf("main classes missing container/stack: %v", main.Attr)
	}
	if id, _ := testutil.Attr(main, "id"); id != "main" {
		t.Errorf("main id = %q, want main", id)
	}
	if main.Parent != header.Parent {
		t.Error("header and main are not siblings")
	}
}

func TestAuthKeepsTheMockStructure(t *testing.T) {
	doc := shell(t, "Auth")

	main := testutil.Find(doc, testutil.Tag("main"))
	if !testutil.HasClass(main, "auth") {
		t.Fatalf("main.auth missing: %v", main.Attr)
	}
	box := testutil.Find(main, testutil.Class("auth__box"))
	if !testutil.Parent(box, main) {
		t.Fatal("auth__box is not a direct child of main.auth")
	}
	if logo := testutil.Find(box, testutil.Class("logo")); !testutil.Parent(logo, box) {
		t.Fatal(".logo is not a direct child of auth__box")
	}
	if testutil.Find(doc, testutil.Tag("header")) != nil {
		t.Error("Auth must not render a topbar header")
	}
}

func TestAppRendersActionsAfterTheLogoInTheTopbar(t *testing.T) {
	doc := shell(t, "App")

	inner := testutil.Find(doc, testutil.Class("topbar__inner"))
	links := testutil.FindAll(inner, testutil.Tag("a"))
	if len(links) != 2 {
		t.Fatalf("topbar links = %d, want 2 (logo, action)", len(links))
	}
	if !testutil.HasClass(links[0], "logo") {
		t.Error("first topbar link is not the logo")
	}
	if got := testutil.AccessibleName(links[1]); got != "§action§" {
		t.Errorf("action link name = %q, want §action§", got)
	}
}

func TestChildrenRenderInsideMain(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			doc := shell(t, name)
			main := testutil.Find(doc, testutil.Tag("main"))
			p := testutil.Find(main, testutil.Tag("p"))
			var child *html.Node
			testutil.Walk(main, func(n *html.Node) {
				if n.Type == html.TextNode && n.Data == "§child§" {
					child = n
				}
			})
			if child == nil {
				t.Fatalf("child text not found inside main (first p: %v)", p)
			}
		})
	}
}

func TestHeadHasLangThemeColorAndBothStylesheets(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			doc := shell(t, name)

			root := testutil.Find(doc, testutil.Tag("html"))
			if lang, _ := testutil.Attr(root, "lang"); lang != "pt-BR" {
				t.Errorf("html lang = %q, want pt-BR", lang)
			}

			theme := testutil.Find(doc, func(n *html.Node) bool {
				name, _ := testutil.Attr(n, "name")
				return n.Data == "meta" && name == "theme-color"
			})
			if theme == nil {
				t.Fatal("no theme-color meta")
			}
			if c, _ := testutil.Attr(theme, "content"); c != "#ED2590" {
				t.Errorf("theme-color = %q, want #ED2590", c)
			}

			var sheets []string
			for _, l := range testutil.FindAll(doc, testutil.Tag("link")) {
				if rel, _ := testutil.Attr(l, "rel"); rel == "stylesheet" {
					href, _ := testutil.Attr(l, "href")
					sheets = append(sheets, href)
				}
			}
			want := []string{"/static/styles.css", "/static/a11y.css"}
			if strings.Join(sheets, ",") != strings.Join(want, ",") {
				t.Errorf("stylesheets = %v, want %v in this order", sheets, want)
			}
		})
	}
}

func TestSkipLinkIsFirstFocusableAndMainIsFocusableByScript(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			doc := shell(t, name)
			skip := testutil.Find(doc, testutil.Tag("a"))
			if !testutil.HasClass(skip, "skip-link") {
				t.Errorf("first link classes = %v, want skip-link", skip.Attr)
			}
			// AuditStructure checks: first focusable is a[href=#main], main#main
			// has tabindex=-1, no positive tabindex, no h1, named controls.
			testutil.AuditStructure(t, doc, 0)
		})
	}
}

func TestToastIsAPoliteLiveRegion(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			doc := shell(t, name)
			toast := testutil.Find(doc, testutil.Class("toast"))
			if toast == nil {
				t.Fatal("no .toast element")
			}
			if role, _ := testutil.Attr(toast, "role"); role != "status" {
				t.Errorf("toast role = %q, want status", role)
			}
			if live, _ := testutil.Attr(toast, "aria-live"); live != "polite" {
				t.Errorf("toast aria-live = %q, want polite", live)
			}
		})
	}
}

func TestEveryVisibleStringComesFromTheCatalog(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			testutil.AssertSentinel(t, shell(t, name))
		})
	}
}

func TestTitleComesFromTheTitleKeyAndKeepsTheBrand(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			doc := shell(t, name)
			title := testutil.Find(doc, testutil.Tag("title"))
			got := testutil.AccessibleName(title)
			want := "§" + titleKey + "§ · " + testutil.Brand
			if got != want {
				t.Errorf("title = %q, want %q", got, want)
			}
		})
	}
}

func TestDefaultCatalogRendersPortugueseSkipLink(t *testing.T) {
	ctx := templ.WithChildren(context.Background(), text(""))
	doc := testutil.RenderDoc(t, ctx, layout.App(layout.PageVM{TitleKey: titleKey}))

	skip := testutil.Find(doc, testutil.Class("skip-link"))
	if got := testutil.AccessibleName(skip); got != "Pular para o conteúdo" {
		t.Errorf("skip link = %q, want %q", got, "Pular para o conteúdo")
	}
	if testutil.Find(doc, testutil.Tag("h1")) != nil {
		t.Error("layout must not emit an h1")
	}
}

const toastKey = "error.500.title"

// shellWithToast renders a shell whose page asks for a toast message.
func shellWithToast(t *testing.T, name, key string) *html.Node {
	t.Helper()
	ctx := testutil.SentinelContext(context.Background())
	ctx = templ.WithChildren(ctx, text("<p>§child§</p>"))
	vm := layout.PageVM{TitleKey: titleKey, ToastKey: key}
	if name == "App" {
		return testutil.RenderDoc(t, ctx, layout.App(vm))
	}
	return testutil.RenderDoc(t, ctx, layout.Auth(vm))
}

func TestToastShowsTheCatalogTextWhenTheKeyIsSet(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			toast := testutil.Find(shellWithToast(t, name, toastKey), testutil.Class("toast"))
			if toast == nil {
				t.Fatal("no .toast element")
			}
			if id, _ := testutil.Attr(toast, "id"); id != "toast" {
				t.Errorf("toast id = %q, want toast", id)
			}
			if role, _ := testutil.Attr(toast, "role"); role != "status" {
				t.Errorf("toast role = %q, want status", role)
			}
			if !testutil.HasClass(toast, "is-visible") {
				t.Errorf("toast classes %v lack is-visible", toast.Attr)
			}
			want := testutil.Sentinel + toastKey + testutil.Sentinel
			if got := strings.TrimSpace(testutil.TextContent(toast)); got != want {
				t.Errorf("toast text = %q, want %q", got, want)
			}
		})
	}
}

func TestToastStaysEmptyAndHiddenWithoutAKey(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			toast := testutil.Find(shellWithToast(t, name, ""), testutil.Class("toast"))
			if toast == nil {
				t.Fatal("no .toast element")
			}
			if testutil.HasClass(toast, "is-visible") {
				t.Errorf("toast classes %v carry is-visible with no key", toast.Attr)
			}
			if got := strings.TrimSpace(testutil.TextContent(toast)); got != "" {
				t.Errorf("toast text = %q, want empty", got)
			}
		})
	}
}

func TestShellsLoadHtmxOnce(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			var htmx []*html.Node
			for _, s := range testutil.FindAll(shell(t, name), testutil.Tag("script")) {
				if src, _ := testutil.Attr(s, "src"); src == "/static/htmx.min.js" {
					htmx = append(htmx, s)
				}
			}
			if len(htmx) != 1 {
				t.Fatalf("got %d htmx <script> elements, want exactly 1", len(htmx))
			}
			if _, ok := testutil.Attr(htmx[0], "defer"); !ok {
				t.Error("script has no defer attribute")
			}
		})
	}
}

func TestShellsHaveNoInlineScript(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			for _, s := range testutil.FindAll(shell(t, name), testutil.Tag("script")) {
				if _, ok := testutil.Attr(s, "src"); !ok {
					t.Error("found a <script> without src (inline script)")
				}
				if s.FirstChild != nil {
					t.Errorf("script has inline content: %q", s.FirstChild.Data)
				}
			}
		})
	}
}

func TestShellsLoadScriptsOnlyFromOwnHost(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			for _, s := range testutil.FindAll(shell(t, name), testutil.Tag("script")) {
				src, _ := testutil.Attr(s, "src")
				if !strings.HasPrefix(src, "/") || strings.HasPrefix(src, "//") {
					t.Errorf("script src %q points to another host", src)
				}
			}
		})
	}
}

// LIKE-14: likes.js is the second script, deferred, same origin, after htmx.
func TestShellsLoadLikesScriptDeferredAfterHtmx(t *testing.T) {
	for _, name := range shells {
		t.Run(name, func(t *testing.T) {
			scripts := testutil.FindAll(shell(t, name), testutil.Tag("script"))
			if len(scripts) != 2 {
				t.Fatalf("got %d <script> elements, want exactly 2", len(scripts))
			}
			if src, _ := testutil.Attr(scripts[0], "src"); src != "/static/htmx.min.js" {
				t.Errorf("first script src = %q, want /static/htmx.min.js", src)
			}
			if src, _ := testutil.Attr(scripts[1], "src"); src != "/static/likes.js" {
				t.Errorf("second script src = %q, want /static/likes.js", src)
			}
			if _, ok := testutil.Attr(scripts[1], "defer"); !ok {
				t.Error("likes.js script has no defer attribute")
			}
			if head := scripts[1].Parent; head == nil || head.Data != "head" {
				t.Error("likes.js script is not inside <head>")
			}
		})
	}
}
