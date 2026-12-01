// The import hosts as the page edits them and as `promotion.fetch-hosts`
// stores them: a host fetched over HTTPS is stored bare, one allowed plain
// HTTP as http://host.

export const hostRows = stored =>
  (Array.isArray(stored) ? stored : [])
    .map(h => String(h || '').trim())
    .filter(Boolean)
    .map(h => ({
      host: h.replace(/^https?:\/\//i, '').replace(/\/+$/, ''),
      http: /^http:\/\//i.test(h),
    }))

export const storedHosts = rows =>
  rows
    .map(r => ({
      ...r,
      host: String(r.host || '')
        .trim()
        .replace(/^https?:\/\//i, '')
        .replace(/\/+$/, ''),
    }))
    .filter(r => r.host)
    .map(r => (r.http ? `http://${r.host}` : r.host))
