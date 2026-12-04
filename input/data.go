package input

import (
	"embed"
	"io/fs"
)

//go:embed data
var embedded embed.FS

var FS fs.FS = mustSub(embedded, "data")

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
