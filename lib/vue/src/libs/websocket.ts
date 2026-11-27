import type { Auth } from '../plugins/auth'
import { Make } from './url'

export interface RealtimeClientOptions {
  auth: Auth
  onMessage: (_message: MessageEvent<string>) => void
  onError?: (_event: Event) => void
  onOpen?: (_socket: WebSocket) => void
  onClose?: (_event: CloseEvent) => void
  reconnect?: boolean
  // How many times in a row a lost connection is tried again; without one it
  // is tried for as long as the client lives.
  reconnectAttempts?: number
  // The wait before the first retry, doubled for each one after it up to
  // reconnectMaxDelay.
  reconnectDelay?: number
  reconnectMaxDelay?: number
}

export function endpoint(): string {
  let { HumanAPI, HumanWebsocket, location } = window

  if (!HumanWebsocket) {
    const aux = new URL(Make({ url: `${HumanAPI}/websocket` }))
    aux.hash = ''
    aux.search = ''
    HumanWebsocket = aux.toString()
  }

  let proto: string
  if (HumanWebsocket.startsWith('//')) {
    proto = location.protocol
  } else {
    const sep = '://'
    ;[proto] = HumanWebsocket.split(sep, 1)
    HumanWebsocket = HumanWebsocket.substring(proto.length + sep.length)
  }

  return `${proto === 'https' ? 'wss' : 'ws'}://${HumanWebsocket}`
}

export class RealtimeClient {
  private socket?: WebSocket
  private reconnectTimer?: number
  private reconnectCount = 0
  private closedManually = false
  private readonly reconnect: boolean
  private readonly reconnectAttempts: number
  private readonly reconnectDelay: number
  private readonly reconnectMaxDelay: number
  private readonly authOff?: () => void
  private listening = false

  // The network is back, or the tab is looked at again: a retry that is
  // waiting runs now.
  private readonly wake = (): void => {
    if (typeof document !== 'undefined' && document.visibilityState === 'hidden') {
      return
    }
    if (this.closedManually || !this.reconnect || this.alive()) {
      return
    }
    this.clearReconnectTimer()
    this.connect()
  }

  constructor(private readonly options: RealtimeClientOptions) {
    this.reconnect = options.reconnect ?? true
    this.reconnectAttempts = options.reconnectAttempts ?? Infinity
    this.reconnectDelay = options.reconnectDelay ?? 1000
    this.reconnectMaxDelay = options.reconnectMaxDelay ?? 30000

    this.authOff = this.options.auth.on?.('auth-token-processed', (...args: unknown[]) => {
      const { accessToken } = args[0] as { accessToken: string }
      this.sendCredentials(accessToken)
    })
  }

  connect(): WebSocket {
    this.closedManually = false
    this.listen(true)

    const socket = new WebSocket(endpoint())
    this.socket = socket

    socket.addEventListener('open', () => {
      this.reconnectCount = 0
      this.sendCredentials(this.options.auth.accessTokenFn())
      this.options.onOpen?.(socket)
    })

    socket.addEventListener('message', this.options.onMessage)
    socket.addEventListener('error', event => {
      this.options.onError?.(event)
    })

    socket.addEventListener('close', event => {
      this.options.onClose?.(event)
      // A socket already replaced has nothing to retry.
      if (!this.closedManually && this.socket === socket) {
        this.scheduleReconnect()
      }
    })

    return socket
  }

  disconnect(): void {
    this.closedManually = true
    this.listen(false)
    this.clearReconnectTimer()

    if (this.socket) {
      this.socket.close()
      this.socket = undefined
    }

    this.authOff?.()
  }

  get current(): WebSocket | undefined {
    return this.socket
  }

  /** Sends one `{'@type', '@value'}` envelope; false when the socket is not open. */
  send(type: string, value: unknown): boolean {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return false
    }
    this.socket.send(JSON.stringify({ '@type': type, '@value': value }))
    return true
  }

  private scheduleReconnect(): void {
    if (!this.reconnect) {
      return
    }

    if (this.reconnectCount >= this.reconnectAttempts) {
      return
    }

    this.reconnectCount += 1
    this.clearReconnectTimer()
    this.reconnectTimer = window.setTimeout(() => {
      this.reconnectTimer = undefined
      this.connect()
    }, this.retryDelay(this.reconnectCount))
  }

  // The wait before the nth retry in a row: doubled each time up to the
  // ceiling, then shortened by up to half so the tabs a restart dropped
  // together do not all return in the same instant.
  private retryDelay(attempt: number): number {
    const full = Math.min(this.reconnectMaxDelay, this.reconnectDelay * 2 ** (attempt - 1))
    return Math.round(full * (0.5 + Math.random() / 2))
  }

  private clearReconnectTimer(): void {
    if (this.reconnectTimer) {
      window.clearTimeout(this.reconnectTimer)
      this.reconnectTimer = undefined
    }
  }

  private alive(): boolean {
    const state = this.socket?.readyState
    return state === WebSocket.OPEN || state === WebSocket.CONNECTING
  }

  private listen(on: boolean): void {
    if (on === this.listening || typeof window === 'undefined') {
      return
    }
    this.listening = on
    if (on) {
      window.addEventListener('online', this.wake)
      document.addEventListener('visibilitychange', this.wake)
    } else {
      window.removeEventListener('online', this.wake)
      document.removeEventListener('visibilitychange', this.wake)
    }
  }

  private sendCredentials(accessToken?: string): void {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return
    }

    if (!accessToken) {
      return
    }

    this.socket.send(
      JSON.stringify({
        '@type': 'credentials',
        '@value': { accessToken },
      }),
    )
  }
}

export function createRealtimeClient(options: RealtimeClientOptions): RealtimeClient {
  return new RealtimeClient(options)
}
