package auth_test

import (
	"context"
	"strings"
	"testing"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/src/shared/i18n"
	"devkurt/front-end/tests/testutil"
)

func TestLogoutActionIsAPostFormWithOneSubmitButton(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), auth.LogoutAction())

	forms := testutil.FindAll(doc, testutil.Tag("form"))
	if len(forms) != 1 {
		t.Fatalf("form count = %d, want 1", len(forms))
	}
	form := forms[0]
	if method, _ := testutil.Attr(form, "method"); method != "post" {
		t.Errorf("form method = %q, want post", method)
	}
	if action, _ := testutil.Attr(form, "action"); action != "/logout" {
		t.Errorf("form action = %q, want /logout", action)
	}

	buttons := testutil.FindAll(form, testutil.Tag("button"))
	if len(buttons) != 1 {
		t.Fatalf("button count = %d, want 1", len(buttons))
	}
	if typ, _ := testutil.Attr(buttons[0], "type"); typ != "submit" {
		t.Errorf("button type = %q, want submit", typ)
	}
	if !testutil.HasClass(buttons[0], "btn") {
		t.Error("button lost the shared btn class")
	}
}

func TestLogoutActionButtonNameIsTheCatalogText(t *testing.T) {
	ctx := context.Background()
	doc := testutil.RenderDoc(t, ctx, auth.LogoutAction())
	button := testutil.Find(doc, testutil.Tag("button"))
	if button == nil {
		t.Fatal("no button")
	}

	want := i18n.T(ctx, "layout.logout")
	if want == "" || want == "layout.logout" {
		t.Fatalf("catalog has no text for layout.logout: %q", want)
	}
	if got := strings.TrimSpace(testutil.TextContent(button)); got != want {
		t.Errorf("button name = %q, want %q", got, want)
	}
}

func TestLogoutActionHasNoLiteralText(t *testing.T) {
	doc := testutil.RenderDoc(t, testutil.SentinelContext(context.Background()), auth.LogoutAction())
	testutil.AssertSentinel(t, doc)

	button := testutil.Find(doc, testutil.Tag("button"))
	if got := strings.TrimSpace(testutil.TextContent(button)); got != testutil.Sentinel+"layout.logout"+testutil.Sentinel {
		t.Errorf("button name = %q, want the sentinel of layout.logout", got)
	}
}
