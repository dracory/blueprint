package public

import (
	"embed"
	"io/fs"
	"net/http"
)

// Embed only the explicit static assets the product UI needs. The root glob
// must stay file-explicit (index.html) rather than `*` so that Go source,
// test files, and any future non-asset root files are never embedded or
// served to clients.
//
//go:embed index.html website user admin product auth shared
var staticFiles embed.FS

func PublicFS() fs.FS {
	return staticFiles
}

func PublicHandler() http.Handler {
	return http.FileServer(http.FS(PublicFS()))
}
