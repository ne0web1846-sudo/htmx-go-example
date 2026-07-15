package main

import (
	"net/http"
	"net/url"
	"strings"
)

type user struct {
	Name     string
	Email    string
	IsGopher bool
}

type usersPageData struct {
	Query string
	Users []user
}

var users = []user{
	{Name: "Alice Madsen", Email: "alice.madsen@example.com", IsGopher: true},
	{Name: "Theo Thatcher", Email: "theo.thatcher@example.com", IsGopher: true},
	{Name: "Maxwell Albright", Email: "maxwell.albright@example.com"},
	{Name: "Ruby Thompson", Email: "ruby.thompson@example.com"},
	{Name: "Leona Rowan", Email: "leona.rowan@example.com"},
	{Name: "Alicia Lennox", Email: "alicia.lennox@example.com", IsGopher: true},
	{Name: "Ruben Mason", Email: "ruben.mason@example.com"},
	{Name: "Leo Reynolds", Email: "leo.reynolds@example.com"},
	{Name: "Max Lester", Email: "max.lester@example.com", IsGopher: true},
	{Name: "Theodore Allister", Email: "theodore.allister@example.com"},
}

func (app *application) home(w http.ResponseWriter, _ *http.Request) {
	app.render(w, http.StatusOK, nil, "base", "pages/home.tmpl")
}

func (app *application) gopher(w http.ResponseWriter, _ *http.Request) {
	app.render(w, http.StatusOK, 100, "partial:image:gopher")
}

func (app *application) listUsers(w http.ResponseWriter, _ *http.Request) {
	data := usersPageData{Users: users}
	app.render(w, http.StatusOK, data, "base", "pages/users.tmpl")
}

func (app *application) searchUsers(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.FormValue("query"))
	matches := filterUsers(query)
	templateName := "base"
	data := any(usersPageData{Query: query, Users: matches})
	if isHTMXRequest(r) {
		templateName = "users:rows"
		data = matches
	}
	app.render(w, http.StatusOK, data, templateName, "pages/users.tmpl")
}

func filterUsers(query string) []user {
	if query == "" {
		return users
	}
	query = strings.ToLower(query)
	matches := make([]user, 0)
	for _, candidate := range users {
		if strings.Contains(strings.ToLower(candidate.Name), query) || strings.Contains(strings.ToLower(candidate.Email), query) {
			matches = append(matches, candidate)
		}
	}
	return matches
}

func (app *application) render(w http.ResponseWriter, status int, data any, templateName string, files ...string) {
	if err := app.html.render(w, status, data, templateName, files...); err != nil {
		app.logger.Error("render response", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}

func isHTMXRequest(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

func redirect(w http.ResponseWriter, r *http.Request, target string, code int) {
	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, target, code)
}

func browserURL(r *http.Request) (*url.URL, error) {
	if current := r.Header.Get("HX-Current-URL"); current != "" {
		return url.Parse(current)
	}
	return r.URL, nil
}
