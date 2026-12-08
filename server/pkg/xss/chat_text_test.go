package xss

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: a chat message keeps paragraphs, emphasis, code, web and mail links
// and mention chips, and nothing else; its text stays.
// Example: a heading, a picture, a table and a list arrive as their text; a
// link to javascript: is its text; a link opening a new tab does not.
func TestChatText(t *testing.T) {
	r := require.New(t)
	chip := `<span data-type="mention" class="mention" data-id="42" data-label="Ana" data-mention-suggestion-char="@">@Ana</span>`

	r.Equal(`<p>`+chip+` <strong>b</strong> <em>i</em> <code>c</code><br></p>`, ChatText(`<p>`+chip+` <strong>b</strong> <em>i</em> <code>c</code><br></p>`))
	r.Equal(`<p>Head</p>cell`, ChatText(`<p><h1>Head</h1><img src="x" onerror="alert(1)"></p><table><tr><td>cell</td></tr></table>`))

	// the chat set of Markdown: code blocks, quotes, lists, strikethrough
	block := `<pre><code class="language-go">a &lt; b</code></pre><blockquote><p>q</p></blockquote><ul><li>x</li></ul><ol start="3"><li>y</li></ol><p><s>s</s> <del>d</del></p>`
	r.Equal(block, ChatText(block))
	r.Equal(`<pre><code>c</code></pre><ol><li>y</li></ol>`, ChatText(`<pre style="x"><code class="evil" onclick="x">c</code></pre><ol start="-1" reversed><li>y</li></ol>`))
	r.Equal(`<pre><code>x</code></pre>`, ChatText(`<pre><code>x<script>alert(1)</script></code></pre>`))
	r.Equal(`<p>plain</p>`, ChatText(`<p class="big" style="color:red">plain</p>`))
	r.Equal(`<span>e</span>`, ChatText(`<span data-type="emoji" data-name="x" style="color:red">e</span>`))

	r.Equal(`<a href="https://x.test/a" rel="nofollow noopener">x</a>`, ChatText(`<a href="https://x.test/a" target="_blank" rel="opener">x</a>`))
	r.Equal(`<a href="mailto:a@x.test" rel="nofollow noopener">m</a>`, ChatText(`<a href="mailto:a@x.test">m</a>`))
	r.Equal(`js`, ChatText(`<a href="javascript:alert(1)">js</a>`))
	r.Equal(`rel`, ChatText(`<a href="/inside">rel</a>`))

	// text that reads like an attribute stays text
	r.Equal(`<p>rel="nofollow"</p>`, ChatText(`<p>rel=&#34;nofollow&#34;</p>`))
	// a second pass changes nothing
	once := ChatText(`<p><a href="https://x.test">x</a> ` + chip + `</p>`)
	r.Equal(once, ChatText(once))
}
