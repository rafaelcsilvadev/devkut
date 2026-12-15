package i18n_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"devkurt/front-end/src/shared/i18n"
)

func captureWarnings(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

func TestT_KnownKeyReturnsPortugueseText(t *testing.T) {
	got := i18n.T(context.Background(), "layout.skip_link")
	if got != "Pular para o conteúdo" {
		t.Errorf("T(layout.skip_link) = %q, want %q", got, "Pular para o conteúdo")
	}
}

func TestT_ContextCatalogOverridesDefault(t *testing.T) {
	ctx := i18n.WithCatalog(context.Background(), i18n.Catalog{"layout.skip_link": "SENTINEL"})
	if got := i18n.T(ctx, "layout.skip_link"); got != "SENTINEL" {
		t.Errorf("T() = %q, want %q", got, "SENTINEL")
	}
}

func TestT_ContextCatalogFallsBackToDefault(t *testing.T) {
	ctx := i18n.WithCatalog(context.Background(), i18n.Catalog{"other.key": "x"})
	if got := i18n.T(ctx, "layout.skip_link"); got != "Pular para o conteúdo" {
		t.Errorf("T() = %q, want default text", got)
	}
}

func TestT_MissingKeyReturnsKeyAndLogsOneWarning(t *testing.T) {
	logs := captureWarnings(t)

	got := i18n.T(context.Background(), "no.such.key")

	if got != "no.such.key" {
		t.Errorf("T() = %q, want the key %q", got, "no.such.key")
	}
	out := logs.String()
	if n := strings.Count(out, "level=WARN"); n != 1 {
		t.Errorf("warning count = %d, want 1; logs: %q", n, out)
	}
	if !strings.Contains(out, "no.such.key") {
		t.Errorf("warning does not name the key; logs: %q", out)
	}
}

func TestT_KnownKeyLogsNothing(t *testing.T) {
	logs := captureWarnings(t)
	i18n.T(context.Background(), "layout.skip_link")
	if logs.Len() != 0 {
		t.Errorf("unexpected log output: %q", logs.String())
	}
}

func TestDefault_EveryValueIsNonEmpty(t *testing.T) {
	catalog := i18n.Default()
	if len(catalog) == 0 {
		t.Fatal("Default() catalog is empty")
	}
	for key, value := range catalog {
		if strings.TrimSpace(value) == "" {
			t.Errorf("key %q has an empty value", key)
		}
	}
}
