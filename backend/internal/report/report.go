// Package report turns time entries into sums (per issue, per day) and
// renders them as Markdown and PDF.
package report

import (
	"fmt"
	"sort"
	"time"

	"issuetime/internal/store"
)

// IssueInfo is what the report needs to know about an issue from GitHub.
type IssueInfo struct {
	Title, State, URL string
	PR                bool
}

type Session struct {
	ID      int64     `json:"id"`
	Issue   int       `json:"issue_number"`
	PR      bool      `json:"pr"`
	Title   string    `json:"issue_title"`
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
	Seconds int64     `json:"seconds"`
	Note    string    `json:"note"`
}

type IssueSum struct {
	Number   int    `json:"number"`
	PR       bool   `json:"pr"`
	Title    string `json:"title"`
	State    string `json:"state"`
	URL      string `json:"url"`
	Sessions int    `json:"sessions"`
	Seconds  int64  `json:"seconds"`
}

type DaySum struct {
	Date    string `json:"date"` // YYYY-MM-DD in the report's time zone
	Seconds int64  `json:"seconds"`
}

type Report struct {
	Owner    string     `json:"owner"`
	Repo     string     `json:"repo"`
	From     time.Time  `json:"from"`
	To       time.Time  `json:"to"`
	Created  time.Time  `json:"created"`
	Seconds  int64      `json:"seconds"`
	Issues   []IssueSum `json:"issues"`
	Days     []DaySum   `json:"days"`
	Sessions []Session  `json:"sessions"`
}

// Build sums up all finished entries. Running entries are left out, so the
// report only contains completed work. Times are converted to loc.
func Build(owner, repo string, entries []store.Entry, issues map[int]IssueInfo, loc *time.Location, now time.Time) Report {
	r := Report{Owner: owner, Repo: repo, Created: now.In(loc),
		Issues: []IssueSum{}, Days: []DaySum{}, Sessions: []Session{}}
	byIssue := map[int]*IssueSum{}
	byDay := map[string]int64{}

	for _, e := range entries {
		if e.EndedAt == nil {
			continue
		}
		// Whole seconds only, so every sum below adds up exactly.
		start := e.StartedAt.In(loc).Truncate(time.Second)
		end := e.EndedAt.In(loc).Truncate(time.Second)
		secs := int64(end.Sub(start) / time.Second)

		sum, ok := byIssue[e.IssueNumber]
		if !ok {
			info, found := issues[e.IssueNumber]
			if !found {
				info = IssueInfo{Title: e.IssueTitle, State: "unbekannt",
					URL: fmt.Sprintf("https://github.com/%s/%s/issues/%d", owner, repo, e.IssueNumber)}
			}
			sum = &IssueSum{Number: e.IssueNumber, PR: info.PR, Title: info.Title, State: info.State, URL: info.URL}
			byIssue[e.IssueNumber] = sum
		}
		sum.Sessions++
		sum.Seconds += secs
		r.Seconds += secs

		// A session over midnight counts for both days.
		for cur := start; cur.Before(end); {
			y, m, d := cur.Date()
			next := time.Date(y, m, d+1, 0, 0, 0, 0, loc)
			if end.Before(next) {
				next = end
			}
			byDay[cur.Format("2006-01-02")] += int64(next.Sub(cur) / time.Second)
			cur = next
		}

		r.Sessions = append(r.Sessions, Session{ID: e.ID, Issue: e.IssueNumber, PR: sum.PR, Title: sum.Title,
			Start: start, End: end, Seconds: secs, Note: e.Note})
		if r.From.IsZero() || start.Before(r.From) {
			r.From = start
		}
		if end.After(r.To) {
			r.To = end
		}
	}

	for _, s := range byIssue {
		r.Issues = append(r.Issues, *s)
	}
	sort.Slice(r.Issues, func(i, j int) bool { return r.Issues[i].Number < r.Issues[j].Number })
	for d, s := range byDay {
		r.Days = append(r.Days, DaySum{Date: d, Seconds: s})
	}
	sort.Slice(r.Days, func(i, j int) bool { return r.Days[i].Date < r.Days[j].Date })
	sort.SliceStable(r.Sessions, func(i, j int) bool { return r.Sessions[i].Start.Before(r.Sessions[j].Start) })
	return r
}

// Ref is "#12" for an issue and "PR #12" for a pull request.
func Ref(number int, pr bool) string {
	if pr {
		return fmt.Sprintf("PR #%d", number)
	}
	return fmt.Sprintf("#%d", number)
}

// HM formats seconds as hh:mm, rounded to the nearest minute.
func HM(seconds int64) string {
	m := (seconds + 30) / 60
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}
