import { computed, toValue, type ComputedRef, type MaybeRefOrGetter } from 'vue'
import { useDeferredBusy } from './useDeferredBusy'

/**
 * Whether a view still shows its loading state: true while `loading`, and,
 * once its placeholders have appeared (after `delay`), until they have been up
 * for at least `minimum`, so they never blink in and straight out. Branch on it
 * where the view picks placeholders over content. CCardGrid and CTableSkeleton
 * wait the same `delay` before drawing, so work that beats it shows neither.
 *
 * @example
 * const pending = useHeldLoading(loading)
 * // loading true for 80ms  → pending for 80ms, no placeholders drawn
 * // loading true for 200ms → placeholders from 150ms, pending until 650ms
 * // loading true for 900ms → pending until 900ms
 */
export function useHeldLoading(
  loading: MaybeRefOrGetter<boolean>,
  { delay = 150, minimum = 500 }: { delay?: number; minimum?: number } = {},
): ComputedRef<boolean> {
  const shown = useDeferredBusy(loading, { delay, minimum })
  return computed(() => toValue(loading) || shown.value)
}
