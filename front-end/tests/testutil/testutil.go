// Package testutil holds helpers shared by the view tests: HTML parsing, a
// sentinel catalog that proves no literal text reaches the page, and a
// structural accessibility audit.
package testutil

import (
	"bytes"
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"golang.org/x/net/html"

	"devkurt/front-end/src/shared/i18n"
)

// Brand is the product name. It is a proper noun, not translated text.
const Brand = "devkut"

// Sentinel marks every string that came from the catalog.
const Sentinel = "§"

// SentinelContext returns a context whose catalog maps every default key to
// "§<key>§". Any visible text without the sentinel is a hardcoded literal.
func SentinelContext(ctx context.Context) context.Context {
	catalog := i18n.Catalog{}
	for key := range i18n.Default() {
		catalog[key] = Sentinel + key + Sentinel
	}
	return i18n.WithCatalog(ctx, catalog)
}

// RenderDoc renders a component and parses the resulting HTML document.
func RenderDoc(t *testing.T, ctx context.Context, c templ.Component) *html.Node {
	t.Helper()
	var buf bytes.Buffer
	if err := c.Render(ctx, &buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := html.Parse(&buf)
	if err != nil {
		t.Fatalf("parse html: %v", err)
	}
	return doc
}

// Walk visits n and every descendant in document order.
func Walk(n *html.Node, visit func(*html.Node)) {
	visit(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		Walk(c, visit)
	}
}

// Find returns the first element in document order that matches, or nil.
func Find(n *html.Node, match func(*html.Node) bool) *html.Node {
	var found *html.Node
	Walk(n, func(m *html.Node) {
		if found == nil && m.Type == html.ElementNode && match(m) {
			found = m
		}
	})
	return found
}

// FindAll returns every element in document order that matches.
func FindAll(n *html.Node, match func(*html.Node) bool) []*html.Node {
	var all []*html.Node
	Walk(n, func(m *html.Node) {
		if m.Type == html.ElementNode && match(m) {
			all = append(all, m)
		}
	})
	return all
}

// Tag matches elements by tag name.
func Tag(name string) func(*html.Node) bool {
	return func(n *html.Node) bool { return n.Data == name }
}

// Attr returns the value of an attribute and whether it is present.
func Attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

// HasClass reports whether the element carries the class.
func HasClass(n *html.Node, class string) bool {
	value, _ := Attr(n, "class")
	return slices.Contains(strings.Fields(value), class)
}

// Class matches elements that carry the class.
func Class(class string) func(*html.Node) bool {
	return func(n *html.Node) bool { return HasClass(n, class) }
}

// Parent reports whether child is a direct child element of parent.
func Parent(child, parent *html.Node) bool {
	return child != nil && child.Parent == parent
}

// AssertSentinel fails for every visible text node and every aria-label,
// placeholder, title or alt attribute that does not carry the sentinel. The
// brand name is removed before the check.
func AssertSentinel(t *testing.T, doc *html.Node) {
	t.Helper()
	Walk(doc, func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			if skipText(n) {
				return
			}
			text := strings.TrimSpace(strings.ReplaceAll(n.Data, Brand, ""))
			if text != "" && !strings.Contains(text, Sentinel) {
				t.Errorf("literal text %q in <%s>", text, n.Parent.Data)
			}
		case html.ElementNode:
			for _, key := range []string{"aria-label", "placeholder", "title", "alt"} {
				value, ok := Attr(n, key)
				if !ok {
					continue
				}
				value = strings.TrimSpace(strings.ReplaceAll(value, Brand, ""))
				if value != "" && !strings.Contains(value, Sentinel) {
					t.Errorf("literal %s=%q on <%s>", key, value, n.Data)
				}
			}
		}
	})
}

func skipText(n *html.Node) bool {
	if n.Parent == nil {
		return true
	}
	switch n.Parent.Data {
	case "script", "style":
		return true
	}
	return false
}

// AuditStructure checks the keyboard structure of a rendered page: the skip
// link is the first focusable element and targets main#main, main#main is
// focusable by script only, no positive tabindex, exactly wantH1 headings of
// level 1, and every interactive element is an a[href] or a button with an
// accessible name.
func AuditStructure(t *testing.T, doc *html.Node, wantH1 int) {
	t.Helper()

	main := Find(doc, func(n *html.Node) bool {
		id, _ := Attr(n, "id")
		return n.Data == "main" && id == "main"
	})
	if main == nil {
		t.Fatal("no main#main landmark")
	}
	if v, _ := Attr(main, "tabindex"); v != "-1" {
		t.Errorf("main#main tabindex = %q, want -1", v)
	}

	if got := len(FindAll(doc, Tag("h1"))); got != wantH1 {
		t.Errorf("h1 count = %d, want %d", got, wantH1)
	}

	Walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if v, ok := Attr(n, "tabindex"); ok {
			if i, err := strconv.Atoi(v); err != nil || i > 0 {
				t.Errorf("<%s> has tabindex=%q, positive values are forbidden", n.Data, v)
			}
		}
	})

	interactive := FindAll(doc, func(n *html.Node) bool {
		switch n.Data {
		case "a", "button", "input", "select", "textarea", "summary":
			return true
		}
		return false
	})
	for _, n := range interactive {
		if n.Data == "a" {
			if _, ok := Attr(n, "href"); !ok {
				t.Errorf("<a> without href is not keyboard operable")
				continue
			}
		} else if n.Data != "button" && n.Data != "textarea" {
			t.Errorf("<%s> is not allowed in the layout audit", n.Data)
			continue
		}
		if AccessibleName(n) == "" {
			t.Errorf("<%s> has no accessible name", n.Data)
		}
	}

	if len(interactive) == 0 || interactive[0].Data != "a" {
		t.Fatal("first focusable element is not a link")
	}
	skip := interactive[0]
	if href, _ := Attr(skip, "href"); href != "#main" {
		t.Errorf("first focusable href = %q, want #main", href)
	}
}

// AccessibleName returns aria-label, or else the text content that is not
// hidden from assistive technology.
func AccessibleName(n *html.Node) string {
	if label, ok := Attr(n, "aria-label"); ok && strings.TrimSpace(label) != "" {
		return strings.TrimSpace(label)
	}
	if n.Data == "textarea" {
		return labelText(n)
	}
	var b strings.Builder
	var collect func(*html.Node)
	collect = func(m *html.Node) {
		if m.Type == html.ElementNode {
			if hidden, _ := Attr(m, "aria-hidden"); hidden == "true" {
				return
			}
		}
		if m.Type == html.TextNode {
			b.WriteString(m.Data)
		}
		for c := m.FirstChild; c != nil; c = c.NextSibling {
			collect(c)
		}
	}
	collect(n)
	return strings.TrimSpace(b.String())
}

// labelText returns the text of the <label for> that points at the form
// control n, or "" when it has no id or no such label. The control's own
// content is its value, never its name.
func labelText(n *html.Node) string {
	id, ok := Attr(n, "id")
	if !ok || id == "" {
		return ""
	}
	root := n
	for root.Parent != nil {
		root = root.Parent
	}
	label := Find(root, func(m *html.Node) bool {
		target, _ := Attr(m, "for")
		return m.Data == "label" && target == id
	})
	if label == nil {
		return ""
	}
	return strings.TrimSpace(TextContent(label))
}

// TextContent returns the concatenated text of n and its descendants.
func TextContent(n *html.Node) string {
	var b strings.Builder
	Walk(n, func(c *html.Node) {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	})
	return b.String()
}
