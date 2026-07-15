package main

import (
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"time"

	"example.com/htmx/assets"
)

type application struct {
	logger *slog.Logger
	html   *htmlRenderer
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	renderer, err := newHTMLRenderer(assets.HTMLFiles, "base.tmpl", "partials/*.tmpl")
	if err != nil {
		logger.Error("initialize templates", "error", err)
		os.Exit(1)
	}

	app := &application{logger: logger, html: renderer}
	server := &http.Server{
		Addr:              ":5051",
		Handler:           app.routes(assets.StaticFiles),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("starting server", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func (app *application) routes(staticFiles fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFiles)))
	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /gopher", app.gopher)
	mux.HandleFunc("GET /users", app.listUsers)
	mux.HandleFunc("GET /users/search", app.searchUsers)
	return mux
}
