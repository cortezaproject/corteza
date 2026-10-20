import { initialsOf, userAvatarColors, userAvatarSrc, userDisplayName } from './avatars'

// What a mention chip shows for its user beside the name: their picture, or
// their initials in their colours.
export interface MentionAvatar {
  src?: string
  initials: string
  color?: string
  bgColor?: string
}

type AvatarUser = Parameters<typeof userAvatarSrc>[1] & { name?: string; handle?: string }

// A colour goes into inline style, so only a hex literal is taken.
const HEX = /^#[0-9a-f]{3,8}$/i

export function mentionAvatarOf(baseURL: string, user: AvatarUser): MentionAvatar {
  return {
    src: userAvatarSrc(baseURL, user),
    initials: initialsOf(userDisplayName(user)),
    ...userAvatarColors(user),
  }
}

const MENTION = 'span[data-type="mention"][data-id]'

// The user IDs the mention chips in `html` name, each once.
export function mentionIDs(html: string): string[] {
  if (!html || !html.includes('data-type="mention"')) return []
  const doc = new DOMParser().parseFromString(html, 'text/html')
  return [
    ...new Set([...doc.querySelectorAll(MENTION)].map(el => el.getAttribute('data-id') || '')),
  ].filter(Boolean)
}

// Puts each mention's avatar in front of its name, for display only: the
// stored chip is the span the server allow-lists, and this adds to a copy of
// it. `personOf` answers null for a user it cannot picture, whose chip stays
// as it is. Only values built here go in — the DOM escapes the initials, a
// colour must be a hex literal, and the picture is the system API's URL.
export function decorateMentions(
  html: string,
  personOf: (userID: string) => MentionAvatar | null | undefined,
): string {
  if (!html || !html.includes('data-type="mention"')) return html
  const doc = new DOMParser().parseFromString(html, 'text/html')
  for (const span of doc.querySelectorAll(MENTION)) {
    const person = personOf(span.getAttribute('data-id') || '')
    if (!person) continue
    let avatar: HTMLElement
    if (person.src) {
      const img = doc.createElement('img')
      img.setAttribute('src', person.src)
      img.setAttribute('alt', '')
      avatar = img
    } else {
      avatar = doc.createElement('span')
      avatar.textContent = person.initials
      if (person.color && HEX.test(person.color)) avatar.style.color = person.color
      if (person.bgColor && HEX.test(person.bgColor)) avatar.style.backgroundColor = person.bgColor
    }
    avatar.className = 'mention-avatar'
    span.prepend(avatar)
  }
  return doc.body.innerHTML
}
