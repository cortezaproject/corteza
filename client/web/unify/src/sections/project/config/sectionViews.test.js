import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { sectionBody, sectionHasViews, viewSections } from './sectionBodies'

// The source of a section's body, loaded the way the shell loads it.
const bodySource = async (stage, section) => {
  const body = sectionBody(stage, section)
  const loaded = await body?.__asyncLoader?.()
  const file = (loaded?.default || loaded)?.__file
  return { loaded: loaded?.default || loaded, source: file ? readFileSync(file, 'utf8') : '' }
}

describe('the cards / list toggle', () => {
  it('offers a list view behind every section that shows the toggle', async () => {
    const lacking = []
    for (const { stage, section } of viewSections()) {
      const { loaded, source } = await bodySource(stage, section)
      const takesView = !!loaded?.props?.view
      const drawsList = /view === '(list|cards)'|:view="view"/.test(source)
      if (!takesView || !drawsList) lacking.push(`${stage}.${section}`)
    }
    expect(lacking).toEqual([])
  }, 60000)

  it('is offered on every card register that has a list view', () => {
    for (const [stage, section] of [
      ['setup', 'gates'],
      ['setup', 'history'],
      ['build', 'connections'],
      ['build', 'customApp'],
      ['comply', 'euAiAct'],
      ['comply', 'iso42001'],
      ['comply', 'gdpr'],
      ['comply', 'nistAiRmf'],
    ]) {
      expect(sectionHasViews(stage, section), `${stage}.${section}`).toBe(true)
    }
  })
})
