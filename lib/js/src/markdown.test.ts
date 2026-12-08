import { expect } from 'chai'
import { JSDOM } from 'jsdom'
import {
  markdownLine,
  renderChatMarkdown,
  renderMarkdown,
  renderMarkdownInline,
  sanitizeHtml,
} from './markdown'

const g = globalThis as { window?: unknown }

// Parses rendered HTML so assertions read the DOM, not attribute order.
function dom(html: string): Document {
  return new JSDOM(html).window.document
}

describe('markdown sanitising', () => {
  before(() => {
    g.window = new JSDOM('').window
  })

  after(() => {
    delete g.window
  })

  describe('renderChatMarkdown', () => {
    it('renders the chat set', () => {
      const doc = dom(
        renderChatMarkdown(
          '**b** _i_ ~~s~~ `c`\n\n```js\na < b\n```\n\n> q\n\n- x\n\n3. y\n\n[l](https://x.test)',
        ),
      )
      expect(doc.querySelector('strong')?.textContent).to.equal('b')
      expect(doc.querySelector('em')?.textContent).to.equal('i')
      expect(doc.querySelector('s')?.textContent).to.equal('s')
      expect(doc.querySelector('p > code')?.textContent).to.equal('c')
      expect(doc.querySelector('pre > code.language-js')?.textContent).to.equal('a < b\n')
      expect(doc.querySelector('blockquote p')?.textContent).to.equal('q')
      expect(doc.querySelector('ul li')?.textContent).to.equal('x')
      expect(doc.querySelector('ol')?.getAttribute('start')).to.equal('3')
      expect(doc.querySelector('a')?.getAttribute('href')).to.equal('https://x.test')
    })

    it('keeps headings, tables, rules, pictures and raw HTML as typed', () => {
      const out = renderChatMarkdown(
        '# Head\n\n| a |\n|---|\n| b |\n\n---\n\n![p](https://x.test/p.png)\n\n<b>raw</b>\n\n    indented',
      )
      const doc = dom(out)
      for (const tag of ['h1', 'table', 'hr', 'img', 'b', 'pre']) {
        expect(doc.querySelector(tag)?.outerHTML ?? null, tag).to.equal(null)
      }
      expect(doc.body.textContent).to.contain('# Head')
      expect(doc.body.textContent).to.contain('<b>raw</b>')
    })

    it('leaves bare web addresses as text and keeps line breaks', () => {
      const doc = dom(renderChatMarkdown('see https://x.test\nnext line'))
      expect(doc.querySelector('a')).to.equal(null)
      expect(doc.querySelector('p br')).to.not.equal(null)
    })
  })

  describe('renderMarkdown', () => {
    it('drops style tags', () => {
      const out = renderMarkdown('hi <style>body{display:none}</style>')
      expect(out).to.not.contain('<style')
      expect(out).to.contain('hi')
    })

    it('drops form controls', () => {
      const out = renderMarkdown(
        '<form action="https://evil.example"><input type="password" name="p"><textarea></textarea><select><option>a</option></select><button>Sign in</button></form>',
      )
      const d = dom(out)
      expect(d.querySelector('form, input, textarea, select, option, button')).to.equal(null)
    })

    it('drops position from inline styles', () => {
      const d = dom(renderMarkdown('<div style="position:fixed;inset:0;color:red">x</div>'))
      const div = d.querySelector('div') as HTMLElement
      expect(div.style.position).to.equal('')
      expect(div.style.color).to.equal('red')
    })

    it('opens markdown links in a new tab without an opener', () => {
      const a = dom(renderMarkdown('[x](https://example.com)')).querySelector(
        'a',
      ) as HTMLAnchorElement
      expect(a.getAttribute('target')).to.equal('_blank')
      expect(a.getAttribute('rel')).to.equal('noopener noreferrer')
    })

    it('drops a raw link target other than _blank', () => {
      const a = dom(
        renderMarkdown('<a href="https://example.com" target="_top">x</a>'),
      ).querySelector('a') as HTMLAnchorElement
      expect(a.hasAttribute('target')).to.equal(false)
    })

    it('gives a raw _blank link a safe rel', () => {
      const a = dom(
        renderMarkdown('<a href="https://example.com" target="_blank" rel="opener">x</a>'),
      ).querySelector('a') as HTMLAnchorElement
      expect(a.getAttribute('target')).to.equal('_blank')
      expect(a.getAttribute('rel')).to.equal('noopener noreferrer')
    })

    it('keeps task-list checkboxes', () => {
      const d = dom(renderMarkdown('- [x] done\n- [ ] open'))
      const boxes = d.querySelectorAll('input[type="checkbox"]')
      expect(boxes.length).to.equal(2)
      expect((boxes[0] as HTMLInputElement).hasAttribute('checked')).to.equal(true)
    })

    it('keeps images', () => {
      const img = dom(renderMarkdown('![x](https://example.com/a.png)')).querySelector('img')
      expect(img?.getAttribute('src')).to.equal('https://example.com/a.png')
    })

    it('shows raw HTML as written when html is off', () => {
      const d = dom(renderMarkdown('Send to <email>\n<b>loud</b> **bold**', { html: false }))
      expect(d.body.textContent).to.contain('Send to <email>')
      expect(d.body.textContent).to.contain('<b>loud</b>')
      expect(d.querySelector('b')).to.equal(null)
      expect(d.querySelector('strong')?.textContent).to.equal('bold')
    })

    it('still strips scripts and handlers', () => {
      const out = renderMarkdown('<img src="x" onerror="alert(1)"><script>alert(1)</script>')
      expect(out).to.not.contain('onerror')
      expect(out).to.not.contain('<script')
    })
  })

  describe('sanitizeHtml', () => {
    it('drops style tags and form controls', () => {
      const d = dom(
        sanitizeHtml('<p>x</p><style>p{display:none}</style><form><input type="text"></form>'),
      )
      expect(d.querySelector('style, form, input')).to.equal(null)
      expect(d.querySelector('p')?.textContent).to.equal('x')
    })

    it('keeps rich-text editor output unchanged', () => {
      const html = [
        '<p style="text-align: center"><span style="color: rgb(255, 0, 0)">red</span></p>',
        '<p><mark data-color="#ff0" style="background-color: #ff0; color: inherit">marked</mark></p>',
        '<table><tbody><tr><td><p>cell</p></td></tr></tbody></table>',
        '<ul data-type="taskList"><li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>task</p></div></li></ul>',
        '<p><a href="https://example.com" target="_blank" rel="noopener noreferrer nofollow">link</a></p>',
      ].join('')
      const before = dom(html).body
      const after = dom(sanitizeHtml(html)).body
      expect(after.querySelector('span')?.getAttribute('style')).to.equal(
        before.querySelector('span')?.getAttribute('style'),
      )
      expect(after.querySelector('p')?.getAttribute('style')).to.equal('text-align: center')
      expect(after.querySelector('mark')?.getAttribute('style')).to.contain('background-color')
      expect(after.querySelector('td')?.textContent).to.equal('cell')
      expect(after.querySelector('input[type="checkbox"]')?.hasAttribute('checked')).to.equal(true)
      expect(after.querySelector('a')?.getAttribute('target')).to.equal('_blank')
    })

    it('drops a link target other than _blank', () => {
      const a = dom(sanitizeHtml('<a href="/x" target="_parent">x</a>')).querySelector(
        'a',
      ) as HTMLAnchorElement
      expect(a.hasAttribute('target')).to.equal(false)
      expect(a.getAttribute('href')).to.equal('/x')
    })
  })
})

// TL;DR: a Markdown note's first line reads as words in a title.
// Example: an approval request noted `## Needs **DPIA** review` showed the
// hashes and asterisks in the inbox.
describe('markdownLine', () => {
  it('drops heading marks, emphasis and link targets', () => {
    expect(markdownLine('## Needs **DPIA** review\n\nDetails follow.')).to.equal(
      'Needs DPIA review',
    )
    expect(markdownLine('See the [policy](https://example.test/p) _first_')).to.equal(
      'See the policy first',
    )
  })

  it('takes the first item of a list or quote, and only its first line', () => {
    expect(markdownLine('- one\n- two')).to.equal('one')
    expect(markdownLine('> quoted\nsecond line')).to.equal('quoted')
    expect(markdownLine('first\nsecond')).to.equal('first')
  })

  it('keeps plain text as written', () => {
    expect(markdownLine('\n\nFees < 50 & VAT > 0')).to.equal('Fees < 50 & VAT > 0')
    expect(markdownLine('Send to <email> first')).to.equal('Send to <email> first')
    expect(markdownLine('')).to.equal('')
  })
})

// TL;DR: a Markdown description reads as one formatted line in a list row.
// Example: a role described with a heading and a list grew the row to five
// lines, and `<email>` in an older plain description vanished as a tag.
describe('renderMarkdownInline', () => {
  before(() => {
    g.window = new JSDOM('').window
  })

  after(() => {
    delete g.window
  })

  it('keeps bold, italics, code and links', () => {
    const d = dom(
      renderMarkdownInline('Reads **every** _audit_ `log`; see [Policy](https://example.test/p)'),
    )
    expect(d.querySelector('strong')?.textContent).to.equal('every')
    expect(d.querySelector('em')?.textContent).to.equal('audit')
    expect(d.querySelector('code')?.textContent).to.equal('log')
    const a = d.querySelector('a') as HTMLAnchorElement
    expect(a.getAttribute('href')).to.equal('https://example.test/p')
    expect(a.getAttribute('target')).to.equal('_blank')
  })

  it('runs headings, lists, quotes and paragraphs together as one line', () => {
    const d = dom(renderMarkdownInline('# Title\n\n- one\n- two\n\n> quoted\nline\n\nLast'))
    expect(d.querySelector('h1, ul, ol, li, blockquote, p, br')).to.equal(null)
    expect(d.body.textContent).to.equal('Title one two quoted line Last')
  })

  it('shows images as their alt text and code blocks as code', () => {
    const d = dom(
      renderMarkdownInline('![a chart](https://example.test/x.png)\n\n```\nlet x =\n  1\n```'),
    )
    expect(d.querySelector('img')).to.equal(null)
    expect(d.body.textContent).to.equal('a chart let x = 1')
    expect(d.querySelector('code')?.textContent).to.equal('let x = 1')
  })

  it('shows plain text and raw HTML as written', () => {
    const d = dom(
      renderMarkdownInline('Fees < 50 & VAT\nSend to <email> <script>alert(1)</script>'),
    )
    expect(d.querySelector('script')).to.equal(null)
    expect(d.body.textContent).to.equal('Fees < 50 & VAT Send to <email> <script>alert(1)</script>')
    expect(renderMarkdownInline('')).to.equal('')
  })

  it('leaves out task-list checkboxes', () => {
    const d = dom(renderMarkdownInline('- [x] done\n- [ ] open'))
    expect(d.querySelector('input')).to.equal(null)
    expect(d.body.textContent).to.equal('done open')
  })
})
