import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { RealtimeClient } from './websocket'

class FakeSocket {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSING = 2
  static CLOSED = 3
  static made: FakeSocket[] = []

  readyState = FakeSocket.CONNECTING
  sent: string[] = []
  private handlers: Record<string, Array<(_e: any) => void>> = {}

  constructor(public url: string) {
    FakeSocket.made.push(this)
  }

  addEventListener(type: string, fn: (_e: any) => void) {
    ;(this.handlers[type] ||= []).push(fn)
  }

  send(data: string) {
    this.sent.push(data)
  }

  close() {
    this.drop()
  }

  open() {
    this.readyState = FakeSocket.OPEN
    this.handlers.open?.forEach(fn => fn({}))
  }

  drop() {
    if (this.readyState === FakeSocket.CLOSED) return
    this.readyState = FakeSocket.CLOSED
    this.handlers.close?.forEach(fn => fn({}))
  }
}

const auth = () => ({ accessTokenFn: () => 'token', on: () => () => {} }) as any
const last = () => FakeSocket.made[FakeSocket.made.length - 1]

describe('RealtimeClient reconnection', () => {
  beforeEach(() => {
    FakeSocket.made = []
    vi.useFakeTimers()
    vi.stubGlobal('WebSocket', FakeSocket)
    vi.spyOn(Math, 'random').mockReturnValue(1)
    ;(window as any).HumanAPI = 'http://localhost/api'
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('keeps trying for as long as the server stays away', () => {
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {} })
    client.connect()
    last().drop()

    for (let i = 0; i < 12; i++) {
      vi.advanceTimersByTime(30000)
      last().drop()
    }

    expect(FakeSocket.made.length).toBe(13)
    client.disconnect()
  })

  it('waits longer after each failure, up to the ceiling', () => {
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {} })
    client.connect()

    const waits: number[] = []
    for (let i = 0; i < 7; i++) {
      const made = FakeSocket.made.length
      last().drop()
      let waited = 0
      while (FakeSocket.made.length === made && waited < 60000) {
        vi.advanceTimersByTime(500)
        waited += 500
      }
      waits.push(waited)
    }

    expect(waits).toEqual([1000, 2000, 4000, 8000, 16000, 30000, 30000])
    client.disconnect()
  })

  it('starts the waits over once a connection opens', () => {
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {} })
    client.connect()
    last().drop()
    vi.advanceTimersByTime(1000)
    last().drop()
    vi.advanceTimersByTime(2000)
    last().open()
    last().drop()

    const made = FakeSocket.made.length
    vi.advanceTimersByTime(1000)
    expect(FakeSocket.made.length).toBe(made + 1)
    client.disconnect()
  })

  it('retries at once when the browser is back online', () => {
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {} })
    client.connect()
    for (let i = 0; i < 6; i++) {
      last().drop()
      vi.advanceTimersByTime(30000)
    }
    last().drop()

    const made = FakeSocket.made.length
    window.dispatchEvent(new Event('online'))
    expect(FakeSocket.made.length).toBe(made + 1)

    // the retry that was waiting does not open a second socket
    vi.advanceTimersByTime(30000)
    expect(FakeSocket.made.length).toBe(made + 1)
    client.disconnect()
  })

  it('retries at once when the tab is looked at again', () => {
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {} })
    client.connect()
    last().drop()

    const made = FakeSocket.made.length
    document.dispatchEvent(new Event('visibilitychange'))
    expect(FakeSocket.made.length).toBe(made + 1)
    client.disconnect()
  })

  it('leaves a live connection alone when the browser comes online', () => {
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {} })
    client.connect()
    last().open()

    window.dispatchEvent(new Event('online'))
    expect(FakeSocket.made.length).toBe(1)
    client.disconnect()
  })

  it('stays closed after disconnect', () => {
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {} })
    client.connect()
    last().drop()
    client.disconnect()

    vi.advanceTimersByTime(120000)
    window.dispatchEvent(new Event('online'))
    document.dispatchEvent(new Event('visibilitychange'))
    expect(FakeSocket.made.length).toBe(1)
  })

  it('stops at the number of attempts it was given', () => {
    const client = new RealtimeClient({
      auth: auth(),
      onMessage: () => {},
      reconnectAttempts: 2,
    })
    client.connect()
    for (let i = 0; i < 5; i++) {
      last().drop()
      vi.advanceTimersByTime(30000)
    }

    expect(FakeSocket.made.length).toBe(3)
    client.disconnect()
  })

  it('declares itself again on every connection', () => {
    const onOpen = vi.fn()
    const client = new RealtimeClient({ auth: auth(), onMessage: () => {}, onOpen })
    client.connect()
    last().open()
    last().drop()
    vi.advanceTimersByTime(1000)
    last().open()

    expect(onOpen).toHaveBeenCalledTimes(2)
    expect(JSON.parse(last().sent[0])['@type']).toBe('credentials')
    client.disconnect()
  })
})
