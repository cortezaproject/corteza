package knowledge

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// testPDF builds a PDF with one page per text, written in Helvetica.
func testPDF(pages ...string) []byte {
	var (
		buf     bytes.Buffer
		offsets []int
		obj     = func(body string) {
			offsets = append(offsets, buf.Len())
			fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
		}
	)
	buf.WriteString("%PDF-1.4\n")

	n := len(pages)
	kids := make([]string, n)
	for i := range pages {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	for i, text := range pages {
		stream := fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", text)
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", 5+2*i))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	}

	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return buf.Bytes()
}

// testDocx builds a Word file from paragraphs; a paragraph starting "# " is a
// Heading1.
func testDocx(t *testing.T, paras ...string) []byte {
	t.Helper()
	var body strings.Builder
	for _, p := range paras {
		style := ""
		if h, ok := strings.CutPrefix(p, "# "); ok {
			style, p = `<w:pPr><w:pStyle w:val="Heading1"/></w:pPr>`, h
		}
		fmt.Fprintf(&body, `<w:p>%s<w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, style, p)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>%s</w:body></w:document>`, body.String())
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFormatOf(t *testing.T) {
	cases := map[[2]string]Format{
		{"Notes.TXT", ""}:                      FormatText,
		{"readme.md", ""}:                      FormatMarkdown,
		{"data.csv", ""}:                       FormatCSV,
		{"page.htm", ""}:                       FormatHTML,
		{"terms.docx", ""}:                     FormatDocx,
		{"refunds.pdf", ""}:                    FormatPDF,
		{"upload", "application/pdf"}:          FormatPDF,
		{"upload", "text/html; charset=utf-8"}: FormatHTML,
		{"photo.png", "image/png"}:             "",
		{"old.doc", ""}:                        "",
	}
	for in, want := range cases {
		if got := FormatOf(in[0], in[1]); got != want {
			t.Errorf("FormatOf(%q, %q) = %q, want %q", in[0], in[1], got, want)
		}
	}
}

func TestExtract(t *testing.T) {
	t.Run("pdf gives each page its own section", func(t *testing.T) {
		doc, err := Extract(FormatPDF, testPDF("Refunds are paid within 14 days.", "Invoices are credited instead."))
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Sections) != 2 {
			t.Fatalf("sections = %d, want 2: %+v", len(doc.Sections), doc.Sections)
		}
		if doc.Sections[0].Ref != "p. 1" || !strings.Contains(doc.Sections[0].Text, "14 days") {
			t.Errorf("page 1 = %+v", doc.Sections[0])
		}
		if doc.Sections[1].Ref != "p. 2" || !strings.Contains(doc.Sections[1].Text, "credited") {
			t.Errorf("page 2 = %+v", doc.Sections[1])
		}
	})

	t.Run("a PDF without text is ErrNoText", func(t *testing.T) {
		if _, err := Extract(FormatPDF, testPDF("")); !errors.Is(err, ErrNoText) {
			t.Errorf("err = %v, want ErrNoText", err)
		}
	})

	t.Run("a page tree that loops back on itself ends", func(t *testing.T) {
		looped := bytes.Replace(testPDF("hello"), []byte("/Kids [4 0 R]"), []byte("/Kids [2 0 R]"), 1)
		done := make(chan error, 1)
		go func() {
			_, err := Extract(FormatPDF, looped)
			done <- err
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("extracting a PDF whose Kids point at their parent did not finish")
		}
	})

	t.Run("a truncated PDF is an error", func(t *testing.T) {
		_, err := Extract(FormatPDF, []byte("%PDF-1.4\n1 0 obj << /Type /Catalog"))
		if err == nil {
			t.Fatal("no error for a truncated PDF")
		}
	})

	t.Run("docx splits at heading paragraphs", func(t *testing.T) {
		doc, err := Extract(FormatDocx, testDocx(t, "Intro text.", "# Returns", "Items come back within 30 days.", "# Refunds", "Paid in 14 days."))
		if err != nil {
			t.Fatal(err)
		}
		want := []Section{
			{Text: "Intro text."},
			{Ref: "Returns", Heading: "Returns", Text: "Items come back within 30 days."},
			{Ref: "Refunds", Heading: "Refunds", Text: "Paid in 14 days."},
		}
		if fmt.Sprint(doc.Sections) != fmt.Sprint(want) {
			t.Errorf("sections =\n%+v\nwant\n%+v", doc.Sections, want)
		}
	})

	t.Run("markdown splits at headings, not inside code fences", func(t *testing.T) {
		doc, err := Extract(FormatMarkdown, []byte("# Policy\n\nIntro.\n\n## Refunds\n\nPaid in 14 days.\n\n```\n# not a heading\n```\n"))
		if err != nil {
			t.Fatal(err)
		}
		if doc.Title != "Policy" {
			t.Errorf("title = %q", doc.Title)
		}
		if len(doc.Sections) != 2 || doc.Sections[1].Heading != "Refunds" || !strings.Contains(doc.Sections[1].Text, "# not a heading") {
			t.Errorf("sections = %+v", doc.Sections)
		}
	})

	t.Run("html keeps content and drops scripts and chrome", func(t *testing.T) {
		page := `<html><head><title>Returns</title><script>var secret = 1</script></head><body>
			<nav>Home | Shop</nav><h1>Returns</h1><p>Send items back within <b>30 days</b>.</p>
			<h2>Refunds</h2><ul><li>Paid in 14 days</li><li>To the original card</li></ul><footer>© Shop</footer></body></html>`
		doc, err := Extract(FormatHTML, []byte(page))
		if err != nil {
			t.Fatal(err)
		}
		all := fmt.Sprint(doc.Sections)
		for _, gone := range []string{"secret", "Home | Shop", "© Shop"} {
			if strings.Contains(all, gone) {
				t.Errorf("%q should be left out: %s", gone, all)
			}
		}
		if doc.Title != "Returns" || len(doc.Sections) != 2 {
			t.Fatalf("doc = %+v", doc)
		}
		if doc.Sections[0].Text != "Send items back within 30 days." {
			t.Errorf("returns text = %q", doc.Sections[0].Text)
		}
		if doc.Sections[1].Text != "Paid in 14 days\n\nTo the original card" {
			t.Errorf("refunds text = %q", doc.Sections[1].Text)
		}
	})

	t.Run("csv names each value's column", func(t *testing.T) {
		doc, err := Extract(FormatCSV, []byte("\xef\xbb\xbfSKU,Name,Price\nA1,Kettle,30\nB2,,12\n"))
		if err != nil {
			t.Fatal(err)
		}
		want := "SKU: A1; Name: Kettle; Price: 30\n\nSKU: B2; Price: 12"
		if len(doc.Sections) != 1 || doc.Sections[0].Text != want || doc.Sections[0].Ref != "rows 1–2" {
			t.Errorf("sections = %+v", doc.Sections)
		}
	})

	t.Run("unknown formats are refused", func(t *testing.T) {
		if _, err := Extract("xls", []byte("x")); !errors.Is(err, ErrUnsupported) {
			t.Errorf("err = %v", err)
		}
	})
}

func words(n int, prefix string) string {
	w := make([]string, n)
	for i := range w {
		w[i] = fmt.Sprintf("%s%d", prefix, i)
	}
	return strings.Join(w, " ")
}

func TestChunk(t *testing.T) {
	t.Run("short sections are one passage each and keep their ref", func(t *testing.T) {
		got := Chunk(Document{Sections: []Section{
			{Ref: "p. 1", Text: "one two"},
			{Ref: "p. 2", Heading: "H", Text: "three\n\nfour"},
		}}, 10)
		want := []Passage{{Ref: "p. 1", Text: "one two"}, {Ref: "p. 2", Heading: "H", Text: "three\nfour"}}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("paragraphs break at their ends and carry an overlap", func(t *testing.T) {
		text := words(8, "a") + "\n\n" + words(8, "b")
		got := Chunk(Document{Sections: []Section{{Text: text}}}, 10)
		if len(got) != 2 {
			t.Fatalf("passages = %d: %+v", len(got), got)
		}
		if got[0].Text != words(8, "a") {
			t.Errorf("first = %q", got[0].Text)
		}
		// size 10 → overlap 2: the last two words of the first open the second
		if got[1].Text != "a6 a7\n"+words(8, "b") {
			t.Errorf("second = %q", got[1].Text)
		}
	})

	t.Run("a long paragraph breaks between words and loses nothing", func(t *testing.T) {
		got := Chunk(Document{Sections: []Section{{Text: words(25, "w")}}}, 10)
		seen := map[string]bool{}
		for _, p := range got {
			if n := len(strings.Fields(p.Text)); n > 10 {
				t.Errorf("passage of %d words: %q", n, p.Text)
			}
			for _, w := range strings.Fields(p.Text) {
				seen[w] = true
			}
		}
		if len(seen) != 25 {
			t.Errorf("words kept = %d, want 25", len(seen))
		}
	})

	t.Run("a section's overlap never becomes a passage of its own", func(t *testing.T) {
		got := Chunk(Document{Sections: []Section{{Text: words(10, "w")}}}, 10)
		if len(got) != 1 {
			t.Errorf("passages = %+v", got)
		}
	})
}

func TestTerms(t *testing.T) {
	got := strings.Join(Terms("The Café's čevapčiči cost 12,50 € — what IS it? Refunds, policies, boxes, status, class, bus"), " ")
	if got != "cafe s cevapcici cost 12 50 refund policy box status class bus" {
		t.Errorf("terms = %q", got)
	}
}

func TestIndexSearch(t *testing.T) {
	corpus := []string{
		1: "Refunds are paid within 14 days of the return arriving at the warehouse.",
		2: "Orders paid by invoice are credited to the account instead of refunded.",
		3: "Our warehouse is open Monday to Friday.",
		4: "Shipping is free above 50 euros. Shipping takes 3 days. Express shipping costs extra.",
		5: "Refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refund refunds",
	}
	var (
		ids   []uint64
		texts []string
	)
	for id, text := range corpus {
		if text != "" {
			ids, texts = append(ids, uint64(id)), append(texts, text)
		}
	}
	ix := NewIndex(ids, texts)

	order := func(q string, limit int) string {
		var out []string
		for _, h := range ix.Search(q, limit) {
			out = append(out, fmt.Sprint(h.ID))
		}
		return strings.Join(out, ",")
	}

	if got := order("how long until refunds are paid", 3); got != "1,5,2" {
		t.Errorf("refunds order = %s, want 1,5,2", got)
	}
	if got := order("shipping", 5); got != "4" {
		t.Errorf("shipping = %s, want 4", got)
	}
	if got := order("WAREHOUSE", 5); got != "3,1" {
		t.Errorf("warehouse = %s, want 3,1 (the shorter passage first)", got)
	}
	if got := order("the and of", 5); got != "" {
		t.Errorf("stopwords alone matched %s", got)
	}
	// alone, the passage that repeats the term wins; next to a second term
	// (above) the repetition saturates and the passage holding both wins
	if got := order("refunds", 1); got != "5" {
		t.Errorf("limit 1 = %s, want 5", got)
	}
	if hits := (*Index)(nil).Search("x", 3); hits != nil {
		t.Errorf("nil index = %v", hits)
	}
}

func TestIndexSearchWith(t *testing.T) {
	ix := NewIndex([]uint64{10, 11}, []string{
		"Refunds are paid within 14 days.",
		"Our warehouse is open Monday to Friday.",
	})
	extra := []string{
		"Notes: refund approved for the broken kettle",
		"Notes: delivered",
	}

	hits := ix.SearchWith("kettle refund", 5, extra)
	if len(hits) != 2 {
		t.Fatalf("hits = %+v, want the record and the passage", hits)
	}
	if !hits[0].Extra || hits[0].ID != 0 {
		t.Errorf("first = %+v, want extra text 0 (it holds both words)", hits[0])
	}
	if hits[1].Extra || hits[1].ID != 10 {
		t.Errorf("second = %+v, want passage 10", hits[1])
	}

	// a term only an extra text holds still counts toward its rarity
	if hits := ix.SearchWith("kettle", 5, extra); len(hits) != 1 || !hits[0].Extra {
		t.Errorf("kettle = %+v, want only the extra text", hits)
	}
	if hits := (*Index)(nil).SearchWith("kettle", 5, extra); len(hits) != 1 || !hits[0].Extra {
		t.Errorf("nil index with extras = %+v", hits)
	}
	if hits := ix.SearchWith("monday", 5, nil); len(hits) != 1 || hits[0].ID != 11 {
		t.Errorf("no extras = %+v, want passage 11", hits)
	}
}

func TestQueryWords(t *testing.T) {
	got := strings.Join(QueryWords("How long do the Refunds take? refund, Café 14-day"), " ")
	if want := "long refund take café 14 day"; got != want {
		t.Errorf("QueryWords = %q, want %q", got, want)
	}
	if got := QueryWords("the and of"); got != nil {
		t.Errorf("stopwords alone = %v", got)
	}
}
