package report

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/go-pdf/fpdf"

	"issuetime/internal/store"
)

func TestPDF(t *testing.T) {
	b, err := PDF(sample())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatalf("not a PDF: %q", b[:10])
	}
	// KEEP_PDF=/path/x.pdf go test ./... writes the file to look at it.
	if p := os.Getenv("KEEP_PDF"); p != "" {
		os.WriteFile(p, b, 0o644)
	}
}

// Many sessions with long notes force page breaks and line wrapping.
func TestPDFLong(t *testing.T) {
	var entries []store.Entry
	for i := range 80 {
		day := fmt.Sprintf("2026-11-%02d", i%28+1)
		entries = append(entries, entry(int64(i), i%5+1, day+" 09:00:00", day+" 10:00:00",
			strings.Repeat("Sehr lange Notiz über Änderungen ", 6)+"https://example.com/ein/sehr/langer/link/ohne/leerzeichen/dazwischen"))
	}
	b, err := PDF(Build("me", "proj", entries, nil, vienna, at("2026-12-03 09:15:00")))
	if err != nil {
		t.Fatal(err)
	}
	if p := os.Getenv("KEEP_PDF_LONG"); p != "" {
		os.WriteFile(p, b, 0o644)
	}
	if n := bytes.Count(b, []byte("/Type /Page\n")); n < 3 {
		t.Errorf("pages = %d, want several", n)
	}
}

func TestWrap(t *testing.T) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetFont("Helvetica", "", 9)
	tb := &table{pdf: pdf, tr: pdf.UnicodeTranslatorFromDescriptor("")}
	lines := tb.wrap("eins zwei drei vier fünf sechs sieben acht neun zehn", 30)
	if len(lines) < 2 {
		t.Errorf("expected wrapping, got %q", lines)
	}
	if got := strings.Join(lines, " "); got != "eins zwei drei vier fünf sechs sieben acht neun zehn" {
		t.Errorf("wrap lost text: %q", got)
	}
	if got := tb.wrap("", 30); len(got) != 1 || got[0] != "" {
		t.Errorf("empty wrap = %q", got)
	}
}
