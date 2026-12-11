package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"issuetime/internal/github"
	"issuetime/internal/store"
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

func (s *server) listOrgs(w http.ResponseWriter, r *http.Request) {
	orgs, err := s.gh.Orgs(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if orgs == nil {
		orgs = []string{} // JSON [] instead of null
	}
	writeJSON(w, http.StatusOK, orgs)
}

func (s *server) listOrgRepos(w http.ResponseWriter, r *http.Request) {
	repos, err := s.gh.OrgRepos(r.Context(), r.PathValue("org"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, repos)
}

func (s *server) searchRepos(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 256 {
		writeErr(w, badRequest("Suchbegriff fehlt oder ist zu lang"))
		return
	}
	repos, err := s.gh.SearchRepos(r.Context(), q)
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
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "nicht gefunden"})
	// Class 23 = integrity constraint violation, e.g. a second running timer.
	case errors.As(err, &pgErr) && strings.HasPrefix(pgErr.Code, "23"):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Konflikt: " + pgErr.Message})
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
