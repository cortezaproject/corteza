import { fmt } from '@planetcrust/human-js'

export function locFullDateTime(d: unknown): string {
  // Thursday, September 4, 1986 8:30 PM
  return fmt.fullDateTime(d)
}

export function locDateTime(d: unknown): string {
  // Sep 4, 1986, 8:30 PM
  return fmt.fullDateTime(d, { dateStyle: 'medium', timeStyle: 'short' })
}

export function locDate(d: unknown): string {
  // 09/04/1986
  return fmt.date(d)
}
