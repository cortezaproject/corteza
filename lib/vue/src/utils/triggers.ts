// A workflow trigger in words: "Compose - Record · After Update" for its
// resource type and event, or the resource alone when it has no event.

export interface TriggerLike {
  resourceType?: string
  eventType?: string
}

const titleWords = (s: string) =>
  s
    .split(/(?=[A-Z])/)
    .map(w => w.charAt(0).toUpperCase() + w.slice(1).toLowerCase())
    .join(' ')

export function triggerResourceLabel(resourceType = ''): string {
  return resourceType
    .split(':')
    .map(part =>
      part
        .split('-')
        .map(w => w.charAt(0).toUpperCase() + w.slice(1).toLowerCase())
        .join(' '),
    )
    .join(' - ')
}

export function triggerEventLabel(eventType = ''): string {
  return eventType ? titleWords(eventType.replace('on', '')) : ''
}

export function triggerLabel(trg: TriggerLike = {}): string {
  if (!trg.resourceType) return ''
  const resource = triggerResourceLabel(trg.resourceType)
  const event = triggerEventLabel(trg.eventType)
  return event ? `${resource} · ${event}` : resource
}

// The same, shortened for a list: the resource's last part only ("Record ·
// After Update"); the full label belongs in the hover.
export function triggerShortLabel(trg: TriggerLike = {}): string {
  if (!trg.resourceType) return ''
  const resource = triggerResourceLabel(trg.resourceType.split(':').pop())
  const event = triggerEventLabel(trg.eventType)
  return event ? `${resource} · ${event}` : resource
}
