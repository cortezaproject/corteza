package mail

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	gomail "gopkg.in/mail.v2"
)

type fakeDocument struct {
	content     string
	name, ctype string
}

func (d fakeDocument) AttachmentContent() (io.Reader, string, string) {
	return strings.NewReader(d.content), d.name, d.ctype
}

// attachments renders the message and returns the filename of each part sent
// as an attachment.
func attachments(t *testing.T, msg *gomail.Message) []string {
	t.Helper()
	var buf bytes.Buffer
	_, err := msg.WriteTo(&buf)
	require.NoError(t, err)

	var names []string
	for _, line := range strings.Split(buf.String(), "\r\n") {
		if i := strings.Index(line, `attachment; filename="`); i >= 0 {
			rest := line[i+len(`attachment; filename="`):]
			names = append(names, rest[:strings.IndexByte(rest, '"')])
		}
	}
	return names
}

func newMsg() *gomail.Message {
	m := gomail.NewMessage()
	m.SetBody("text/plain", "body")
	return m
}

// A generated document is attached under its own name, whatever name the step gives.
func TestAttachContent_DocumentUsesItsOwnName(t *testing.T) {
	msg := newMsg()
	ok := AttachContent(msg, fakeDocument{content: "%PDF-1.4 x", name: "invoice.pdf", ctype: "application/pdf"}, "ignored.txt")

	require.True(t, ok)
	require.Equal(t, []string{"invoice.pdf"}, attachments(t, msg))
}

// A document named without an extension gets one from its content type.
func TestAttachContent_DocumentNameGetsExtensionFromType(t *testing.T) {
	msg := newMsg()
	AttachContent(msg, fakeDocument{content: "%PDF-1.4 x", name: "invoice", ctype: "application/pdf"}, "")

	require.Equal(t, []string{"invoice.pdf"}, attachments(t, msg))
}

// Typed text and readers are attached under the name the step gives.
func TestAttachContent_TextAndReaderUseGivenName(t *testing.T) {
	msg := newMsg()
	require.True(t, AttachContent(msg, "hello", "note.txt"))
	require.True(t, AttachContent(msg, strings.NewReader("hi"), "other.txt"))

	require.Equal(t, []string{"note.txt", "other.txt"}, attachments(t, msg))
}

// Empty content of any kind attaches nothing, so a cleared field sends no file.
func TestAttachContent_EmptyAttachesNothing(t *testing.T) {
	msg := newMsg()
	require.False(t, AttachContent(msg, "", "empty.txt"))
	require.False(t, AttachContent(msg, strings.NewReader(""), "empty.txt"))
	require.False(t, AttachContent(msg, fakeDocument{name: "empty.pdf", ctype: "application/pdf"}, ""))
	require.False(t, AttachContent(msg, nil, "x"))

	require.Empty(t, attachments(t, msg))
}
