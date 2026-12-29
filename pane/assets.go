package pane

import (
	"embed"
	"io/fs"
)

//go:embed web/pane.js
var web embed.FS

// Assets has pane.js, the module for pages.
func Assets() fs.FS {
	sub, err := fs.Sub(web, "web")
	if err != nil {
		panic(err)
	}
	return sub
}
