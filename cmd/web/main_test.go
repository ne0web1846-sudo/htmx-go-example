package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	templateFS := fstest.MapFS{
		"base.tmpl":            &fstest.MapFile{Data: []byte(`{{define "base"}}<!doctype html><title>{{template "page:title" .}}</title>{{template "page:content" .}}{{end}}`)},
		"partials/images.tmpl": &fstest.MapFile{Data: []byte(`{{define "partial:image:gopher"}}<img alt="Gopher" width="{{.}}">{{end}}`)},
		"pages/home.tmpl":      &fstest.MapFile{Data: []byte(`{{define "page:title"}}Home{{end}}{{define "page:content"}}<button>Wanna see a cute gopher?</button>{{end}}`)},
		"pages/users.tmpl":     &fstest.MapFile{Data: []byte(`{{define "page:title"}}Users{{end}}{{define "page:content"}}<tbody>{{template "users:rows" .Users}}</tbody>{{end}}{{define "users:rows"}}{{range .}}<tr><td>{{.Name}}</td><td>{{.Email}}</td></tr>{{end}}{{end}}`)},
	}

	renderer, err := newHTMLRenderer(templateFS, "base.tmpl", "partials/*.tmpl")
	if err != nil {
		t.Fatal(err)
	}

	app := &application{logger: slog.New(slog.DiscardHandler), html: renderer}
	return app.routes(fstest.MapFS{"placeholder": &fstest.MapFile{Data: []byte("ok")}})
}

func TestApplicationRoutes(t *testing.T) {
	handler := newTestHandler(t)

	tests := []struct {
		name       string
		path       string
		headers    map[string]string
		wantStatus int
		contains   []string
		excludes   []string
	}{
		{name: "home page", path: "/", wantStatus: http.StatusOK, contains: []string{"<!doctype html>", "Wanna see a cute gopher?"}},
		{name: "gopher partial", path: "/gopher", wantStatus: http.StatusOK, contains: []string{`alt="Gopher"`, `width="100"`}, excludes: []string{"<!doctype html>"}},
		{name: "users page", path: "/users", wantStatus: http.StatusOK, contains: []string{"<!doctype html>", "Alice Madsen", "Leo Reynolds"}},
		{name: "browser search gets full page", path: "/users/search?query=Leo", wantStatus: http.StatusOK, contains: []string{"<!doctype html>", "Leo Reynolds"}, excludes: []string{"Alice Madsen"}},
		{name: "htmx search gets rows only", path: "/users/search?query=alice", headers: map[string]string{"HX-Request": "true"}, wantStatus: http.StatusOK, contains: []string{"Alice Madsen"}, excludes: []string{"<!doctype html>", "Theo Thatcher"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
			for _, value := range tt.contains {
				if !strings.Contains(rr.Body.String(), value) {
					t.Errorf("body does not contain %q: %s", value, rr.Body.String())
				}
			}
			for _, value := range tt.excludes {
				if strings.Contains(rr.Body.String(), value) {
					t.Errorf("body unexpectedly contains %q: %s", value, rr.Body.String())
				}
			}
			if !strings.Contains(rr.Header().Get("Vary"), "HX-Request") {
				t.Errorf("Vary header = %q, want HX-Request", rr.Header().Get("Vary"))
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	t.Run("standard request", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		redirect(rr, req, "/profile", http.StatusSeeOther)
		if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/profile" {
			t.Fatalf("got status %d and Location %q", rr.Code, rr.Header().Get("Location"))
		}
	})

	t.Run("htmx request", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.Header.Set("HX-Request", "true")
		redirect(rr, req, "/profile", http.StatusSeeOther)
		if rr.Code != http.StatusNoContent || rr.Header().Get("HX-Redirect") != "/profile" {
			t.Fatalf("got status %d and HX-Redirect %q", rr.Code, rr.Header().Get("HX-Redirect"))
		}
	})
}
