// The name Home greets a person by: their full name as their profile holds it,
// titles included, else their handle or email; '' when they have none.
export function greetingName(user) {
  return String(user?.name || user?.handle || user?.email || '')
    .trim()
    .replace(/\s+/g, ' ')
}
