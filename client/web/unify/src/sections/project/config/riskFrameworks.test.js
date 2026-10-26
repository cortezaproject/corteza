import { describe, expect, it } from 'vitest'
import {
  FRAMEWORK_ICONS,
  frameworkFromApi,
  frameworkHue,
  frameworkIcon,
  frameworkFromForm,
  frameworkOptions,
  frameworkPayload,
  frameworkToForm,
  handleFrom,
  scenarioFromApi,
  scenarioKindHue,
  scenarioKindIcon,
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
    expect(handleFrom('UK GDPR (2021)!')).toBe('uk_gdpr_2021')
    expect(handleFrom('2030 Targets')).toBe('framework_2030_targets')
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

describe('kind and framework icons', () => {
  it('gives each scenario kind its icon and hue, else a neutral one', () => {
    expect([scenarioKindIcon('harm'), scenarioKindHue('harm')]).toEqual([
      'pi pi-exclamation-triangle',
      'red',
    ])
    expect([scenarioKindIcon('benefit'), scenarioKindHue('benefit')]).toEqual([
      'pi pi-arrow-up-right',
      'green',
    ])
    expect([scenarioKindIcon('other'), scenarioKindHue('other')]).toEqual(['pi pi-circle', 'gray'])
  })

  it('shows the shield on the rights framework, a stored icon, else the sitemap', () => {
    expect(frameworkIcon({ builtin: true, icon: 'pi pi-sun' })).toBe('pi pi-shield')
    expect(frameworkIcon({ icon: 'pi pi-sun' })).toBe('pi pi-sun')
    expect(frameworkIcon({ icon: '' })).toBe('pi pi-sitemap')
    expect(frameworkIcon(null)).toBe('pi pi-sitemap')
    expect(FRAMEWORK_ICONS).toHaveLength(16)
    expect(FRAMEWORK_ICONS).toContain('pi pi-sitemap')
  })

  it('reads a stored colour only when the palette has it', () => {
    expect(frameworkHue({ color: 'teal' })).toBe('teal')
    expect(frameworkHue({ color: 'chartreuse' })).toBe('')
    expect(frameworkHue({ color: '' })).toBe('')
  })

  it('reads and writes the icon and colour through meta', () => {
    const f = frameworkFromApi({
      projectRiskFrameworkID: '3',
      handle: 'bio',
      name: 'Biodiversity',
      meta: { icon: 'pi pi-sun', color: 'emerald' },
    })
    expect([f.icon, f.color]).toEqual(['pi pi-sun', 'emerald'])
    expect(frameworkPayload(f)).toMatchObject({ icon: 'pi pi-sun', color: 'emerald' })
    expect(frameworkPayload({ ...f, icon: undefined, color: undefined })).toMatchObject({
      icon: '',
      color: '',
    })
  })
})
