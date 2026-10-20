import type { Auth } from '../plugins/auth'
import { Make } from './url'

export interface RealtimeClientOptions {
  auth: Auth
  onMessage: (_message: MessageEvent<string>) => void
  onError?: (_event: Event) => void
  onOpen?: (_socket: WebSocket) => void
  onClose?: (_event: CloseEvent) => void
  reconnect?: boolean
  reconnectAttempts?: number
  reconnectDelay?: number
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
  private readonly authOff?: () => void

  constructor(private readonly options: RealtimeClientOptions) {
    this.reconnect = options.reconnect ?? true
    this.reconnectAttempts = options.reconnectAttempts ?? 5
    this.reconnectDelay = options.reconnectDelay ?? 3000

    this.authOff = this.options.auth.on?.('auth-token-processed', ({ accessToken }) => {
      this.sendCredentials(accessToken)
    })
  }

  connect(): WebSocket {
    this.closedManually = false
    this.socket = new WebSocket(endpoint())

    this.socket.addEventListener('open', () => {
      this.reconnectCount = 0
      this.sendCredentials(this.options.auth.accessTokenFn())
      this.options.onOpen?.(this.socket as WebSocket)
    })

    this.socket.addEventListener('message', this.options.onMessage)
    this.socket.addEventListener('error', event => {
      this.options.onError?.(event)
    })

    this.socket.addEventListener('close', event => {
      this.options.onClose?.(event)
      if (!this.closedManually) {
        this.scheduleReconnect()
      }
    })

    return this.socket
  }

  disconnect(): void {
    this.closedManually = true

    if (this.reconnectTimer) {
      window.clearTimeout(this.reconnectTimer)
      this.reconnectTimer = undefined
    }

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
    this.reconnectTimer = window.setTimeout(() => {
      this.connect()
    }, this.reconnectDelay)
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
