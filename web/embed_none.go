//go:build !embed_web

package web

import "io/fs"

func Files() fs.FS { return nil } // the Go checks then need no build of the web app
