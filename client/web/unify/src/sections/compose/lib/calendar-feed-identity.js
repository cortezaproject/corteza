import { compose } from '@planetcrust/human-js'
import { ITEM_ICONS, RESOURCE_KINDS, isHue } from '@planetcrust/human-vue'

// What a Calendar feed looks like: the icon its events and legend chip carry,
// and the colour they are drawn in. A feed following its source takes the
// module's icon and colour as the sidebar draws them (a reminder feed, the
// reminder's): its own colour, else the module kind's when it has an icon. A
// module with neither offers no such choice, and draws in the feed's colour.

export const hueColor = hue => `var(--p-${hue}-500)`

// The icon and colour the feed's source is drawn in; empty fields where it has
// none.
export function sourceIdentity(feed, module) {
  if (feed?.resource === compose.PageBlockCalendar.feedResources.reminder) {
    const { icon, hue } = RESOURCE_KINDS['system:reminder']
    return { icon, hue }
  }
  const meta = module?.meta || {}
  const icon = ITEM_ICONS.includes(meta.icon) ? meta.icon : ''
  const own = isHue(meta.color) ? meta.color : ''
  return { icon, hue: own || (icon ? RESOURCE_KINDS['compose:module'].hue : '') }
}

// Whether the feed can follow its source: the source has an icon or colour.
export function canFollowSource(feed, module) {
  return !!sourceIdentity(feed, module).hue
}

// What the calendar draws for a feed: its icon, the hue of that icon's tile,
// and the colour of its events.
export function feedIdentity(feed, module) {
  const custom = compose.PageBlockCalendar.makeColors(feed?.options?.color).color
  if (feed?.options?.colorSource !== 'module') return { icon: '', hue: '', color: custom }

  const { icon, hue } = sourceIdentity(feed, module)
  return { icon, hue: icon ? hue : '', color: hue ? hueColor(hue) : custom }
}
