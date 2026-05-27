package transport

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var webAssets embed.FS

func MountWebUI(r chiRouter) {
	sub, err := fs.Sub(webAssets, "static")

	if err != nil {
		panic("embed static: " + err.Error())
	}

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	r.Get("/", serveIndexHTML)
}

func serveIndexHTML(w http.ResponseWriter, _ *http.Request) {
	b, err := webAssets.ReadFile("static/iiindex.html")

	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

// chiRouter is the minimal surface from chi.Mux used for mounting UI.
type chiRouter interface {
	Get(pattern string, handlerFn http.HandlerFunc)
	Handle(pattern string, handler http.Handler)
}
