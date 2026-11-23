package mail

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	gomail "gopkg.in/mail.v2"
)

// AttachDocument attaches the reader's content under a filename whose extension
// matches its content type, so clients open it as its true kind. The content
// type is sniffed from the bytes when not given. Empty content attaches nothing
// and reports false.
func AttachDocument(msg *gomail.Message, name, contentType string, r io.Reader) bool {
	if msg == nil || r == nil {
		return false
	}

	data, err := io.ReadAll(r)
	if err != nil || len(data) == 0 {
		return false
	}

	if strings.TrimSpace(contentType) == "" {
		contentType = http.DetectContentType(data)
	}

	if name == "" {
		name = "attachment"
	}

	msg.AttachReader(withExtension(name, contentType), bytes.NewReader(data))
	return true
}

// withExtension gives a filename without an extension one that matches its
// content type, e.g. document.pdf rather than document.
func withExtension(name, contentType string) string {
	if filepath.Ext(name) != "" {
		return name
	}

	mt := contentType
	if i := strings.IndexByte(mt, ';'); i >= 0 {
		mt = mt[:i]
	}

	if exts, _ := mime.ExtensionsByType(strings.TrimSpace(mt)); len(exts) > 0 {
		return name + exts[0]
	}

	return name
}

// Document is a generated file that can be attached as it is: its content,
// filename and content type.
type Document interface {
	AttachmentContent() (content io.Reader, name, contentType string)
}

// AttachContent attaches an attachment value: a Document under its own name
// and content type, a reader or text under name. Anything else, and empty
// content, attaches nothing and reports false.
func AttachContent(msg *gomail.Message, value interface{}, name string) bool {
	switch v := value.(type) {
	case Document:
		content, docName, contentType := v.AttachmentContent()
		return AttachDocument(msg, docName, contentType, content)
	case io.Reader:
		return AttachDocument(msg, name, "", v)
	case string:
		return AttachDocument(msg, name, "", strings.NewReader(v))
	case []byte:
		return AttachDocument(msg, name, "", bytes.NewReader(v))
	}
	return false
}
