import { computed, ref, toValue, type MaybeRefOrGetter } from 'vue'

/** The error type the server answers when the stamp sent is older than the stored one. */
export const STALE_DATA = 'staleData'

/** What the stored version says about the save that won, for the dialog. */
export interface SaveConflictInfo {
  updatedAt?: string | number | Date | null
  updatedBy?: string | null
}

export interface SaveConflictOptions<T> {
  /** The stamp the resource was loaded with: its updatedAt, or createdAt until the first update. */
  stamp: MaybeRefOrGetter<string | number | Date | null | undefined>
  /** Sends the draft carrying the stamp; `undefined` writes regardless of who saved since. */
  save: (updatedAt: string | undefined) => Promise<T>
  /** Replaces the draft with the stored version. */
  reload: () => Promise<unknown> | unknown
  /** Optional: fetches who saved and when, so the dialog can say so. */
  inspect?: () => Promise<SaveConflictInfo | undefined>
}

/** An API client error whose type names a stale stamp. */
export function isStaleError(e: unknown): boolean {
  return !!e && typeof e === 'object' && (e as { type?: unknown }).type === STALE_DATA
}

function toStamp(v: string | number | Date | null | undefined): string | undefined {
  if (v === null || v === undefined || v === '') return undefined
  const d = v instanceof Date ? v : new Date(v)
  return Number.isNaN(d.getTime()) ? undefined : d.toISOString()
}

/**
 * The save path of a screen editing one resource, made safe against another
 * person saving in between: `run()` sends the draft with the stamp it was loaded
 * with, and a stale answer opens the conflict instead of surfacing as a failure.
 * The screen then offers to keep editing, reload theirs, or overwrite with its own.
 *
 *   const { run, open, conflict, overwrite, reload, keepEditing } = useSaveConflict({
 *     stamp: () => module.value.updatedAt ?? module.value.createdAt,
 *     save: updatedAt => store.update({ ...payload, updatedAt }),
 *     reload: load,
 *   })
 *   const saved = await run()   // undefined when a conflict opened
 *
 * `run()` rethrows anything that is not a stale answer, so the caller's error
 * handling stays as it was.
 */
export function useSaveConflict<T>(options: SaveConflictOptions<T>) {
  const conflict = ref<SaveConflictInfo | null>(null)
  const busy = ref(false)
  const open = computed(() => conflict.value !== null)

  async function run(): Promise<T | undefined> {
    busy.value = true
    try {
      return await options.save(toStamp(toValue(options.stamp)))
    } catch (e) {
      if (!isStaleError(e)) throw e
      let info: SaveConflictInfo | undefined
      try {
        info = await options.inspect?.()
      } catch {
        // the conflict stands whatever the lookup says
      }
      conflict.value = info ?? {}
      return undefined
    } finally {
      busy.value = false
    }
  }

  async function overwrite(): Promise<T> {
    busy.value = true
    try {
      const saved = await options.save(undefined)
      conflict.value = null
      return saved
    } finally {
      busy.value = false
    }
  }

  async function reload(): Promise<void> {
    busy.value = true
    try {
      await options.reload()
      conflict.value = null
    } finally {
      busy.value = false
    }
  }

  function keepEditing(): void {
    conflict.value = null
  }

  return { conflict, open, busy, run, overwrite, reload, keepEditing }
}
