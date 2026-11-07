interface DigestNotification {
  notificationID: string
  createdAt?: string | Date
  kind?: string
  config?: {
    title?: string
    link?: string
    recordID?: string
    pageID?: string
  }
}

export interface NotificationGroup<N extends DigestNotification = DigestNotification> {
  latest: N
  members: N[]
}

const isSet = (v?: string) => !!v && v !== '0'

// What a notification is about: what it opens (its link, record or page),
// else its title; one without any of these stands alone.
export function subjectOf(n: DigestNotification): string {
  const c = n.config || {}
  if (c.link) return `link:${c.link}`
  if (isSet(c.recordID)) return `record:${c.recordID}`
  if (isSet(c.pageID)) return `page:${c.pageID}`
  if (c.title) return `title:${c.title}`
  return `id:${n.notificationID}`
}

const time = (n: DigestNotification) => (n.createdAt ? new Date(n.createdAt).getTime() : 0)

// Notifications about the same subject as one group, newest group first, each
// headed by its newest member.
export function groupNotifications<N extends DigestNotification>(
  list: N[],
): NotificationGroup<N>[] {
  const bySubject = new Map<string, N[]>()
  for (const n of [...list].sort((a, b) => time(b) - time(a))) {
    const key = subjectOf(n)
    const members = bySubject.get(key)
    if (members) members.push(n)
    else bySubject.set(key, [n])
  }
  return [...bySubject.values()].map(members => ({ latest: members[0], members }))
}
