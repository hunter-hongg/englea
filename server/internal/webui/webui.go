package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// DistFS returns the embedded frontend build output.
func DistFS() fs.FS {
	sub, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
