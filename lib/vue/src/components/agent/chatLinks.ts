// linksInNewTab gives every link in a chat's rendered HTML a new tab with no
// opener: a link the agent wrote opens beside the chat, never in its place.
export function linksInNewTab(html: string): string {
  if (!html || !html.includes('<a')) return html
  const box = document.createElement('template')
  box.innerHTML = html
  box.content.querySelectorAll('a[href]').forEach(a => {
    a.setAttribute('target', '_blank')
    a.setAttribute('rel', 'noopener noreferrer')
  })
  return box.innerHTML
}
