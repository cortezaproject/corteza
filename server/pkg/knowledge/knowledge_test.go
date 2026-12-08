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
	return buildPDF(func(add func(string) int) string {
		return fmt.Sprintf("<< /Font << /F1 %d 0 R >> >>", add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"))
	}, func(text string) string {
		return fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", text)
	}, pages...)
}

// testCIDPDF builds a PDF with one page per text, written the way Word and
// browsers write it: a Type0 font with Identity-H encoding, its glyphs named
// by two-byte codes that only the font's ToUnicode map turns back into text.
func testCIDPDF(pages ...string) []byte {
	codes := map[rune]int{}
	var order []rune
	for _, p := range pages {
		for _, r := range p {
			if _, ok := codes[r]; !ok {
				order = append(order, r)
				codes[r] = len(order)
			}
		}
	}
	return buildPDF(func(add func(string) int) string {
		var cmap strings.Builder
		cmap.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n" +
			"/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n" +
			"/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n" +
			"1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
		fmt.Fprintf(&cmap, "%d beginbfchar\n", len(order))
		for _, r := range order {
			fmt.Fprintf(&cmap, "<%04X> <%04X>\n", codes[r], r)
		}
		cmap.WriteString("endbfchar\nendcmap\nCMapName currentdict /CMap defineresource pop\nend\nend")

		toUnicode := add(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", cmap.Len(), cmap.String()))
		descriptor := add("<< /Type /FontDescriptor /FontName /ArialMT /Flags 32 /FontBBox [0 -200 1000 900] /ItalicAngle 0 /Ascent 900 /Descent -200 /CapHeight 700 /StemV 80 >>")
		cid := add(fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /ArialMT /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /DW 500 /CIDToGIDMap /Identity >>", descriptor))
		font := add(fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /ArialMT /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>", cid, toUnicode))
		return fmt.Sprintf("<< /Font << /F1 %d 0 R >> >>", font)
	}, func(text string) string {
		var hex strings.Builder
		for _, r := range text {
			fmt.Fprintf(&hex, "%04X", codes[r])
		}
		return fmt.Sprintf("BT /F1 12 Tf 72 720 Td <%s> Tj ET", hex.String())
	}, pages...)
}

// testScanPDF builds a PDF of pages that only draw a picture, the way a
// scanner writes one.
func testScanPDF(pages int) []byte {
	texts := make([]string, pages)
	return buildPDF(func(add func(string) int) string {
		pixel := "\x80"
		return fmt.Sprintf("<< /XObject << /Im1 %d 0 R >> >>", add(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n%s\nendstream", pixel)))
	}, func(string) string {
		return "q 612 0 0 792 0 0 cm /Im1 Do Q"
	}, texts...)
}

// testFormPDF builds a PDF with one page per text, the text drawn inside a
// form XObject the page places, the way templating and stamping tools write
// invoices and tickets.
func testFormPDF(pages ...string) []byte {
	forms := map[string]int{}
	return buildPDF(func(add func(string) int) string {
		font := add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
		var names []string
		for i, text := range pages {
			stream := fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", text)
			n := add(fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 612 792] /Resources << /Font << /F1 %d 0 R >> >> /Length %d >>\nstream\n%s\nendstream", font, len(stream), stream))
			forms[text] = i + 1
			names = append(names, fmt.Sprintf("/Xf%d %d 0 R", i+1, n))
		}
		return fmt.Sprintf("<< /XObject << %s >> >>", strings.Join(names, " "))
	}, func(text string) string {
		return fmt.Sprintf("q 1 0 0 1 0 0 cm /Xf%d Do Q", forms[text])
	}, pages...)
}

// buildPDF writes a PDF of one page per text: resources adds the objects the
// pages share and returns their resource dictionary, content writes a page's
// content stream. The objects are numbered in the order they are added: the
// catalog, the page tree, the shared objects, then each page and its content.
func buildPDF(resources func(add func(string) int) string, content func(string) string, pages ...string) []byte {
	var objs []string
	add := func(body string) int {
		objs = append(objs, body)
		return len(objs)
	}

	catalog, tree := add(""), add("")
	res := resources(add)
	kids := make([]string, len(pages))
	for i, text := range pages {
		page := add("")
		stream := content(text)
		body := add(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
		objs[page-1] = fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 612 792] /Resources %s /Contents %d 0 R >>", tree, res, body)
		kids[i] = fmt.Sprintf("%d 0 R", page)
	}
	objs[catalog-1] = fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R >>", tree)
	objs[tree-1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages))

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, body := range objs {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, catalog, xref)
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

	t.Run("a PDF in an Identity-H font is read through its ToUnicode map", func(t *testing.T) {
		doc, err := Extract(FormatPDF, testCIDPDF("Refunds are paid within 14 days.", "Žiga's invoice is credited."))
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Sections) != 2 {
			t.Fatalf("sections = %d, want 2: %+v", len(doc.Sections), doc.Sections)
		}
		if !strings.Contains(doc.Sections[0].Text, "within 14 days") {
			t.Errorf("page 1 = %q", doc.Sections[0].Text)
		}
		if doc.Sections[1].Ref != "p. 2" || !strings.Contains(doc.Sections[1].Text, "Žiga's invoice") {
			t.Errorf("page 2 = %+v", doc.Sections[1])
		}
	})

	t.Run("text drawn inside a form XObject is read", func(t *testing.T) {
		doc, err := Extract(FormatPDF, testFormPDF("Ticket 4471, row F, seat 12.", "Doors open at 19:00."))
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Sections) != 2 {
			t.Fatalf("sections = %d, want 2: %+v", len(doc.Sections), doc.Sections)
		}
		if !strings.Contains(doc.Sections[0].Text, "row F, seat 12") {
			t.Errorf("page 1 = %q", doc.Sections[0].Text)
		}
		if doc.Sections[1].Ref != "p. 2" || !strings.Contains(doc.Sections[1].Text, "Doors open") {
			t.Errorf("page 2 = %+v", doc.Sections[1])
		}
	})

	t.Run("a scan, pages that only draw a picture, is ErrNoText", func(t *testing.T) {
		if _, err := Extract(FormatPDF, testScanPDF(3)); !errors.Is(err, ErrNoText) {
			t.Errorf("err = %v, want ErrNoText", err)
		}
	})

	t.Run("a file that is not a PDF is an error, not ErrNoText", func(t *testing.T) {
		_, err := Extract(FormatPDF, []byte("%PDF-1.4 this is not a PDF"))
		if err == nil || errors.Is(err, ErrNoText) {
			t.Errorf("err = %v, want a read error", err)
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
