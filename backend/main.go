package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"issuetime/internal/github"
	"issuetime/internal/store"
)

// server bundles the dependencies every handler needs. Handlers are methods
// on it, so there are no global variables.
type server struct {
	db         *pgxpool.Pool
	store      *store.Store
	gh         *github.Client
	loc        *time.Location
	reportPath string
}

func main() {
	// A pool (instead of a single connection) is safe to share between all
	// HTTP handlers, which net/http runs concurrently in separate goroutines.
	db, err := pgxpool.New(context.Background(), mustEnv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	st := store.New(db)
	if err := st.Migrate(context.Background()); err != nil {
		log.Fatal(err)
	}

	loc, err := time.LoadLocation(envOr("TZ", "Europe/Vienna"))
	if err != nil {
		log.Fatal(err)
	}
	if os.Getenv("GITHUB_TOKEN") == "" {
		log.Println("warning: GITHUB_TOKEN not set, only public data and 60 requests/hour")
	}
	s := &server{
		db:         db,
		store:      st,
		gh:         github.New(os.Getenv("GITHUB_TOKEN")),
		loc:        loc,
		reportPath: envOr("REPORT_PATH", "docs/zeitnachweis.md"),
	}

	addr := ":" + envOr("PORT", "8080")
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, s.routes(envOr("STATIC_DIR", "./static"))))
}

func (s *server) routes(staticDir string) http.Handler {
	mux := http.NewServeMux()
	// Since Go 1.22 a pattern may start with the HTTP method and contain
	// {wildcards}, read in the handler with r.PathValue("name").
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/users/{user}/repos", s.listRepos)
	mux.HandleFunc("GET /api/search/repos", s.searchRepos)
	mux.HandleFunc("GET /api/orgs", s.listOrgs)
	mux.HandleFunc("GET /api/orgs/{org}/repos", s.listOrgRepos)
	mux.HandleFunc("GET /api/repos/{owner}/{repo}/issues", s.listIssues)
	mux.HandleFunc("GET /api/repos/{owner}/{repo}/entries", s.listEntries)
	mux.HandleFunc("GET /api/repos/{owner}/{repo}/stats", s.stats)
	mux.HandleFunc("POST /api/repos/{owner}/{repo}/report", s.commitReport)
	mux.HandleFunc("GET /api/repos/{owner}/{repo}/report.pdf", s.reportPDF)
	mux.HandleFunc("GET /api/timer", s.getTimer)
	mux.HandleFunc("POST /api/timer/start", s.startTimer)
	mux.HandleFunc("POST /api/timer/stop", s.stopTimer)
	mux.HandleFunc("PATCH /api/entries/{id}", s.updateEntry)
	mux.HandleFunc("DELETE /api/entries/{id}", s.deleteEntry)
	// Everything that is not /api/... is the built Vue app.
	mux.Handle("/", http.FileServer(http.Dir(staticDir)))
	return mux
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing env %s", key)
	}
	return v
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
