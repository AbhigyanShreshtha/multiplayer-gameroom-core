package httpapi

import (
	"io/fs"
	"net/http"

	"multiplayer-gameroom-core/web"
)

func NewRouter(wsHandler http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/health", HealthHandler())
	mux.Handle("/ws", wsHandler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		data, err := web.StaticFS.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "index not available", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	})

	if sub, err := fs.Sub(web.StaticFS, "static"); err == nil {
		mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	}

	return mux
}
