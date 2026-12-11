package main

import (
	"context"
	"log"
	"net/http"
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
			infos[i.Number] = report.IssueInfo{Title: i.Title, State: i.State, URL: i.HTMLURL}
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
