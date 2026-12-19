// Package web serves the chat UI, embedded into the binary at compile
// time so the app ships as a single executable.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var staticFS embed.FS

// Handler serves the chat UI files from the embedded filesystem.
func Handler() http.Handler {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		// The directory is embedded at compile time, so this cannot fail.
		panic(err)
	}
	return http.FileServer(http.FS(sub))
}
