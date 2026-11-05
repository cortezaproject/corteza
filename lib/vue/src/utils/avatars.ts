export interface AvatarPerson {
  id: string
  name: string
  // What the avatar's tooltip says; the name when empty.
  tooltip?: string
  // Their uploaded picture; initials when empty.
  src?: string
  // Initials colours; the theme's when empty.
  color?: string
  bgColor?: string
}

export interface AvatarStack<P extends AvatarPerson> {
  shown: (P & { initials: string })[]
  more: number
}

// The words of a name, split at spaces and punctuation ("test.bar@x" reads
// as test, bar, x).
const nameWords = (name: string) =>
  String(name || '')
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean)

// Ways to shorten a name to two letters, the usual one first.
const initialsOptions = (name: string) => {
  const w = nameWords(name)
  if (!w.length) return ['?']
  const [first, second] = w
  const last = w[w.length - 1]
  return [
    second ? first[0] + second[0] : first.slice(0, 2),
    first[0] + last[0],
    first.slice(0, 2),
    ...(second ? [first[0] + second.slice(0, 2)] : []),
  ].map(x => x.toUpperCase())
}

// A name's usual two-letter initials.
export const initialsOf = (name: string) => initialsOptions(name)[0]

// The first letter of a name, capitalised, as a tile shows it; empty for a
// name with no letter or digit.
export const initialOf = (name: string) => nameWords(name)[0]?.[0]?.toUpperCase() ?? ''

// The first `max` people as avatars, each with initials no other shown avatar
// has where the names allow it, and how many more there are.
export function avatarStack<P extends AvatarPerson>(people: P[], max = 3): AvatarStack<P> {
  const used = new Set<string>()
  const shown = (people || []).slice(0, max).map(p => {
    const options = initialsOptions(p.name)
    const initials = options.find(o => !used.has(o)) || options[0]
    used.add(initials)
    return { ...p, initials }
  })
  return { shown, more: Math.max((people || []).length - max, 0) }
}

type AvatarUser = {
  userID?: string
  name?: string
  handle?: string
  email?: string
  meta?: { avatarID?: string; avatarKind?: string; avatarColor?: string; avatarBgColor?: string }
}

// What a user is called where there is room for one line: their name, else
// their handle, else their email, else their ID.
export function userDisplayName(user?: AvatarUser | null): string {
  if (!user) return ''
  return user.name || user.handle || user.email || user.userID || ''
}

// Where a user's uploaded avatar picture is served from, or '' when they have
// none; everyone else is shown by initials. `baseURL` is the system API's.
export function userAvatarSrc(baseURL: string, user?: AvatarUser): string {
  const { avatarID, avatarKind } = user?.meta || {}
  if (avatarKind !== 'avatar' || !avatarID || avatarID === '0') return ''
  return `${baseURL}/attachment/avatar/${avatarID}/original/profile-photo-avatar`
}

// The colours a user picked for their initials; a missing one is the theme's.
export function userAvatarColors(user?: AvatarUser): { color?: string; bgColor?: string } {
  const { avatarColor, avatarBgColor } = user?.meta || {}
  return { color: avatarColor || undefined, bgColor: avatarBgColor || undefined }
}

// A system user as a person for an avatar stack: their picture when they
// uploaded one, their colours when they picked some, named for the tooltip.
// `baseURL` is the system API's.
export function userAvatarPerson(baseURL: string, user: AvatarUser): AvatarPerson {
  return {
    id: String(user.userID || ''),
    name: userDisplayName(user),
    src: userAvatarSrc(baseURL, user),
    ...userAvatarColors(user),
  }
}
