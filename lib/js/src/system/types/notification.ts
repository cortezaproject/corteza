import { Apply, HumanID, ISO8601Date, NoID } from '../../cast'
import { IsOf } from '../../guards'

export enum NotificationKind {
  Simple = 'simple',
  Record = 'record',
}

// Where a notification came from; empty for one created through the API without one.
export enum NotificationSource {
  Mention = 'mention',
  Chat = 'chat',
  Request = 'request',
  Automation = 'automation',
}

export interface SimpleNotificationConfig {
  title: string
  description: string
  link?: string // A webapp URL the notification opens
}

export interface RecordNotificationConfig {
  title: string
  description: string
  moduleID: string
  namespaceID: string
  recordID: string
  openMode: string // "modal", "newTab", or "sameTab" (default)
  edit: boolean // Whether to open the record in edit mode
  pageID?: string // The page to open; without a recordID, a plain page
  commentID?: string // The comment record to scroll to on that page
}

// The chat message a notification is about.
export interface ChatNotificationConfig {
  roomID: string
  messageID: string
  seq: number // the message's place in its room
  message?: boolean // rung for an ordinary message, not a mention
}

export interface NotificationConfig {
  simple?: SimpleNotificationConfig
  record?: RecordNotificationConfig
  chat?: ChatNotificationConfig
}

interface PartialNotification extends Partial<
  Omit<Notification, 'createdAt' | 'updatedAt' | 'deletedAt' | 'readAt'>
> {
  createdAt?: string | number | Date
  updatedAt?: string | number | Date
  deletedAt?: string | number | Date
  readAt?: string | number | Date
}

function chatOf(c?: Partial<ChatNotificationConfig>): ChatNotificationConfig | undefined {
  if (!c?.roomID || String(c.roomID) === NoID) return undefined
  return {
    roomID: String(c.roomID),
    messageID: String(c.messageID || NoID),
    seq: Number(c.seq) || 0,
    ...(c.message ? { message: true } : {}),
  }
}

export class Notification {
  public notificationID = NoID
  public kind: NotificationKind = NotificationKind.Simple
  public source: NotificationSource | '' = ''
  public projectID = NoID
  public config: NotificationConfig = { simple: { title: '', description: '' } }
  // The chat message a mention is about, kept beside the kind's own config.
  public chat?: ChatNotificationConfig = undefined
  public recipient = NoID
  public createdBy = NoID
  public createdAt?: Date = undefined
  public readAt?: Date = undefined
  public updatedAt?: Date = undefined
  public deletedAt?: Date = undefined

  constructor(n?: PartialNotification) {
    this.apply(n)
  }

  apply(n?: PartialNotification): void {
    if (!n) return

    Apply(this, n, HumanID, 'notificationID', 'recipient', 'createdBy', 'projectID')
    Apply(this, n, String, 'kind', 'source')
    Apply(this, n, ISO8601Date, 'createdAt', 'updatedAt', 'deletedAt', 'readAt')

    if (IsOf(n, 'config')) {
      const config = n.config as Record<string, any>
      this.chat = chatOf(config.chat) || this.chat
      this.config = config[this.kind] || {}
    }
    if (IsOf(n, 'chat')) {
      this.chat = chatOf(n.chat) || this.chat
    }
  }

  /**
   * Returns resource ID
   */
  get resourceID(): string {
    return `${this.resourceType}:${this.notificationID}`
  }

  /**
   * Resource type
   */
  get resourceType(): string {
    return 'system:notification'
  }

  clone(): Notification {
    return new Notification(JSON.parse(JSON.stringify(this)))
  }
}
