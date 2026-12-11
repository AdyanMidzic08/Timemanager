package report

import (
	"fmt"
	"strings"
)

const (
	dateFmt  = "02.01.2006"
	clockFmt = "15:04"
)

// Markdown renders the report as the zeitnachweis.md document.
func Markdown(r Report) string {
	var b strings.Builder
	// Fprintf writes formatted text into anything with a Write method,
	// here a strings.Builder, which grows efficiently without copying.
	p := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }

	p("# Zeitnachweis %s/%s", r.Owner, r.Repo)
	p("")
	p("| | |")
	p("|---|---|")
	p("| Repository | [%s/%s](https://github.com/%s/%s) |", r.Owner, r.Repo, r.Owner, r.Repo)
	p("| Username | %s |", r.Owner)
	p("| Zeitraum | %s |", Period(r))
	p("| Erstellt am | %s |", r.Created.Format(dateFmt+" "+clockFmt))
	p("| Gesamtzeit | **%s** |", HM(r.Seconds))

	p("")
	p("## Zeit pro Issue/PR")
	p("")
	p("| Nr. | Titel | Status | Sessions | Zeit |")
	p("|---|---|---|---:|---:|")
	for _, i := range r.Issues {
		p("| %s | [%s](%s) | %s | %d | %s |", Ref(i.Number, i.PR), cell(i.Title), i.URL, StateDE(i.State), i.Sessions, HM(i.Seconds))
	}
	p("| | **Summe** | | **%d** | **%s** |", len(r.Sessions), HM(r.Seconds))

	p("")
	p("## Summe pro Tag")
	p("")
	p("| Datum | Zeit |")
	p("|---|---:|")
	for _, d := range r.Days {
		p("| %s | %s |", DayDE(d.Date), HM(d.Seconds))
	}
	p("| **Summe** | **%s** |", HM(r.Seconds))

	p("")
	p("## Alle Sessions")
	p("")
	p("| Datum | Start | Ende | Dauer | Issue/PR | Notiz |")
	p("|---|---|---|---:|---|---|")
	for _, s := range r.Sessions {
		p("| %s | %s | %s | %s | %s %s | %s |", s.Start.Format(dateFmt), s.Start.Format(clockFmt),
			s.End.Format(clockFmt), HM(s.Seconds), Ref(s.Issue, s.PR), cell(s.Title), cell(s.Note))
	}

	p("")
	p("_Zeiten auf Minuten gerundet, Summen aus sekundengenauen Werten berechnet. Erstellt mit issuetime._")
	return b.String()
}

// Period is "von – bis" in German date format.
func Period(r Report) string {
	if r.From.IsZero() {
		return "keine Sessions"
	}
	return r.From.Format(dateFmt) + " – " + r.To.Format(dateFmt)
}

// DayDE turns YYYY-MM-DD into DD.MM.YYYY.
func DayDE(iso string) string {
	if len(iso) != 10 {
		return iso
	}
	return iso[8:10] + "." + iso[5:7] + "." + iso[0:4]
}

func StateDE(state string) string {
	switch state {
	case "open":
		return "offen"
	case "closed":
		return "geschlossen"
	}
	return state
}

// cell keeps user text from breaking the table or link syntax.
var cell = strings.NewReplacer("|", `\|`, "[", `\[`, "]", `\]`, "\r", "", "\n", " ").Replace
