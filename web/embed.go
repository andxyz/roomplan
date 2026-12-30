//go:build embed_web

package web

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var build embed.FS // with all:, because the scripts are in the folder _app

func Files() fs.FS {
	files, err := fs.Sub(build, "build")
	if err != nil {
		panic(err)
	}
	return files
}
