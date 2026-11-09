import type { ToastInput, ToastKind } from '../../stores/useToastStackStore'

const KINDS: Record<string, ToastKind> = {
  success: 'success',
  info: 'info',
  warn: 'warn',
  error: 'error',
}

const text = (v: unknown) => (v === undefined || v === null ? '' : String(v))

// A PrimeVue toast message as a stack item: its severity is the kind, its
// summary the title (the detail when it has none), and no `life` stays.
export function fromPrimeMessage(message: Record<string, any>): ToastInput {
  const summary = text(message.summary)
  const detail = text(message.detail)
  return {
    kind: KINDS[message.severity] ?? 'info',
    title: summary || detail,
    detail: summary ? detail : '',
    life: typeof message.life === 'number' ? message.life : undefined,
    source: message,
  }
}
