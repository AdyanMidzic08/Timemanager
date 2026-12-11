package report

import (
	"strings"
	"testing"

	"issuetime/internal/store"
)

func sample() Report {
	entries := []store.Entry{
		entry(1, 7, "2026-12-01 09:00:00", "2026-12-01 10:30:00", "a | b\nc"),
		entry(2, 3, "2026-12-01 23:30:00", "2026-12-02 00:45:00", ""),
	}
	issues := map[int]IssueInfo{
		7: {Title: "Login [v2]", State: "closed", URL: "https://github.com/me/proj/issues/7"},
		3: {Title: "Bug", State: "open", URL: "https://github.com/me/proj/pull/3", PR: true},
	}
	return Build("me", "proj", entries, issues, vienna, at("2026-12-03 09:15:00"))
}

func TestMarkdown(t *testing.T) {
	md := Markdown(sample())
	for _, want := range []string{
		"# Zeitnachweis me/proj",
		"| Zeitraum | 01.12.2026 – 02.12.2026 |",
		"| Erstellt am | 03.12.2026 09:15 |",
		"| Gesamtzeit | **02:45** |",
		"| PR #3 | [Bug](https://github.com/me/proj/pull/3) | offen | 1 | 01:15 |",
		`| #7 | [Login \[v2\]](https://github.com/me/proj/issues/7) | geschlossen | 1 | 01:30 |`,
		"| | **Summe** | | **2** | **02:45** |",
		"| 01.12.2026 | 02:00 |",
		"| 02.12.2026 | 00:45 |",
		`| 01.12.2026 | 09:00 | 10:30 | 01:30 | #7 Login \[v2\] | a \| b c |`,
		"| 01.12.2026 | 23:30 | 00:45 | 01:15 | PR #3 Bug |  |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing line %q in:\n%s", want, md)
		}
	}
}

func TestMarkdownEmpty(t *testing.T) {
	md := Markdown(Build("me", "proj", nil, nil, vienna, at("2026-12-03 09:15:00")))
	if !strings.Contains(md, "| Zeitraum | keine Sessions |") || !strings.Contains(md, "**00:00**") {
		t.Errorf("unexpected empty report:\n%s", md)
	}
}
