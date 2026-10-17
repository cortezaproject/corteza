// A context message is what the agent was told about a turn — the time, what
// the caller's screen showed — and a summary stands in for earlier turns when
// the conversation was compacted; neither is part of the exchange between
// people.
const notExchanged = new Set(['context', 'summary'])

export function exchangeMessages<T extends { role?: string }>(messages: T[]): T[] {
  return messages.filter(m => !notExchanged.has(m.role ?? ''))
}
