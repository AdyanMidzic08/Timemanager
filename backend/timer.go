package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (s *server) getTimer(w http.ResponseWriter, r *http.Request) {
	e, err := s.store.Running(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e) // nil encodes as JSON null
}

func (s *server) startTimer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Owner       string `json:"owner"`
		Repo        string `json:"repo"`
		IssueNumber int    `json:"issue_number"`
		IssueTitle  string `json:"issue_title"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if strings.TrimSpace(in.Owner) == "" || strings.TrimSpace(in.Repo) == "" || in.IssueNumber <= 0 {
		writeErr(w, badRequest("owner, repo und issue_number sind Pflicht"))
		return
	}
	e, err := s.store.Start(r.Context(), in.Owner, in.Repo, in.IssueNumber, in.IssueTitle)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (s *server) stopTimer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Note string `json:"note"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	e, err := s.store.Stop(r.Context(), strings.TrimSpace(in.Note))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *server) listEntries(w http.ResponseWriter, r *http.Request) {
	entries, err := s.store.Entries(r.Context(), r.PathValue("owner"), r.PathValue("repo"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (s *server) updateEntry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, badRequest("ungültige id"))
		return
	}
	var in struct {
		StartedAt time.Time  `json:"started_at"`
		EndedAt   *time.Time `json:"ended_at"`
		Note      string     `json:"note"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if in.StartedAt.IsZero() || (in.EndedAt != nil && in.EndedAt.Before(in.StartedAt)) {
		writeErr(w, badRequest("Ende muss nach dem Start liegen"))
		return
	}
	e, err := s.store.UpdateEntry(r.Context(), id, in.StartedAt, in.EndedAt, strings.TrimSpace(in.Note))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *server) deleteEntry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, badRequest("ungültige id"))
		return
	}
	if err := s.store.DeleteEntry(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
