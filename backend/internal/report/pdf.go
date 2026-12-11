package report

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
)

const (
	margin     = 15.0 // mm
	lineHeight = 5.0  // mm
)

// PDF renders the same content as Markdown as an A4 document.
func PDF(r Report) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(true, margin)
	pdf.AliasNbPages("{nb}")
	// The built-in fonts use the Windows-1252 code page, not UTF-8;
	// tr converts our UTF-8 strings so umlauts and "–" print correctly.
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-10)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(120, 120, 120)
		pdf.CellFormat(0, 5, tr(fmt.Sprintf("Zeitnachweis %s/%s · Seite %d/{nb}", r.Owner, r.Repo, pdf.PageNo())), "", 0, "C", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	})
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 10, tr("Zeitnachweis "+r.Owner+"/"+r.Repo), "", 1, "", false, 0, "")
	pdf.Ln(2)

	t := &table{pdf: pdf, tr: tr}
	t.cols([]float64{40, 140}, "LL")
	t.row(false, "", "Repository", "https://github.com/"+r.Owner+"/"+r.Repo)
	t.row(false, "", "Username", r.Owner)
	t.row(false, "", "Zeitraum", Period(r))
	t.row(false, "", "Erstellt am", r.Created.Format(dateFmt+" "+clockFmt))
	t.row(true, "", "Gesamtzeit", HM(r.Seconds))

	heading(pdf, tr, "Zeit pro Issue")
	t.cols([]float64{14, 92, 26, 22, 26}, "RLLRR")
	t.header("#", "Titel", "Status", "Sessions", "Zeit")
	for _, i := range r.Issues {
		t.row(false, i.URL, fmt.Sprint(i.Number), i.Title, StateDE(i.State), fmt.Sprint(i.Sessions), HM(i.Seconds))
	}
	t.row(true, "", "", "Summe", "", fmt.Sprint(len(r.Sessions)), HM(r.Seconds))

	heading(pdf, tr, "Summe pro Tag")
	t.cols([]float64{40, 26}, "LR")
	t.header("Datum", "Zeit")
	for _, d := range r.Days {
		t.row(false, "", DayDE(d.Date), HM(d.Seconds))
	}
	t.row(true, "", "Summe", HM(r.Seconds))

	heading(pdf, tr, "Alle Sessions")
	t.cols([]float64{22, 14, 14, 16, 50, 64}, "LLLRLL")
	t.header("Datum", "Start", "Ende", "Dauer", "Issue", "Notiz")
	for _, s := range r.Sessions {
		t.row(false, "", s.Start.Format(dateFmt), s.Start.Format(clockFmt), s.End.Format(clockFmt),
			HM(s.Seconds), fmt.Sprintf("#%d %s", s.Issue, s.Title), s.Note)
	}

	pdf.Ln(4)
	pdf.SetFont("Helvetica", "I", 8)
	pdf.MultiCell(0, 4, tr("Zeiten auf Minuten gerundet, Summen aus sekundengenauen Werten berechnet. Erstellt mit issuetime."), "", "", false)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func heading(pdf *fpdf.Fpdf, tr func(string) string, text string) {
	pdf.Ln(6)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.CellFormat(0, 8, tr(text), "", 1, "", false, 0, "")
}

// table draws bordered rows whose cells wrap long text onto several lines.
type table struct {
	pdf    *fpdf.Fpdf
	tr     func(string) string
	widths []float64
	aligns string
	head   []string
}

func (t *table) cols(widths []float64, aligns string) {
	t.widths, t.aligns, t.head = widths, aligns, nil
}

func (t *table) header(cells ...string) {
	t.head = cells
	t.draw(true, true, "", cells)
}

// row draws one row; link (if set) makes the second cell clickable.
func (t *table) row(bold bool, link string, cells ...string) {
	t.draw(bold, false, link, cells)
}

func (t *table) draw(bold, isHeader bool, link string, cells []string) {
	pdf := t.pdf
	style := ""
	if bold {
		style = "B"
	}
	pdf.SetFont("Helvetica", style, 9)

	lines := make([][]string, len(cells))
	n := 1
	for i, c := range cells {
		lines[i] = t.wrap(c, t.widths[i]-2)
		n = max(n, len(lines[i]))
	}
	h := float64(n)*lineHeight + 1

	// Break the page ourselves so a row is never split, and repeat the header.
	_, pageH := pdf.GetPageSize()
	if pdf.GetY()+h > pageH-margin-5 {
		pdf.AddPage()
		if !isHeader && t.head != nil {
			t.draw(true, true, "", t.head)
			pdf.SetFont("Helvetica", style, 9)
		}
	}

	x, y := margin, pdf.GetY()
	if isHeader {
		pdf.SetFillColor(230, 233, 238)
	}
	for i, w := range t.widths {
		if isHeader {
			pdf.Rect(x, y, w, h, "FD")
		} else {
			pdf.Rect(x, y, w, h, "D")
		}
		for li, line := range lines[i] {
			pdf.SetXY(x+1, y+0.5+float64(li)*lineHeight)
			pdf.CellFormat(w-2, lineHeight, t.tr(line), "", 0, string(t.aligns[i]), false, 0, "")
		}
		if i == 1 && link != "" {
			pdf.LinkString(x, y, w, h, link)
		}
		x += w
	}
	pdf.SetXY(margin, y+h)
}

// wrap splits text into lines that fit width (mm) in the current font.
func (t *table) wrap(text string, width float64) []string {
	fits := func(s string) bool { return t.pdf.GetStringWidth(t.tr(s)) <= width }
	var out []string
	line := ""
	for _, word := range strings.Fields(text) {
		candidate := strings.TrimSpace(line + " " + word)
		if fits(candidate) {
			line = candidate
			continue
		}
		if line != "" {
			out = append(out, line)
		}
		// A single word wider than the cell is cut rune by rune.
		line = ""
		for _, r := range word {
			if !fits(line + string(r)) && line != "" {
				out = append(out, line)
				line = ""
			}
			line += string(r)
		}
	}
	if line != "" || len(out) == 0 {
		out = append(out, line)
	}
	return out
}
