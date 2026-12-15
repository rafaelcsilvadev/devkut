package auth_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/tests/testutil"
)

const registerMock = "../../../ui/register.html"

var registerFields = []string{"username", "email", "password"}

func renderRegister(t *testing.T, ctx context.Context, vm auth.RegisterVM) *html.Node {
	t.Helper()
	return testutil.RenderDoc(t, ctx, auth.RegisterPage(vm))
}

func parseMock(t *testing.T, path string) *html.Node {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open mock: %v", err)
	}
	defer f.Close()
	doc, err := html.Parse(f)
	if err != nil {
		t.Fatalf("parse mock: %v", err)
	}
	return doc
}

func formOf(t *testing.T, doc *html.Node) *html.Node {
	t.Helper()
	form := testutil.Find(doc, testutil.Tag("form"))
	if form == nil {
		t.Fatal("no form")
	}
	return form
}

func inputNamed(form *html.Node, name string) *html.Node {
	return testutil.Find(form, func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "name")
		return n.Data == "input" && v == name
	})
}

func classSet(n *html.Node) []string {
	value, _ := testutil.Attr(n, "class")
	fields := strings.Fields(value)
	slices.Sort(fields)
	return fields
}

func attrOrDefault(n *html.Node, key, def string) string {
	if v, ok := testutil.Attr(n, key); ok {
		return v
	}
	return def
}

func TestRegisterPageMatchesTheMockForm(t *testing.T) {
	got := formOf(t, renderRegister(t, context.Background(), auth.RegisterVM{}))
	want := formOf(t, parseMock(t, registerMock))

	if !slices.Equal(classSet(got), classSet(want)) {
		t.Errorf("form classes = %v, want %v", classSet(got), classSet(want))
	}
	if method, _ := testutil.Attr(got, "method"); method != "post" {
		t.Errorf("form method = %q, want post", method)
	}
	if _, ok := testutil.Attr(got, "novalidate"); !ok {
		t.Error("form lost novalidate")
	}

	for _, name := range registerFields {
		g, w := inputNamed(got, name), inputNamed(want, name)
		if g == nil {
			t.Fatalf("no input %q", name)
		}
		if gotType, wantType := attrOrDefault(g, "type", "text"), attrOrDefault(w, "type", "text"); gotType != wantType {
			t.Errorf("%s type = %q, want %q", name, gotType, wantType)
		}
		for _, key := range []string{"id", "autocomplete", "minlength", "maxlength"} {
			gv, gok := testutil.Attr(g, key)
			wv, wok := testutil.Attr(w, key)
			if gv != wv || gok != wok {
				t.Errorf("%s %s = %q (present %v), want %q (present %v)", name, key, gv, gok, wv, wok)
			}
		}
		if _, ok := testutil.Attr(g, "required"); !ok {
			t.Errorf("%s lost required", name)
		}
		if !slices.Equal(classSet(g), classSet(w)) {
			t.Errorf("%s classes = %v, want %v", name, classSet(g), classSet(w))
		}
	}

	btn := testutil.Find(got, testutil.Tag("button"))
	wantBtn := testutil.Find(want, testutil.Tag("button"))
	if btn == nil || !slices.Equal(classSet(btn), classSet(wantBtn)) {
		t.Errorf("submit button classes differ from the mock: %v", btn)
	}
	if typ, _ := testutil.Attr(btn, "type"); typ != "submit" {
		t.Errorf("button type = %q, want submit", typ)
	}
}

func TestRegisterPageTextComesFromTheCatalogAndMatchesTheMock(t *testing.T) {
	got := renderRegister(t, context.Background(), auth.RegisterVM{})
	want := parseMock(t, registerMock)

	for _, sel := range []struct {
		name  string
		match func(*html.Node) bool
	}{
		{"h1", testutil.Tag("h1")},
		{"subtitle", testutil.Class("auth__sub")},
		{"hint", testutil.Class("hint")},
		{"label", testutil.Tag("label")},
		{"button", testutil.Tag("button")},
		{"alternative", testutil.Class("auth__alt")},
	} {
		g := texts(testutil.FindAll(got, sel.match))
		w := texts(testutil.FindAll(want, sel.match))
		if !slices.Equal(g, w) {
			t.Errorf("%s text = %q, want %q", sel.name, g, w)
		}
	}
}

func texts(nodes []*html.Node) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, strings.Join(strings.Fields(testutil.TextContent(n)), " "))
	}
	return out
}

func TestRegisterPageHasNoLiteralText(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	vm := auth.RegisterVM{
		Errors:   auth.FieldErrors{"username": "auth.error.username_invalid"},
		AlertKey: "auth.alert.taken",
	}
	testutil.AssertSentinel(t, renderRegister(t, ctx, vm))
}

func TestRegisterPageKeepsUsernameAndEmailButNeverThePassword(t *testing.T) {
	vm := auth.RegisterVM{
		Username: "ana_lima",
		Email:    "ana@x.co",
		Errors:   auth.FieldErrors{"password": "auth.error.password_length"},
	}
	form := formOf(t, renderRegister(t, context.Background(), vm))

	if v, _ := testutil.Attr(inputNamed(form, "username"), "value"); v != "ana_lima" {
		t.Errorf("username value = %q, want ana_lima", v)
	}
	if v, _ := testutil.Attr(inputNamed(form, "email"), "value"); v != "ana@x.co" {
		t.Errorf("email value = %q, want ana@x.co", v)
	}
	if _, ok := testutil.Attr(inputNamed(form, "password"), "value"); ok {
		t.Error("password input has a value attribute")
	}
}

func TestRegisterPageLinksErroredInputsToTheirErrorText(t *testing.T) {
	vm := auth.RegisterVM{Errors: auth.FieldErrors{
		"username": "auth.error.username_invalid",
		"password": "auth.error.password_length",
	}}
	doc := renderRegister(t, context.Background(), vm)
	form := formOf(t, doc)

	for _, name := range []string{"username", "password"} {
		input := inputNamed(form, name)
		if v, _ := testutil.Attr(input, "aria-invalid"); v != "true" {
			t.Errorf("%s aria-invalid = %q, want true", name, v)
		}
		ids := strings.Fields(attrOrDefault(input, "aria-describedby", ""))
		errID := name + "-error"
		if !slices.Contains(ids, errID) {
			t.Errorf("%s aria-describedby = %v, want it to include %q", name, ids, errID)
		}
		for _, id := range ids {
			target := testutil.Find(doc, func(n *html.Node) bool {
				v, _ := testutil.Attr(n, "id")
				return v == id
			})
			if target == nil {
				t.Errorf("%s aria-describedby points to missing id %q", name, id)
			}
		}
		msg := testutil.Find(doc, func(n *html.Node) bool {
			v, _ := testutil.Attr(n, "id")
			return v == errID
		})
		if msg == nil || !testutil.HasClass(msg, "error") || strings.TrimSpace(testutil.TextContent(msg)) == "" {
			t.Errorf("%s error element missing or empty", name)
		}
	}

	email := inputNamed(form, "email")
	if _, ok := testutil.Attr(email, "aria-invalid"); ok {
		t.Error("email has aria-invalid without an error")
	}
	for _, id := range strings.Fields(attrOrDefault(email, "aria-describedby", "")) {
		if strings.HasSuffix(id, "-error") {
			t.Errorf("email aria-describedby points to an error id %q", id)
		}
	}
}

func TestRegisterPageFormAlert(t *testing.T) {
	withAlert := renderRegister(t, context.Background(), auth.RegisterVM{AlertKey: "auth.alert.taken"})
	alert := testutil.Find(withAlert, testutil.Class("alert"))
	if alert == nil {
		t.Fatal("no .alert with AlertKey set")
	}
	if role, _ := testutil.Attr(alert, "role"); role != "alert" {
		t.Errorf("alert role = %q, want alert", role)
	}
	if got := strings.TrimSpace(testutil.TextContent(alert)); got != "Usuário ou e-mail já em uso." {
		t.Errorf("alert text = %q", got)
	}

	without := renderRegister(t, context.Background(), auth.RegisterVM{})
	if testutil.Find(without, testutil.Class("alert")) != nil {
		t.Error("alert rendered with an empty AlertKey")
	}
}

func TestRegisterPageHasOneH1(t *testing.T) {
	doc := renderRegister(t, context.Background(), auth.RegisterVM{})
	if got := len(testutil.FindAll(doc, testutil.Tag("h1"))); got != 1 {
		t.Errorf("h1 count = %d, want 1", got)
	}
}
