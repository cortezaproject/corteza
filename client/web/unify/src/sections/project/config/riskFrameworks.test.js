import { describe, expect, it } from 'vitest'
import {
  frameworkFromApi,
  frameworkFromForm,
  frameworkOptions,
  frameworkPayload,
  frameworkToForm,
  handleFrom,
  scenarioFromApi,
  scenarioMatches,
  severityKey,
  scenarioPayload,
  withSelected,
} from './riskFrameworks'

const custom = frameworkFromApi({
  projectRiskFrameworkID: '3',
  handle: 'biodiversity',
  name: 'Biodiversity',
  meta: {
    chapters: ['Land'],
    values: [{ chapter: 'Land', label: 'Habitat integrity', ref: 'GBF Target 1' }],
    parties: ['Local communities'],
    groups: [{ label: 'Indigenous peoples', note: 'FPIC applies' }],
    triggersHarm: [{ label: 'Under-mapped habitat', blurb: 'Gaps in survey data' }],
    triggersBenefit: [{ label: 'Weekly detection' }],
    vectorsHarm: [{ label: 'Scale' }],
  },
})

describe('framework options', () => {
  // The built-in framework offers the FRIA taxonomies by key, with harm and
  // benefit drawing different triggers and vectors.
  it('resolves the built-in rights framework to taxonomy keys', () => {
    const harm = frameworkOptions(null, 'harm')
    const benefit = frameworkOptions({ handle: 'rights' }, 'benefit')
    expect(harm.values.find(v => v.key === 'humanDignity')).toMatchObject({
      label: 'fria.rights.humanDignity.label',
      chapter: 'dignity',
    })
    expect(harm.triggers[0].key).toBe('dataQualityIssue')
    expect(benefit.triggers[0].key).toBe('consistencyAtScale')
    expect(benefit.vectors.map(v => v.key)).toContain('explanationAid')
    expect(harm.chapters[0]).toEqual({ key: 'dignity', label: 'I · fria.rightsChapters.dignity' })
  })

  // A custom framework's options are stored by label; a value's key is its
  // label, never its reference.
  it('resolves a custom framework to its labels', () => {
    const harm = frameworkOptions(custom, 'harm')
    const benefit = frameworkOptions(custom, 'benefit')
    expect(harm.triggers).toEqual([
      { key: 'Under-mapped habitat', label: 'Under-mapped habitat', blurb: 'Gaps in survey data' },
    ])
    expect(benefit.triggers.map(o => o.key)).toEqual(['Weekly detection'])
    expect(harm.values[0]).toMatchObject({ key: 'Habitat integrity', blurb: 'GBF Target 1' })
    expect(harm.groups[0]).toMatchObject({ key: 'Indigenous peoples', blurb: 'FPIC applies' })
    expect(harm.parties.map(p => p.key)).toEqual(['Local communities'])
  })

  it('keeps a stored value that no option names', () => {
    const list = withSelected([{ key: 'a', label: 'A' }], ['a', 'Gone'])
    expect(list.map(o => [o.key, o.label, !!o.unknown])).toEqual([
      ['a', 'A', false],
      ['Gone', 'Gone', true],
    ])
  })
})

describe('framework editor', () => {
  it('round-trips a framework through the text form', () => {
    const back = frameworkFromForm(frameworkToForm(custom))
    expect(frameworkPayload(back)).toEqual(frameworkPayload(custom))
  })

  it('reads lines, dashes and pipes, and adds a value’s chapter', () => {
    const f = frameworkFromForm({
      ...frameworkToForm(custom),
      chapters: '',
      values: 'Water | River flow | Target 2\nClean air',
      triggersHarm: 'Drift — model goes stale\nMisuse',
    })
    expect(f.chapters).toEqual(['Water'])
    expect(f.values).toEqual([
      { chapter: 'Water', label: 'River flow', ref: 'Target 2' },
      { label: 'Clean air' },
    ])
    expect(f.triggersHarm).toEqual([
      { label: 'Drift', blurb: 'model goes stale' },
      { label: 'Misuse' },
    ])
  })

  it('suggests a handle from the name', () => {
    expect(handleFrom('UK GDPR (2021)!')).toBe('uk-gdpr-2021')
    expect(handleFrom('2030 Targets')).toBe('targets')
  })
})

describe('scenarios', () => {
  it('reads an unmarked scenario as a harm under the built-in framework', () => {
    const s = scenarioFromApi({ projectFriaScenarioID: '1', meta: {} })
    expect([s.kind, s.framework]).toEqual(['harm', 'rights'])
  })

  it('round-trips every field and names its framework and kind', () => {
    const s = scenarioFromApi({
      projectFriaScenarioID: '2',
      aiSystemID: '9',
      title: 'Habitat scored low',
      severity: 'high',
      updatedAt: 'U',
      meta: {
        kind: 'benefit',
        framework: 'biodiversity',
        triggerTypes: ['Weekly detection'],
        rights: ['Habitat integrity'],
        vulnerableGroupsNotes: 'n',
      },
    })
    expect(scenarioPayload(s)).toMatchObject({
      aiSystemID: '9',
      title: 'Habitat scored low',
      severity: 'high',
      kind: 'benefit',
      framework: 'biodiversity',
      triggerTypes: ['Weekly detection'],
      rights: ['Habitat integrity'],
      vulnerableGroupsNotes: 'n',
      updatedAt: 'U',
    })
  })
})

describe('scenarioMatches', () => {
  const harm = {
    title: 'Under-ranking',
    description: 'Scores drift',
    kind: 'harm',
    severity: 'high',
  }
  const benefit = {
    title: 'Faster decisions',
    description: '',
    kind: 'benefit',
    severity: 'medium',
  }

  it('keys a severity by its kind', () => {
    expect(severityKey(harm)).toBe('harm-high')
    expect(severityKey(benefit)).toBe('benefit-medium')
  })

  it('filters by kind and by any of the chosen severities', () => {
    expect(scenarioMatches(harm)).toBe(true)
    expect(scenarioMatches(harm, { kind: 'benefit', severity: [] })).toBe(false)
    expect(scenarioMatches(harm, { kind: '', severity: ['harm-high', 'benefit-medium'] })).toBe(
      true,
    )
    expect(scenarioMatches(benefit, { kind: '', severity: ['harm-medium'] })).toBe(false)
  })

  it('searches the title and the description', () => {
    expect(scenarioMatches(harm, {}, 'drift')).toBe(true)
    expect(scenarioMatches(benefit, {}, 'drift')).toBe(false)
  })
})
