// Package i18n resolves text keys to user-facing strings.
package i18n

import (
	"context"
	_ "embed"
	"encoding/json"
	"log/slog"
)

// Catalog maps text keys to their translated strings.
type Catalog map[string]string

//go:embed pt-BR.json
var ptBRData []byte

var defaultCatalog = mustLoad(ptBRData)

func mustLoad(data []byte) Catalog {
	var catalog Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		panic("i18n: invalid pt-BR.json: " + err.Error())
	}
	return catalog
}

// Default returns the embedded pt-BR catalog.
func Default() Catalog { return defaultCatalog }

type ctxKey struct{}

// WithCatalog returns a context whose catalog takes precedence over the default.
func WithCatalog(ctx context.Context, catalog Catalog) context.Context {
	return context.WithValue(ctx, ctxKey{}, catalog)
}

// T returns the text for key: the context catalog first, then the default.
// A missing key returns the key itself and logs a warning.
func T(ctx context.Context, key string) string {
	if catalog, ok := ctx.Value(ctxKey{}).(Catalog); ok {
		if text, found := catalog[key]; found {
			return text
		}
	}
	if text, found := defaultCatalog[key]; found {
		return text
	}
	slog.Warn("missing i18n key", "key", key)
	return key
}
