import { resourceKind, type ResourceKind } from '../../utils/resourceKinds'

// The sources a notification can come from, in the order the filter lists them.
export const NOTIFICATION_SOURCES = ['mention', 'request', 'chat', 'automation'] as const

export type NotificationSource = (typeof NOTIFICATION_SOURCES)[number]

const LOOKS: Record<NotificationSource, ResourceKind> = {
  mention: resourceKind('system:chat-room')!,
  request: resourceKind('system:project-request')!,
  // A message in a room: the room's hue, a glyph of its own.
  chat: { ...resourceKind('system:chat-room')!, icon: 'pi pi-comment' },
  automation: resourceKind('automation:workflow')!,
}

export const isNotificationSource = (v: unknown): v is NotificationSource =>
  NOTIFICATION_SOURCES.includes(v as NotificationSource)

// A source's icon and hue; a notification without one wears the bell.
export function sourceLook(source?: string): ResourceKind {
  return isNotificationSource(source) ? LOOKS[source] : resourceKind('system:notification')!
}
