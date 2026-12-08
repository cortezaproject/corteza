// Package knowledge turns documents into searchable passages and ranks them
// for a query with BM25. It reads bytes and returns text; it knows nothing of
// stores, permissions or where a document came from.
package knowledge

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"golang.org/x/net/html"
)

type (
	// Section is a run of text that shares one reference: a page of a PDF,
	// the part of a document under one heading, a block of CSV rows.
	Section struct {
		// Ref says where the text sits in its document ("p. 3", "rows 1–40").
		Ref string
		// Heading is the heading the text sits under, if any.
		Heading string
		Text    string
	}

	// Document is the text extracted from one file or page.
	Document struct {
		Title    string
		Sections []Section
	}
)

// Format is a kind of document Extract reads.
type Format string

const (
	FormatText     Format = "text"
	FormatMarkdown Format = "markdown"
	FormatCSV      Format = "csv"
	FormatHTML     Format = "html"
	FormatDocx     Format = "docx"
	FormatPDF      Format = "pdf"
)

var (
	// ErrUnsupported is returned for a format Extract does not read.
	ErrUnsupported = errors.New("knowledge: unsupported file type")
	// ErrNoText is returned when a document holds no text, such as a
	// scanned PDF.
	ErrNoText = errors.New("knowledge: no text found")
)

// csvRowsPerSection is how many CSV rows share one section.
const csvRowsPerSection = 40

// FormatOf names the format of a file from its name, falling back to its
// MIME type. It returns "" for a format Extract does not read.
func FormatOf(name, mime string) Format {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".text", ".log":
		return FormatText
	case ".md", ".markdown":
		return FormatMarkdown
	case ".csv":
		return FormatCSV
	case ".html", ".htm":
		return FormatHTML
	case ".docx":
		return FormatDocx
	case ".pdf":
		return FormatPDF
	}

	mime = strings.ToLower(strings.TrimSpace(strings.SplitN(mime, ";", 2)[0]))
	switch mime {
	case "text/plain":
		return FormatText
	case "text/markdown":
		return FormatMarkdown
	case "text/csv":
		return FormatCSV
	case "text/html", "application/xhtml+xml":
		return FormatHTML
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return FormatDocx
	case "application/pdf":
		return FormatPDF
	}
	return ""
}

// Extract reads a document's text. A document with no text returns ErrNoText.
func Extract(format Format, data []byte) (doc Document, err error) {
	switch format {
	case FormatText:
		doc = textDocument(string(data))
	case FormatMarkdown:
		doc = markdownDocument(string(data))
	case FormatCSV:
		doc, err = csvDocument(data)
	case FormatHTML:
		doc, err = htmlDocument(data)
	case FormatDocx:
		doc, err = docxDocument(data)
	case FormatPDF:
		doc, err = pdfDocument(data)
	default:
		return Document{}, ErrUnsupported
	}
	if err != nil {
		return Document{}, err
	}

	doc.Sections = nonEmpty(doc.Sections)
	if len(doc.Sections) == 0 {
		return Document{}, ErrNoText
	}
	return doc, nil
}

func textDocument(s string) Document {
	return Document{Sections: []Section{{Text: validUTF8(s)}}}
}

// markdownDocument splits a Markdown text at its ATX headings.
func markdownDocument(s string) Document {
	var (
		doc     Document
		cur     Section
		body    strings.Builder
		inFence bool
	)
	flush := func() {
		cur.Text = body.String()
		doc.Sections = append(doc.Sections, cur)
		body.Reset()
	}

	for _, line := range strings.Split(validUTF8(s), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
		}
		if !inFence && strings.HasPrefix(trimmed, "#") {
			level := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
			heading := strings.TrimSpace(trimmed[level:])
			if level <= 6 && heading != "" && (len(trimmed) == level || trimmed[level] == ' ') {
				flush()
				cur = Section{Heading: heading, Ref: heading}
				if level == 1 && doc.Title == "" {
					doc.Title = heading
				}
				continue
			}
		}
		body.WriteString(line)
		body.WriteByte('\n')
	}
	flush()
	return doc
}

// csvDocument writes each row as "column: value" pairs under its header, so a
// passage carries the column names its values belong to.
func csvDocument(data []byte) (Document, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true

	rows, err := r.ReadAll()
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: reading CSV: %w", err)
	}
	if len(rows) < 2 {
		return Document{}, ErrNoText
	}

	header := rows[0]
	var doc Document
	for start := 1; start < len(rows); start += csvRowsPerSection {
		end := min(start+csvRowsPerSection, len(rows))
		var b strings.Builder
		for _, row := range rows[start:end] {
			var pairs []string
			for i, v := range row {
				v = strings.TrimSpace(v)
				if v == "" {
					continue
				}
				col := "column " + strconv.Itoa(i+1)
				if i < len(header) && strings.TrimSpace(header[i]) != "" {
					col = strings.TrimSpace(header[i])
				}
				pairs = append(pairs, col+": "+v)
			}
			if len(pairs) > 0 {
				b.WriteString(strings.Join(pairs, "; "))
				b.WriteString("\n\n")
			}
		}
		doc.Sections = append(doc.Sections, Section{
			Ref:  fmt.Sprintf("rows %d–%d", start, end-1),
			Text: validUTF8(b.String()),
		})
	}
	return doc, nil
}

// skippedHTML are elements whose text is not part of a page's content.
var skippedHTML = map[string]bool{
	"script": true, "style": true, "noscript": true, "template": true, "svg": true,
	"nav": true, "header": true, "footer": true, "aside": true, "form": true, "iframe": true,
}

// blockHTML are elements that end a line of text.
var blockHTML = map[string]bool{
	"p": true, "div": true, "li": true, "br": true, "tr": true, "td": true, "th": true,
	"section": true, "article": true, "main": true, "blockquote": true, "pre": true,
	"dt": true, "dd": true, "table": true, "ul": true, "ol": true, "hr": true,
}

// htmlDocument splits a page at its h1–h3 headings and keeps the text of its
// content, leaving out scripts, navigation and page chrome.
func htmlDocument(data []byte) (Document, error) {
	root, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: reading HTML: %w", err)
	}

	var (
		doc  Document
		cur  Section
		body strings.Builder
	)
	flush := func() {
		cur.Text = body.String()
		doc.Sections = append(doc.Sections, cur)
		body.Reset()
	}

	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)
			if skippedHTML[tag] {
				return
			}
			switch tag {
			case "title":
				if doc.Title == "" {
					doc.Title = collapse(nodeText(n))
				}
				return
			case "h1", "h2", "h3":
				heading := collapse(nodeText(n))
				if heading != "" {
					flush()
					cur = Section{Heading: heading, Ref: heading}
				}
				return
			}
			if blockHTML[tag] {
				body.WriteString("\n")
			}
		}
		if n.Type == html.TextNode {
			body.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if n.Type == html.ElementNode && blockHTML[strings.ToLower(n.Data)] {
			body.WriteString("\n")
		}
	}
	walk(root)
	flush()

	for i := range doc.Sections {
		doc.Sections[i].Text = tidyLines(doc.Sections[i].Text)
	}
	return doc, nil
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// docxDocument reads word/document.xml and splits it at paragraphs styled as
// headings.
func docxDocument(data []byte) (Document, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: reading Word file: %w", err)
	}

	var part *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			part = f
			break
		}
	}
	if part == nil {
		return Document{}, fmt.Errorf("knowledge: reading Word file: no word/document.xml")
	}

	rc, err := part.Open()
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: reading Word file: %w", err)
	}
	defer rc.Close()

	var (
		doc       Document
		cur       Section
		body      strings.Builder
		para      strings.Builder
		style     string
		inText    bool
		dec       = xml.NewDecoder(io.LimitReader(rc, 64<<20))
		endOfPara = func() {
			text := strings.TrimSpace(para.String())
			para.Reset()
			if text == "" {
				return
			}
			if strings.HasPrefix(strings.ToLower(style), "heading") || strings.EqualFold(style, "title") {
				cur.Text = body.String()
				doc.Sections = append(doc.Sections, cur)
				body.Reset()
				cur = Section{Heading: text, Ref: text}
				if strings.EqualFold(style, "title") && doc.Title == "" {
					doc.Title = text
				}
				return
			}
			body.WriteString(text)
			body.WriteString("\n\n")
		}
	)

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Document{}, fmt.Errorf("knowledge: reading Word file: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "p":
				style = ""
			case "pStyle":
				for _, a := range t.Attr {
					if a.Name.Local == "val" {
						style = a.Value
					}
				}
			case "t":
				inText = true
			case "tab":
				para.WriteString("\t")
			case "br", "cr":
				para.WriteString("\n")
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				endOfPara()
			}
		case xml.CharData:
			if inText {
				para.Write(t)
			}
		}
	}
	cur.Text = body.String()
	doc.Sections = append(doc.Sections, cur)
	return doc, nil
}

// pdfDocument gives each page its own section, read by pdfium, the engine
// Chrome uses to show PDFs.
func pdfDocument(data []byte) (Document, error) {
	inst, err := pdfiumInstance()
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: starting the PDF reader: %w", err)
	}

	var doc Document
	err = withinPDFTimeout(inst, func() (err error) {
		doc, err = pdfPages(inst, data)
		return err
	})
	return doc, err
}

// withinPDFTimeout runs work on inst, killing the instance when it takes
// longer than pdfTimeout and handing it back to the pool otherwise.
func withinPDFTimeout(inst pdfium.Pdfium, work func() error) error {
	done := make(chan error, 1)
	go func() { done <- work() }()

	select {
	case err := <-done:
		inst.Close()
		return err
	case <-time.After(pdfTimeout):
		inst.Kill()
		return fmt.Errorf("knowledge: reading PDF: took longer than %s", pdfTimeout)
	}
}

func pdfPages(inst pdfium.Pdfium, data []byte) (doc Document, err error) {
	defer func() {
		if r := recover(); r != nil {
			doc, err = Document{}, fmt.Errorf("knowledge: reading PDF: %v", r)
		}
	}()

	opened, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: reading PDF: %w", err)
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: opened.Document})

	count, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: opened.Document})
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: reading PDF: %w", err)
	}
	for i := range min(count.PageCount, pdfMaxPages) {
		text, err := inst.GetPageText(&requests.GetPageText{Page: requests.Page{
			ByIndex: &requests.PageByIndex{Document: opened.Document, Index: i},
		}})
		page := Section{Ref: "p. " + strconv.Itoa(i+1)}
		if err == nil {
			page.Text = validUTF8(text.Text)
		}
		doc.Sections = append(doc.Sections, page)
	}
	return doc, nil
}

const (
	// pdfMaxPages is the most pages read from one PDF.
	pdfMaxPages = 5000
	// pdfTimeout is the longest one PDF is read for.
	pdfTimeout = 60 * time.Second
	// pdfMemoryPages caps the reader's memory, in 64 KiB WebAssembly pages
	// (512 MiB).
	pdfMemoryPages = 8192
)

var (
	pdfiumOnce sync.Once
	pdfiumPool pdfium.Pool
	pdfiumErr  error
)

// pdfiumInstance is a pdfium instance from the shared pool, started on the
// first PDF read: starting it takes seconds, reading a page milliseconds.
// pdfium runs as WebAssembly with no filesystem and a memory cap, so a
// hostile PDF reaches neither the host's files nor its memory.
func pdfiumInstance() (pdfium.Pdfium, error) {
	pdfiumOnce.Do(func() {
		pdfiumPool, pdfiumErr = webassembly.Init(webassembly.Config{
			MinIdle:  1,
			MaxIdle:  1,
			MaxTotal: 4,
			FSConfig: wazero.NewFSConfig(),
			RuntimeConfig: wazero.NewRuntimeConfig().
				WithCoreFeatures(api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling).
				WithCloseOnContextDone(true).
				WithMemoryLimitPages(pdfMemoryPages),
			Stdout: io.Discard,
			Stderr: io.Discard,
		})
	})
	if pdfiumErr != nil {
		return nil, pdfiumErr
	}
	return pdfiumPool.GetInstance(pdfTimeout)
}

// nonEmpty drops sections without text and tidies their whitespace.
func nonEmpty(in []Section) []Section {
	out := in[:0]
	for _, s := range in {
		s.Text = strings.TrimSpace(s.Text)
		if s.Text == "" {
			continue
		}
		out = append(out, s)
	}
	return out
}

// tidyLines trims each line and keeps at most one blank line in a row.
func tidyLines(s string) string {
	var (
		out   []string
		blank bool
	)
	for _, line := range strings.Split(s, "\n") {
		line = collapse(line)
		if line == "" {
			if !blank && len(out) > 0 {
				out = append(out, "")
			}
			blank = true
			continue
		}
		blank = false
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// collapse folds runs of whitespace into one space.
func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func validUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "")
}
