package frontend

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed ui/css/styles.css
var uiCSS embed.FS

//go:embed static
var staticFiles embed.FS

const stylesName = "styles.css"

// staticFS maps styles.css to ui/css/styles.css and every other name to static/<name>.
type staticFS struct {
	static fs.FS
}

func (s staticFS) Open(name string) (fs.File, error) {
	if name == stylesName {
		return uiCSS.Open("ui/css/styles.css")
	}
	return s.static.Open(name)
}

// Static serves the embedded static files.
func Static() http.Handler {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	return http.FileServerFS(staticFS{static: sub})
}
