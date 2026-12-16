package feed_test

import (
	"strings"
	"testing"

	"devkurt/front-end/src/modules/feed"
)

func TestNewComposerVM_EmptyInputHasFullCounterAndNoMessages(t *testing.T) {
	vm := feed.NewComposerVM("", "", "")

	if vm.Remaining != 280 {
		t.Fatalf("Remaining = %d, want 280", vm.Remaining)
	}
	if vm.Text != "" {
		t.Fatalf("Text = %q, want empty", vm.Text)
	}
	if vm.ErrorKey != "" {
		t.Fatalf("ErrorKey = %q, want empty", vm.ErrorKey)
	}
	if vm.AlertKey != "" {
		t.Fatalf("AlertKey = %q, want empty", vm.AlertKey)
	}
}

func TestNewComposerVM_RemainingCountsRunesNotBytes(t *testing.T) {
	text := "héllo 👍" // 7 runes, 11 bytes
	vm := feed.NewComposerVM(text, "", "")

	if vm.Remaining != 273 {
		t.Fatalf("Remaining = %d, want 273 (280 minus 7 runes)", vm.Remaining)
	}
}

func TestNewComposerVM_OverTheLimitGoesNegative(t *testing.T) {
	vm := feed.NewComposerVM(strings.Repeat("a", 281), "", "")

	if vm.Remaining != -1 {
		t.Fatalf("Remaining = %d, want -1", vm.Remaining)
	}
}

func TestNewComposerVM_KeepsTextVerbatimAndCarriesKeys(t *testing.T) {
	text := "  <b>oi</b>\n\tfim  "
	vm := feed.NewComposerVM(text, "post.error.too_long", "post.alert.failed")

	if vm.Text != text {
		t.Fatalf("Text = %q, want %q (no trim, no escape)", vm.Text, text)
	}
	if vm.ErrorKey != "post.error.too_long" {
		t.Fatalf("ErrorKey = %q, want post.error.too_long", vm.ErrorKey)
	}
	if vm.AlertKey != "post.alert.failed" {
		t.Fatalf("AlertKey = %q, want post.alert.failed", vm.AlertKey)
	}
}
