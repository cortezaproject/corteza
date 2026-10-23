import type { HueName } from './hues'

// The icon and hue of each kind of page block, wherever the console shows
// one — the page builder's palette, a project's page preview. One glyph
// names one block kind.

export interface PageBlock {
  icon: string
  hue: HueName
}

const block = (icon: string, hue: HueName): PageBlock => ({ icon: `pi ${icon}`, hue })

export const PAGE_BLOCKS = {
  AgentChat: block('pi-sparkles', 'violet'),
  Automation: block('pi-bolt', 'orange'),
  Calendar: block('pi-calendar', 'teal'),
  Chart: block('pi-chart-bar', 'amber'),
  ChatbotInbox: block('pi-headphones', 'red'),
  Comment: block('pi-comments', 'indigo'),
  Content: block('pi-align-left', 'gray'),
  Custom: block('pi-code', 'gray'),
  File: block('pi-paperclip', 'emerald'),
  Geometry: block('pi-map', 'teal'),
  IFrame: block('pi-globe', 'blue'),
  Metric: block('pi-hashtag', 'blue'),
  Navigation: block('pi-link', 'slate'),
  Progress: block('pi-percentage', 'red'),
  Record: block('pi-objects-column', 'indigo'),
  RecordList: block('pi-list', 'blue'),
  RecordOrganizer: block('pi-th-large', 'purple'),
  RecordRevisions: block('pi-history', 'violet'),
  Tabs: block('pi-credit-card', 'rose'),
} satisfies Record<string, PageBlock>

export type PageBlockKind = keyof typeof PAGE_BLOCKS

// The block kind "Record"; undefined for a kind the table does not hold.
export function pageBlock(kind?: string | null): PageBlock | undefined {
  const key = String(kind || '')
  return Object.prototype.hasOwnProperty.call(PAGE_BLOCKS, key)
    ? PAGE_BLOCKS[key as PageBlockKind]
    : undefined
}
