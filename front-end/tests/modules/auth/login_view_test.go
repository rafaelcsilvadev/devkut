package auth_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/tests/testutil"
)

const loginMock = "../../../ui/login.html"

var loginFields = []string{"email", "password"}

func renderLogin(t *testing.T, ctx context.Context, vm auth.LoginVM) *html.Node {
	t.Helper()
	return testutil.RenderDoc(t, ctx, auth.LoginPage(vm))
}

func byID(doc *html.Node, id string) *html.Node {
	return testutil.Find(doc, func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "id")
		return v == id
	})
}

func TestLoginPageMatchesTheMockForm(t *testing.T) {
	got := formOf(t, renderLogin(t, context.Background(), auth.LoginVM{}))
	want := formOf(t, parseMock(t, loginMock))

	if !slices.Equal(classSet(got), classSet(want)) {
		t.Errorf("form classes = %v, want %v", classSet(got), classSet(want))
	}
	if method, _ := testutil.Attr(got, "method"); method != "post" {
		t.Errorf("form method = %q, want post", method)
	}
	if action, _ := testutil.Attr(got, "action"); action != "/login" {
		t.Errorf("form action = %q, want /login", action)
	}
	if _, ok := testutil.Attr(got, "novalidate"); !ok {
		t.Error("form lost novalidate")
	}
	for _, key := range []string{"id", "data-page"} {
		gv, _ := testutil.Attr(got, key)
		wv, _ := testutil.Attr(want, key)
		if gv != wv {
			t.Errorf("form %s = %q, want %q", key, gv, wv)
		}
	}

	if n := len(testutil.FindAll(got, testutil.Tag("input"))); n != len(loginFields) {
		t.Errorf("input count = %d, want %d", n, len(loginFields))
	}
	for _, name := range loginFields {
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

func TestLoginPageTextComesFromTheCatalogAndMatchesTheMock(t *testing.T) {
	got := renderLogin(t, context.Background(), auth.LoginVM{})
	want := parseMock(t, loginMock)

	for _, sel := range []struct {
		name  string
		match func(*html.Node) bool
	}{
		{"h1", testutil.Tag("h1")},
		{"subtitle", testutil.Class("auth__sub")},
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

	link := testutil.Find(testutil.Find(got, testutil.Class("auth__alt")), testutil.Tag("a"))
	if href, _ := testutil.Attr(link, "href"); href != "/register" {
		t.Errorf("register link href = %q, want /register", href)
	}
}

func TestLoginPageHasNoLiteralText(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	vm := auth.LoginVM{
		Errors:     auth.FieldErrors{"email": "auth.error.email_required"},
		AlertKey:   "auth.alert.credentials",
		Registered: true,
	}
	testutil.AssertSentinel(t, renderLogin(t, ctx, vm))
}

func TestLoginPageKeepsTheEmailButNeverThePassword(t *testing.T) {
	vm := auth.LoginVM{
		Email:  "ana@x.co",
		Errors: auth.FieldErrors{"password": "auth.error.password_required"},
	}
	form := formOf(t, renderLogin(t, context.Background(), vm))

	if v, _ := testutil.Attr(inputNamed(form, "email"), "value"); v != "ana@x.co" {
		t.Errorf("email value = %q, want ana@x.co", v)
	}
	if _, ok := testutil.Attr(inputNamed(form, "password"), "value"); ok {
		t.Error("password input has a value attribute")
	}
}

func TestLoginPageLinksErroredInputsToTheirErrorText(t *testing.T) {
	vm := auth.LoginVM{Errors: auth.FieldErrors{
		"email":    "auth.error.email_required",
		"password": "auth.error.password_required",
	}}
	doc := renderLogin(t, context.Background(), vm)
	form := formOf(t, doc)

	for _, name := range loginFields {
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
			if byID(doc, id) == nil {
				t.Errorf("%s aria-describedby points to missing id %q", name, id)
			}
		}
		msg := byID(doc, errID)
		if msg == nil || !testutil.HasClass(msg, "error") || strings.TrimSpace(testutil.TextContent(msg)) == "" {
			t.Errorf("%s error element missing or empty", name)
		}
	}
}

func TestLoginPageLeavesACleanInputUnlinked(t *testing.T) {
	vm := auth.LoginVM{Errors: auth.FieldErrors{"password": "auth.error.password_required"}}
	form := formOf(t, renderLogin(t, context.Background(), vm))

	email := inputNamed(form, "email")
	if _, ok := testutil.Attr(email, "aria-invalid"); ok {
		t.Error("email has aria-invalid without an error")
	}
	if _, ok := testutil.Attr(email, "aria-describedby"); ok {
		t.Error("email has aria-describedby without an error")
	}
}

func TestLoginPageFormAlert(t *testing.T) {
	withAlert := renderLogin(t, context.Background(), auth.LoginVM{AlertKey: "auth.alert.credentials"})
	alert := testutil.Find(withAlert, testutil.Class("alert"))
	if alert == nil {
		t.Fatal("no .alert with AlertKey set")
	}
	if role, _ := testutil.Attr(alert, "role"); role != "alert" {
		t.Errorf("alert role = %q, want alert", role)
	}
	if got := strings.TrimSpace(testutil.TextContent(alert)); got != "E-mail ou senha inválidos." {
		t.Errorf("alert text = %q", got)
	}

	without := renderLogin(t, context.Background(), auth.LoginVM{})
	if testutil.Find(without, testutil.Class("alert")) != nil {
		t.Error("alert rendered with an empty AlertKey")
	}
}

func TestLoginPageHasOneH1(t *testing.T) {
	doc := renderLogin(t, context.Background(), auth.LoginVM{})
	if got := len(testutil.FindAll(doc, testutil.Tag("h1"))); got != 1 {
		t.Errorf("h1 count = %d, want 1", got)
	}
}

func TestLoginPageToastAnnouncesAccountCreated(t *testing.T) {
	doc := renderLogin(t, context.Background(), auth.LoginVM{Registered: true})
	toast := byID(doc, "toast")
	if toast == nil {
		t.Fatal("no #toast")
	}
	if role, _ := testutil.Attr(toast, "role"); role != "status" {
		t.Errorf("toast role = %q, want status", role)
	}
	if !testutil.HasClass(toast, "is-visible") {
		t.Error("toast is not visible with Registered set")
	}
	if got := strings.TrimSpace(testutil.TextContent(toast)); got != "Conta criada. Entre para continuar." {
		t.Errorf("toast text = %q", got)
	}
}

func TestLoginPageToastIsEmptyWithoutRegistered(t *testing.T) {
	doc := renderLogin(t, context.Background(), auth.LoginVM{})
	toast := byID(doc, "toast")
	if toast == nil {
		t.Fatal("no #toast")
	}
	if testutil.HasClass(toast, "is-visible") {
		t.Error("toast is visible without Registered")
	}
	if got := strings.TrimSpace(testutil.TextContent(toast)); got != "" {
		t.Errorf("toast text = %q, want empty", got)
	}
}
