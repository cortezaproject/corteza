import { compose } from '@planetcrust/human-js'
import { ITEM_ICONS, RESOURCE_KINDS, isHue } from '@planetcrust/human-vue'

// What a Calendar feed looks like: the icon its events and legend chip carry,
// and the colour they are drawn in. A feed following its source takes the
// module's own icon and colour (a reminder feed, the reminder's), each only
// where the module picked one; what the module has not picked comes from the
// feed: its colour, and no icon. A module with neither offers no such choice.

export const hueColor = hue => `var(--p-${hue}-500)`

// The icon and colour the feed's source has of its own; empty fields where it
// picked none.
export function sourceIdentity(feed, module) {
  if (feed?.resource === compose.PageBlockCalendar.feedResources.reminder) {
    const { icon, hue } = RESOURCE_KINDS['system:reminder']
    return { icon, hue }
  }
  const meta = module?.meta || {}
  return {
    icon: ITEM_ICONS.includes(meta.icon) ? meta.icon : '',
    hue: isHue(meta.color) ? meta.color : '',
  }
}

// Which "follow the source" choice the feed can offer: 'full' (icon and
// colour, or a reminder), 'icon' (an icon but no colour), or '' (nothing to
// follow, so only a custom colour).
export function sourceOffer(feed, module) {
  const { icon, hue } = sourceIdentity(feed, module)
  if (hue) return 'full'
  if (icon) return 'icon'
  return ''
}

// What the calendar draws for a feed: its icon, the hue of that icon's tile
// (the module's own colour, else a module's kind colour, as the console draws an
// item tile), and the colour of its events (the module's own, else the feed's).
export function feedIdentity(feed, module) {
  const custom = compose.PageBlockCalendar.makeColors(feed?.options?.color).color
  if (feed?.options?.colorSource !== 'module') return { icon: '', hue: '', color: custom }

  const { icon, hue } = sourceIdentity(feed, module)
  return {
    icon,
    hue: icon ? hue || RESOURCE_KINDS['compose:module'].hue : '',
    color: hue ? hueColor(hue) : custom,
  }
}
