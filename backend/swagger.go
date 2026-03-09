package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed docs/openapi.yaml docs/index.html
var swaggerFS embed.FS

func swaggerHandler() http.Handler {
	sub, _ := fs.Sub(swaggerFS, "docs")
	return http.StripPrefix("/swagger/", http.FileServer(http.FS(sub)))
}
