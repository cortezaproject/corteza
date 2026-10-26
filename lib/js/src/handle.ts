// The pattern the server holds every handle to (server/pkg/handle).
export const HANDLE_PATTERN = /^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$/

// A handle made from a name: accents dropped, lower case, words joined by `_`.
// `fallback` when the name gives nothing, and in front of what it gives when
// that is not a handle on its own ("2nd copy" → `field_2nd_copy`).
export function handleFrom(text: unknown, fallback = ''): string {
  const words = String(text ?? '')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/ß/g, 'ss')
    .toLowerCase()
    .split(/[^0-9a-z]+/)
    .filter(Boolean)

  if (!words.length) return fallback

  const handle = words.join('_')
  if (HANDLE_PATTERN.test(handle) || !fallback) return handle
  return `${fallback}_${handle}`
}

// `base`, or `base_2`, `base_3`, … — the first that is not `taken` (compared
// without case) and not refused by `reserved`.
export function uniqueHandle(
  base: string,
  taken: Iterable<string | undefined> = [],
  reserved: (handle: string) => boolean = () => false,
): string {
  const used = new Set([...taken].filter(Boolean).map(h => String(h).toLowerCase()))
  const free = (h: string) => !used.has(h.toLowerCase()) && !reserved(h)
  if (free(base)) return base
  for (let n = 2; ; n++) if (free(`${base}_${n}`)) return `${base}_${n}`
}
