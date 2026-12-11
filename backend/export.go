package main

import (
	"context"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"issuetime/internal/report"
)

// buildReport loads the entries and the current issue titles/states.
// If GitHub is unreachable the report still works, with stored titles.
func (s *server) buildReport(ctx context.Context, owner, repo string) (report.Report, error) {
	entries, err := s.store.Entries(ctx, owner, repo)
	if err != nil {
		return report.Report{}, err
	}
	infos := map[int]report.IssueInfo{}
	if issues, err := s.gh.Issues(ctx, owner, repo, "all"); err != nil {
		log.Println("report: issues unavailable, using stored titles:", err)
	} else {
		for _, i := range issues {
			infos[i.Number] = report.IssueInfo{Title: i.Title, State: i.State, URL: i.HTMLURL, PR: i.IsPR}
		}
	}
	return report.Build(owner, repo, entries, infos, s.loc, time.Now()), nil
}

func (s *server) stats(w http.ResponseWriter, r *http.Request) {
	rep, err := s.buildReport(r.Context(), r.PathValue("owner"), r.PathValue("repo"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// Only plain relative paths like docs/zeitnachweis.md: no "..", no leading "/".
var validPath = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._/-]*$`)

func (s *server) commitReport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path string `json:"path"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	path := strings.TrimSpace(in.Path)
	if path == "" {
		path = s.reportPath
	}
	if !validPath.MatchString(path) || strings.Contains(path, "..") || strings.Contains(path, "//") {
		writeErr(w, badRequest("ungültiger Pfad (z. B. docs/zeitnachweis.md)"))
		return
	}
	if !s.gh.HasToken() {
		writeErr(w, badRequest("GITHUB_TOKEN fehlt in .env: ohne Token kann nichts committet werden"))
		return
	}

	owner, repo := r.PathValue("owner"), r.PathValue("repo")
	rep, err := s.buildReport(r.Context(), owner, repo)
	if err != nil {
		writeErr(w, err)
		return
	}
	commitURL, err := s.gh.PutFile(r.Context(), owner, repo, path, "docs: update time report", []byte(report.Markdown(rep)))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"commit_url": commitURL,
		"file_url":   "https://github.com/" + owner + "/" + repo + "/blob/HEAD/" + path,
	})
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func (s *server) reportPDF(w http.ResponseWriter, r *http.Request) {
	owner, repo := r.PathValue("owner"), r.PathValue("repo")
	rep, err := s.buildReport(r.Context(), owner, repo)
	if err != nil {
		writeErr(w, err)
		return
	}
	b, err := report.PDF(rep)
	if err != nil {
		writeErr(w, err)
		return
	}
	name := unsafeName.ReplaceAllString("zeitnachweis-"+owner+"-"+repo, "_") + ".pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(b)
}
