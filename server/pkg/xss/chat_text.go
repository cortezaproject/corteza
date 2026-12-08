package xss

import (
	"bytes"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
	nethtml "golang.org/x/net/html"
)

// chat is the markup a Messaging message may carry: the chat set of Markdown
// (paragraphs, line breaks, bold, italic, strikethrough, inline code, code
// blocks, quotes, lists), web and mail links, and mention chips.
var chat = func() *bluemonday.Policy {
	c := bluemonday.NewPolicy()
	c.AllowElements("p", "br", "strong", "b", "em", "i", "s", "del", "code", "pre", "blockquote", "ul", "ol", "li")
	c.AllowAttrs("start").Matching(regexp.MustCompile(`^\d{1,9}$`)).OnElements("ol")
	c.AllowAttrs("class").Matching(regexp.MustCompile(`^language-[\w+#-]{1,32}$`)).OnElements("code")

	c.AllowAttrs("href").OnElements("a")
	c.RequireParseableURLs(true)
	c.AllowURLSchemes("http", "https", "mailto")
	c.RequireNoFollowOnLinks(true)

	// a mention chip: a user ID, everyone (0), or the assistant written @Human
	c.AllowAttrs("data-type").Matching(regexp.MustCompile(`^mention$`)).OnElements("span")
	c.AllowAttrs("data-id").Matching(regexp.MustCompile(`^(\d+|human)$`)).OnElements("span")
	c.AllowAttrs("data-label").OnElements("span")
	c.AllowAttrs("data-mention-suggestion-char").Matching(regexp.MustCompile(`^@$`)).OnElements("span")
	c.AllowAttrs("class").Matching(regexp.MustCompile(`^mention$`)).OnElements("span")
	c.AllowElements("span")
	return c
}()

var (
	chatRelOut = []byte(`rel="nofollow"`)
	chatRelIn  = []byte(`rel="nofollow noopener"`)
)

// ChatText is a Messaging message's markup kept to what a message may carry;
// text reads as RichText leaves it, and every link is rel="nofollow noopener".
func ChatText(in string) string {
	return unescapeText(chat.Sanitize(in), chatLinkRel)
}

// chatLinkRel is a link's tag with its rel made nofollow noopener.
func chatLinkRel(t nethtml.Token, raw []byte) []byte {
	if t.Data != "a" {
		return raw
	}
	return bytes.Replace(raw, chatRelOut, chatRelIn, 1)
}
