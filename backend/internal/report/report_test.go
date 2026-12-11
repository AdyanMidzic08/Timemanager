package report

import (
	"testing"
	"time"

	"issuetime/internal/store"
)

var vienna, _ = time.LoadLocation("Europe/Vienna")

// at builds a time in Vienna; tests stay readable as local wall-clock times.
func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, vienna)
	if err != nil {
		panic(err)
	}
	return t
}

func entry(id int64, issue int, start, end string, note string) store.Entry {
	e := store.Entry{ID: id, IssueNumber: issue, IssueTitle: "stored title", StartedAt: at(start), Note: note}
	if end != "" {
		t := at(end)
		e.EndedAt = &t
	}
	return e
}

func TestBuild(t *testing.T) {
	entries := []store.Entry{
		entry(1, 7, "2026-12-01 09:00:00", "2026-12-01 10:30:00", "setup"),
		entry(2, 3, "2026-12-01 23:30:00", "2026-12-02 00:45:00", "über Mitternacht"),
		entry(3, 7, "2026-12-02 14:00:00", "2026-12-02 14:20:30", ""),
		entry(4, 3, "2026-12-03 08:00:00", "", "läuft noch"), // running: excluded
	}
	issues := map[int]IssueInfo{7: {Title: "Login", State: "closed", URL: "https://x/7"}}
	now := at("2026-12-03 09:00:00")

	r := Build("me", "proj", entries, issues, vienna, now)

	if r.Seconds != 90*60+75*60+20*60+30 {
		t.Errorf("total = %d", r.Seconds)
	}
	if len(r.Sessions) != 3 {
		t.Fatalf("sessions = %d, want 3 (running excluded)", len(r.Sessions))
	}

	wantIssues := []IssueSum{
		{Number: 3, Title: "stored title", State: "unbekannt", URL: "https://github.com/me/proj/issues/3", Sessions: 1, Seconds: 75 * 60},
		{Number: 7, Title: "Login", State: "closed", URL: "https://x/7", Sessions: 2, Seconds: 110*60 + 30},
	}
	if len(r.Issues) != 2 || r.Issues[0] != wantIssues[0] || r.Issues[1] != wantIssues[1] {
		t.Errorf("issues = %+v", r.Issues)
	}

	// The midnight session is split: 30 min on the 1st, 45 min on the 2nd.
	wantDays := []DaySum{{"2026-12-01", 120 * 60}, {"2026-12-02", 65*60 + 30}}
	if len(r.Days) != 2 || r.Days[0] != wantDays[0] || r.Days[1] != wantDays[1] {
		t.Errorf("days = %+v", r.Days)
	}

	if !r.From.Equal(at("2026-12-01 09:00:00")) || !r.To.Equal(at("2026-12-02 14:20:30")) {
		t.Errorf("period = %v – %v", r.From, r.To)
	}
}

func TestBuildEmpty(t *testing.T) {
	r := Build("me", "proj", nil, nil, vienna, at("2026-12-03 09:00:00"))
	if r.Seconds != 0 || len(r.Issues) != 0 || len(r.Days) != 0 || !r.From.IsZero() {
		t.Errorf("empty report = %+v", r)
	}
}

func TestBuildDropsSubSecondNoise(t *testing.T) {
	start := at("2026-12-01 09:00:00").Add(900 * time.Millisecond)
	end := at("2026-12-01 09:00:10").Add(100 * time.Millisecond)
	e := store.Entry{IssueNumber: 1, StartedAt: start, EndedAt: &end}
	r := Build("me", "proj", []store.Entry{e}, nil, vienna, end)
	if r.Seconds != 10 {
		t.Errorf("total = %d, want 10", r.Seconds)
	}
}

func TestHM(t *testing.T) {
	for in, want := range map[int64]string{0: "00:00", 59: "00:01", 29: "00:00", 3600: "01:00", 36000 + 61: "10:01"} {
		if got := HM(in); got != want {
			t.Errorf("HM(%d) = %q, want %q", in, got, want)
		}
	}
}
