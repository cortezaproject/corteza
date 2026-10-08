import { describe, expect, it } from 'vitest'
import compose from '../../index.js'
import source from './View.vue?raw'

// TL;DR: every route the namespace view sends someone to is one the app has.
// Example: a missing namespace redirected to `root`, a name only the raw route
// tree carries; the section registers its children, so the user was left on a
// blank page with a toast.
const names = routes =>
  routes.flatMap(r => [...(r.name ? [r.name] : []), ...names(r.children || [])])

describe('Namespace view redirects', () => {
  it('names only registered routes', () => {
    const registered = new Set(names(compose.routes))
    const targets = [...source.matchAll(/router\.replace\(\{ name: '([^']+)'/g)].map(m => m[1])

    expect(targets.length).toBeGreaterThan(0)
    for (const name of targets) expect(registered.has(name), name).toBe(true)
  })
})
