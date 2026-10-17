// A context message is what the agent was told about a turn — the time, what
// the caller's screen showed — and not part of the exchange between people.
export function exchangeMessages<T extends { role?: string }>(messages: T[]): T[] {
  return messages.filter(m => m.role !== 'context')
}
