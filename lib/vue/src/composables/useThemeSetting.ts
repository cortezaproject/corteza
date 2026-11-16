import { watch } from 'vue'
import { useOsColorScheme } from './useBrandLogo'
import { useTheme, type Theme } from './useTheme'

/** The theme a setting draws in: light or dark as set, else the system's. */
export function resolveTheme(setting?: string): Theme {
  if (setting === 'light' || setting === 'dark') return setting
  return useOsColorScheme().value
}

let stopFollowing: (() => void) | undefined

/**
 * Draws a theme setting with `apply`, and while it is the system's keeps
 * redrawing as the system's colour scheme changes. Each call replaces the last.
 */
export function followTheme(setting: string | undefined, apply: (theme: Theme) => void = useTheme) {
  stopFollowing?.()
  stopFollowing = undefined
  apply(resolveTheme(setting))

  if (setting === 'light' || setting === 'dark') return
  stopFollowing = watch(useOsColorScheme(), scheme => apply(scheme))
}
