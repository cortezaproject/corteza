import { isHue } from './hues'
import type { HueName } from './hues'

// The icons a page can carry in the navigation without an image of its own,
// and how a page's `config.navItem.icon` reads: a preset is a `library` icon
// whose source is the icon's class and whose `style.hue` names the palette hue
// of its tile; a `link` or `attachment` icon is an image. A page offers only
// these presets; the server's page tools accept the same list.

export const PAGE_ICONS = [
  'pi pi-file',
  'pi pi-home',
  'pi pi-th-large',
  'pi pi-table',
  'pi pi-list',
  'pi pi-chart-bar',
  'pi pi-chart-line',
  'pi pi-calendar',
  'pi pi-users',
  'pi pi-user',
  'pi pi-inbox',
  'pi pi-envelope',
  'pi pi-briefcase',
  'pi pi-book',
  'pi pi-shopping-cart',
  'pi pi-cog',
]

export interface PagePreset {
  icon: string
  hue: HueName | ''
}

export interface PageNavIcon {
  type?: string
  src?: string
  style?: Record<string, string>
}

interface PageLike {
  config?: { navItem?: { icon?: PageNavIcon | null } }
}

const PRIME_CLASS = /^pi pi-[a-z0-9-]+$/

const navIconOf = (page?: PageLike | null): PageNavIcon | undefined =>
  page?.config?.navItem?.icon || undefined

// The preset a page's icon is, or null when it has none or an image; a hue
// outside the palette reads as none.
export const pagePreset = (page?: PageLike | null): PagePreset | null => {
  const icon = navIconOf(page)
  if (icon?.type !== 'library' || !PRIME_CLASS.test(icon.src || '')) return null
  const hue = icon.style?.hue
  return { icon: icon.src as string, hue: isHue(hue) ? hue : '' }
}

// The URL of a page's image icon, or '' when it has none or a preset: a
// `link` is a URL already, an `attachment` a path under `baseURL`.
export const pageIconImage = (page?: PageLike | null, baseURL = ''): string => {
  const icon = navIconOf(page)
  if (!icon?.src) return ''
  if (icon.type === 'link') return icon.src
  if (icon.type === 'attachment' || !icon.type) return `${baseURL}${icon.src}`
  return ''
}

// The nav icon a preset is stored as; no icon stores as {}. The hue is kept
// only beside an icon.
export const presetNavIcon = ({ icon, hue }: Partial<PagePreset> = {}): PageNavIcon => {
  if (!icon) return {}
  return hue ? { type: 'library', src: icon, style: { hue } } : { type: 'library', src: icon }
}

// A page config with its nav icon set to `preset`. No icon clears a preset and
// leaves an image, or no icon, as it is.
export const withPagePreset = <C extends PageLike['config']>(
  config: C,
  preset: Partial<PagePreset>,
): C => {
  if (!preset.icon && !pagePreset({ config })) return config
  return {
    ...config,
    navItem: { ...(config?.navItem || {}), icon: presetNavIcon(preset) },
  } as C
}
