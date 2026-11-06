// A response that is a stream of server-sent events: what an agent run
// streams back. EventSource cannot send a body or an Authorization header, so
// the response is read with fetch.

export interface StreamEvent {
  event: string
  data: any
}

// The parts of a generated API client a stream needs: where the API is and the
// credentials every call carries.
export interface StreamClient {
  api(): { defaults: { baseURL?: string; headers?: Record<string, any> } }
}

export class StreamError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

// parseEvents splits buffered stream text into complete events and the
// unfinished remainder. Comment lines (keep-alives) are dropped; data that is
// not JSON is passed on as text.
export function parseEvents(buffer: string): { events: StreamEvent[]; rest: string } {
  const events: StreamEvent[] = []
  const blocks = buffer.replace(/\r\n/g, '\n').split('\n\n')
  const rest = blocks.pop() ?? ''

  for (const block of blocks) {
    let event = 'message'
    const data: string[] = []
    for (const line of block.split('\n')) {
      if (line.startsWith(':')) continue
      if (line.startsWith('event:')) event = line.slice(6).trim()
      else if (line.startsWith('data:')) data.push(line.slice(5).replace(/^ /, ''))
    }
    if (data.length === 0) continue
    const raw = data.join('\n')
    let parsed: any = raw
    try {
      parsed = JSON.parse(raw)
    } catch {
      // not JSON: hand the text on
    }
    events.push({ event, data: parsed })
  }

  return { events, rest }
}

// postEventStream sends body to path and calls onEvent for each event until
// the stream ends. Aborting signal stops the request; the promise then rejects
// with the abort error.
export function postEventStream(
  client: StreamClient,
  path: string,
  body: unknown,
  onEvent: (e: StreamEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  return readEventStream(client, path, 'POST', body, onEvent, signal)
}

// getEventStream follows a stream that is already going, such as a run another
// screen started, the same way.
export function getEventStream(
  client: StreamClient,
  path: string,
  onEvent: (e: StreamEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  return readEventStream(client, path, 'GET', undefined, onEvent, signal)
}

async function readEventStream(
  client: StreamClient,
  path: string,
  method: 'GET' | 'POST',
  body: unknown,
  onEvent: (e: StreamEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  const { baseURL = '', headers = {} } = client.api().defaults
  const auth = headers.Authorization ?? headers.common?.Authorization

  const res = await fetch(baseURL.replace(/\/$/, '') + path, {
    method,
    credentials: 'include',
    headers: {
      ...(method === 'POST' ? { 'Content-Type': 'application/json' } : {}),
      Accept: 'text/event-stream',
      ...(auth ? { Authorization: auth } : {}),
    },
    ...(method === 'POST' ? { body: JSON.stringify(body) } : {}),
    signal,
  })

  if (!res.ok || !res.body) {
    const text = await res.text().catch(() => '')
    throw new StreamError(text.trim() || `HTTP ${res.status}`, res.status)
  }

  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  for (;;) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const { events, rest } = parseEvents(buffer)
    buffer = rest
    events.forEach(onEvent)
  }

  const { events } = parseEvents(buffer + '\n\n')
  events.forEach(onEvent)
}
