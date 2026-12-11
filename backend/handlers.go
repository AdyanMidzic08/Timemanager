package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"issuetime/internal/github"
)

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel() // runs when the function returns, however it returns
	if err := s.db.Ping(ctx); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) listRepos(w http.ResponseWriter, r *http.Request) {
	repos, err := s.gh.Repos(r.Context(), r.PathValue("user"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, repos)
}

func (s *server) listIssues(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	if state != "open" && state != "closed" && state != "all" {
		state = "open"
	}
	issues, err := s.gh.Issues(r.Context(), r.PathValue("owner"), r.PathValue("repo"), state)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, issues)
}

// badRequest marks errors caused by the client's input.
type badRequest string

func (e badRequest) Error() string { return string(e) }

// writeErr maps an error to a status code. errors.As checks whether err (or
// anything it wraps) has the given type, and if so fills the variable.
func writeErr(w http.ResponseWriter, err error) {
	var ghErr *github.Error
	var bad badRequest
	switch {
	case errors.As(err, &ghErr):
		writeJSON(w, ghErr.Status, map[string]string{"error": "GitHub: " + ghErr.Message})
	case errors.As(err, &bad):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": bad.Error()})
	default:
		log.Println("error:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "interner Fehler"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// readJSON decodes the request body into v and rejects unknown fields.
func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return badRequest("ungültiges JSON: " + err.Error())
	}
	return nil
}
