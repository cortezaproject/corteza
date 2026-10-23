// A resource kind's tile for canvas drawings (the resource diagram): a
// rounded square in the kind's colour with its PrimeIcons glyph in white, as
// an SVG data URI, optionally ringed to mark it chosen.

import bolt from 'primeicons/raw-svg/bolt.svg?raw'
import book from 'primeicons/raw-svg/book.svg?raw'
import chartBar from 'primeicons/raw-svg/chart-bar.svg?raw'
import comments from 'primeicons/raw-svg/comments.svg?raw'
import database from 'primeicons/raw-svg/database.svg?raw'
import idCard from 'primeicons/raw-svg/id-card.svg?raw'
import link from 'primeicons/raw-svg/link.svg?raw'
import sitemap from 'primeicons/raw-svg/sitemap.svg?raw'
import sparkles from 'primeicons/raw-svg/sparkles.svg?raw'
import thLarge from 'primeicons/raw-svg/th-large.svg?raw'
import user from 'primeicons/raw-svg/user.svg?raw'
import windowMaximize from 'primeicons/raw-svg/window-maximize.svg?raw'

// Keyed by the PrimeIcons class a kind uses elsewhere in the console.
const GLYPHS = {
  'pi-bolt': bolt,
  'pi-book': book,
  'pi-chart-bar': chartBar,
  'pi-comments': comments,
  'pi-database': database,
  'pi-id-card': idCard,
  'pi-link': link,
  'pi-sitemap': sitemap,
  'pi-sparkles': sparkles,
  'pi-th-large': thLarge,
  'pi-user': user,
  'pi-window-maximize': windowMaximize,
}

// The drawing inside a 24-unit PrimeIcons SVG, without its <svg> wrapper.
const inner = raw =>
  String(raw || '')
    .replace(/^[\s\S]*?<svg[^>]*>/, '')
    .replace(/<\/svg>\s*$/, '')

// The tile is 30 units in a 38-unit frame, leaving room for the ring.
export const TILE_SIZE = 38

export const kindTileUri = (icon, color, ring = '') => {
  const halo = ring
    ? `<rect x="1.5" y="1.5" width="35" height="35" rx="11" fill="none" stroke="${ring}" stroke-width="3"/>`
    : ''
  const svg =
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${TILE_SIZE} ${TILE_SIZE}">${halo}` +
    `<rect x="4" y="4" width="30" height="30" rx="9" fill="${color}"/>` +
    `<g transform="translate(11 11) scale(0.6667)" fill="#fff">${inner(GLYPHS[icon])}</g></svg>`
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
}
