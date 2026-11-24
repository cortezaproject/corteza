import { isHue } from './hues'
import { RESOURCE_KINDS } from './resourceKinds'

const DEFAULT_ICON = 'applications/default-app.png'

/**
 * Resolves the logo/icon URL for an application.
 * Handles bundled icons, API paths, and absolute URLs.
 * iconMap is provided by the host app (e.g. unify) so the lib stays asset-free.
 * A built-in `applications/…` path the map does not hold (one another product
 * provisioned) resolves to the default icon: nothing serves those paths.
 */
export function resolveAppLogoUrl(
  app: any,
  apiBaseUrl: string,
  iconMap: Record<string, string> = {},
): string {
  const logo = app?.unify?.logo || app?.unify?.icon || ''

  if (!logo) return iconMap[DEFAULT_ICON] || ''

  if (iconMap[logo]) return iconMap[logo]

  if (logo.startsWith('applications/')) return iconMap[DEFAULT_ICON] || ''

  const apiSystem = '/api/system'
  const base = new URL(apiBaseUrl, window.location.origin).toString()
  if (logo.startsWith(apiSystem)) {
    return base.substring(0, base.length - apiSystem.length) + logo
  }

  if (logo.startsWith('/') || logo.startsWith('http')) return logo
  return base.substring(0, base.length - apiSystem.length) + '/' + logo
}

/**
 * An `<img>` error handler that shows the default application icon instead of
 * a broken image, once: a default that fails too is left as it is.
 */
export function appIconFallback(iconMap: Record<string, string> = {}) {
  return (event: Event) => {
    const img = event.target as HTMLImageElement | null
    const fallback = iconMap[DEFAULT_ICON]
    if (!img || !fallback || img.dataset.iconFallback) return

    img.dataset.iconFallback = '1'
    img.src = fallback
  }
}

const shippedImage = (path: string) => !path || path.startsWith('applications/')

/** An application shows a logo of its own: one uploaded, or one given by address. */
export function hasOwnAppLogo(app: any): boolean {
  const u = app?.unify || {}
  return (
    (!!u.logoID && u.logoID !== '0') ||
    (!!u.iconID && u.iconID !== '0') ||
    !shippedImage(u.logo || '') ||
    !shippedImage(u.icon || '')
  )
}

/**
 * The icon tile an application draws: its own icon and colour; with neither an
 * icon nor a logo of its own, the application kind's; with only a logo, none
 * (the logo is drawn instead).
 */
export function appTile(app: any): { icon: string; hue: string } {
  const own = app?.meta || {}
  const hue = isHue(own.color) ? own.color : ''
  if (own.icon) return { icon: own.icon, hue }
  if (hasOwnAppLogo(app)) return { icon: '', hue: '' }
  const kind = RESOURCE_KINDS['system:application']
  return { icon: kind.icon, hue: hue || kind.hue }
}
