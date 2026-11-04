import { describe, expect, it } from 'vitest'
import { invitation, isEmail, serverName } from './invitation'

const t = (k, p) => (p ? `${k}:${Object.values(p).join('|')}` : k)

describe('pairing invitation', () => {
  it('names the server the link carries', () => {
    expect(serverName('https://1:x@hub.example/api/federation?name=Hub+One')).toBe('Hub One')
    expect(serverName('https://1:x@hub.example/api/federation')).toBe('')
    expect(serverName('not a url')).toBe('')
  })

  it('falls back to a generic name when the link carries none', () => {
    const { subject } = invitation(t, { sender: 'Ana', uri: 'https://1:x@hub.example/' })
    expect(subject).toBe(
      'federation.nodes.editor.invite.subject:federation.nodes.editor.invite.thisServer',
    )
  })

  it('escapes the sender and the link in the HTML it sends', () => {
    const uri = 'https://1:x@hub.example/?name=A&b=<i>'
    const { html, paragraphs } = invitation(t, { sender: '<script>x</script>', uri })

    expect(html).not.toContain('<script>')
    expect(html).toContain('&lt;script&gt;')
    expect(html).toContain('name=A&amp;b=&lt;i&gt;')
    expect(paragraphs[1]).toContain('<script>x</script>')
  })

  it('accepts one plain address', () => {
    expect(isEmail('a@b.co')).toBe(true)
    expect(isEmail(' a@b.co ')).toBe(true)
    expect(isEmail('a@b')).toBe(false)
    expect(isEmail('a b@c.co')).toBe(false)
    expect(isEmail('')).toBe(false)
  })
})
