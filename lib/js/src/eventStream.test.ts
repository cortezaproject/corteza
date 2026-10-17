import { expect } from 'chai'
import { parseEvents, postEventStream, StreamError, StreamEvent } from './eventStream'

function client(baseURL = 'http://api.test/api/system', auth = 'Bearer t0k') {
  return { api: () => ({ defaults: { baseURL, headers: { Authorization: auth } } }) }
}

// A response whose body arrives in the given chunks, as a network would split it.
function streamed(chunks: string[], status = 200) {
  const enc = new TextEncoder()
  return new Response(
    new ReadableStream({
      start(c) {
        chunks.forEach(ch => c.enqueue(enc.encode(ch)))
        c.close()
      },
    }),
    { status, headers: { 'Content-Type': 'text/event-stream' } },
  )
}

describe('parseEvents', () => {
  it('splits complete events, keeps the unfinished rest and drops keep-alives', () => {
    const { events, rest } = parseEvents(
      ':\n\nevent: delta\ndata: {"kind":"text","text":"Hi"}\n\nevent: done\ndata: {"sta',
    )
    expect(events).to.deep.equal([{ event: 'delta', data: { kind: 'text', text: 'Hi' } }])
    expect(rest).to.equal('event: done\ndata: {"sta')
  })

  it('passes data that is not JSON on as text', () => {
    expect(parseEvents('data: plain\n\n').events).to.deep.equal([
      { event: 'message', data: 'plain' },
    ])
  })
})

describe('postEventStream', () => {
  const realFetch = globalThis.fetch
  afterEach(() => {
    globalThis.fetch = realFetch
  })

  it('posts with the client credentials and delivers events split across chunks', async () => {
    let sent: { url: string; init: any } | undefined
    globalThis.fetch = (async (url: string, init: any) => {
      sent = { url, init }
      return streamed([
        'event: delta\ndata: {"text":"He',
        'llo"}\n\n:\n\nevent: done\n',
        'data: {"status":"complete"}\n\n',
      ])
    }) as any

    const got: StreamEvent[] = []
    await postEventStream(client(), '/agents/1/exec-stream', { input: 'hi' }, e => got.push(e))

    expect(sent?.url).to.equal('http://api.test/api/system/agents/1/exec-stream')
    expect(sent?.init.headers.Authorization).to.equal('Bearer t0k')
    expect(JSON.parse(sent?.init.body)).to.deep.equal({ input: 'hi' })
    expect(got).to.deep.equal([
      { event: 'delta', data: { text: 'Hello' } },
      { event: 'done', data: { status: 'complete' } },
    ])
  })

  it('delivers a last event the stream ended without a blank line after', async () => {
    globalThis.fetch = (async () => streamed(['event: done\ndata: {"ok":true}'])) as any
    const got: StreamEvent[] = []
    await postEventStream(client(), '/x', {}, e => got.push(e))
    expect(got).to.deep.equal([{ event: 'done', data: { ok: true } }])
  })

  it('rejects with the server message on a refused request', async () => {
    globalThis.fetch = (async () => new Response('agent: not found', { status: 404 })) as any
    let err: any
    try {
      await postEventStream(client(), '/x', {}, () => {})
    } catch (e) {
      err = e
    }
    expect(err).to.be.instanceOf(StreamError)
    expect(err.status).to.equal(404)
    expect(err.message).to.equal('agent: not found')
  })
})
