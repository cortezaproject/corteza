// A hit as the profiler API returns it (ID, http_status_code, time_start, the
// server's request object, a base64 body), under the names the profiler views
// read.

const MASKED = '[masked]'

function decodeBody(b64) {
  let bytes
  try {
    bytes = Uint8Array.from(atob(b64 || ''), c => c.charCodeAt(0))
  } catch {
    bytes = new Uint8Array()
  }

  const raw = new TextDecoder().decode(bytes)
  let pretty = raw
  let json = false
  try {
    pretty = JSON.stringify(JSON.parse(raw), null, 2)
    json = true
  } catch {
    // not JSON: shown as recorded
  }

  return { raw, pretty, json, size: bytes.length }
}

export function normalizeHit(hit) {
  if (!hit) return hit

  const request = hit.request || {}
  const headers = Object.entries(request.Header || {})
    .map(([name, values]) => ({ name, value: [].concat(values ?? []).join(', ') }))
    .sort((a, b) => a.name.localeCompare(b.name))
  const body = decodeBody(hit.body)

  return {
    ...hit,
    hitID: hit.ID,
    status: Number(hit.http_status_code) || 0,
    ts: hit.time_start,
    finishedAt: hit.time_finish,
    durationMs: Number(hit.time_duration) || 0,
    routeID: hit.route && hit.route !== '0' ? hit.route : '',
    method: request.Method || '',
    path: request.URL?.Path || '',
    url: request.RequestURI || '',
    remoteAddress: request.RemoteAddr || '',
    headers,
    bodyRaw: body.raw,
    bodyText: body.pretty,
    bodySize: body.size,
    bodyIsJSON: body.json,
  }
}

// The pill tone for a status, by its class.
export function statusTone(status) {
  const cls = Math.floor(Number(status) / 100)
  return { 2: 'positive', 3: 'info', 4: 'negative', 5: 'attention' }[cls] || 'neutral'
}

const shellQuote = s => `'${String(s).replace(/'/g, `'\\''`)}'`

// The hit's request as a cURL command against `origin`. Masked headers and the
// ones cURL sets itself are left out; the body is sent as recorded.
export function curlCommand(hit, origin) {
  const skip = new Set(['content-length', 'host'])
  const parts = [`curl -X ${hit.method || 'GET'} ${shellQuote(origin + hit.url)}`]

  for (const { name, value } of hit.headers || []) {
    if (skip.has(name.toLowerCase()) || value === MASKED) continue
    parts.push(`-H ${shellQuote(`${name}: ${value}`)}`)
  }

  if (hit.bodyRaw) parts.push(`--data-raw ${shellQuote(hit.bodyRaw)}`)

  return parts.join(' \\\n  ')
}
