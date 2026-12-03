package public

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed * website dashboard auth shared
var staticFiles embed.FS

func PublicFS() fs.FS {
	return staticFiles
}

func PublicHandler() http.Handler {
	return http.FileServer(http.FS(PublicFS()))
}
