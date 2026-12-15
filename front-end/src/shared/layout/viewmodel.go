// Package layout holds the two page shells shared by every view.
package layout

import "github.com/a-h/templ"

// Brand is the product name. It is a proper noun and is not translated.
const Brand = "devkut"

// PageVM carries what a shell needs from the page.
type PageVM struct {
	// TitleKey is the catalog key of the page title; the brand is appended.
	TitleKey string
	// Actions renders inside the topbar, after the logo. It may be nil.
	Actions templ.Component
	// ToastKey is the catalog key of a message shown in the toast on load.
	// Empty keeps the toast empty and hidden.
	ToastKey string
}
