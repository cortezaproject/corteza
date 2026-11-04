// The email inviting another server's administrator to pair: the paragraphs
// the dialog previews, and the same paragraphs as the HTML that is sent.

const escapeHTML = s =>
  String(s)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')

// The name this server goes by in its pairing link (`?name=`), or '' when the
// link carries none.
export function serverName(uri) {
  try {
    return new URL(uri).searchParams.get('name') || ''
  } catch {
    return ''
  }
}

export const isEmail = s => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test((s || '').trim())

export function invitation(t, { sender, uri }) {
  const server = serverName(uri) || t('federation.nodes.editor.invite.thisServer')
  const subject = t('federation.nodes.editor.invite.subject', { server })
  const paragraphs = [
    t('federation.nodes.editor.invite.hello'),
    t('federation.nodes.editor.invite.body', { sender, server }),
    t('federation.nodes.editor.invite.steps'),
  ]
  const closing = t('federation.nodes.editor.invite.closing', { sender })

  const html = [
    ...paragraphs.map(p => `<p>${escapeHTML(p)}</p>`),
    `<blockquote><p>${escapeHTML(uri)}</p></blockquote>`,
    `<p>${escapeHTML(closing)}</p>`,
  ].join('\n')

  return { subject, paragraphs, closing, html }
}
