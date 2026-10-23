import { describe, expect, it } from 'vitest'
import { HUES } from '@planetcrust/human-vue'
import {
  CHANGELOG,
  landingSection,
  OPERATIONS,
  PUBLISH,
  readableStage,
  readsSectionOf,
  sectionAreaOf,
  STAGES,
  stageByKey,
  stageIndex,
  subOf,
  withSubs,
} from './stages'

// The stage order and each stage's section list are the design's fixed
// vocabulary: the stage bar, the nav and every cross-reference ("Build ›
// Pages") read from here, so a drift here mislabels the whole console.
describe('STAGES', () => {
  it('walks the six stages in the designed order', () => {
    expect(STAGES.map(s => s.key)).toEqual([
      'setup',
      'context',
      'build',
      'govern',
      'manage',
      'comply',
    ])
  })

  it.each([
    [
      'setup',
      [
        'members',
        'gates',
        'auth',
        'encryption',
        'aiProviders',
        'infraProviders',
        'clients',
        'cdn',
        'connections',
        'history',
      ],
    ],
    ['context', ['policies', 'sensitiveData', 'riskScenarios']],
    [
      'build',
      [
        'dataLayer',
        'connections',
        'automations',
        'agents',
        'roles',
        'permissions',
        'users',
        'pages',
        'customApp',
        'chatbots',
        'externalForms',
        'pwa',
        'other',
        'guide',
      ],
    ],
    [
      'govern',
      [
        'sensitiveData',
        'dpia',
        'knowledgeBases',
        'aiSystems',
        'riskScenarios',
        'runtimeEnforcement',
        'monitoringRules',
        'residualRisk',
      ],
    ],
    [
      'manage',
      [
        'my',
        'watching',
        'triage',
        'nearBreach',
        'major',
        'board',
        'overview',
        'approvals',
        'incidents',
        'features',
        'privacy',
        'tasks',
        'reviews',
        'backlog',
      ],
    ],
    ['comply', ['euAiAct', 'iso42001', 'uk', 'gdpr']],
  ])('%s lists its sections in order', (key, sections) => {
    expect(stageByKey(key).sections.map(s => s.key)).toEqual(sections)
  })

  it('names a palette hue on every stage and section', () => {
    for (const stage of [...STAGES, PUBLISH, CHANGELOG, OPERATIONS]) {
      expect(HUES, stage.key).toHaveProperty(stage.hue)
      for (const section of stage.sections) expect(HUES, section.key).toHaveProperty(section.hue)
    }
  })

  it('carries label, lead and icon keys on every section', () => {
    for (const stage of STAGES) {
      for (const section of stage.sections) {
        expect(section.labelKey).toBe(`project.console.sections.${section.key}`)
        expect(section.leadKey).toBe(`project.console.leads.${section.key}`)
        expect(section.icon).toMatch(/^pi pi-/)
      }
    }
  })

  it('puts every Manage section in a declared group', () => {
    const manage = stageByKey('manage')
    expect(manage.nav).toBe('groups')
    const groups = manage.groups.map(g => g.key)
    for (const section of manage.sections) expect(groups).toContain(section.group)
  })

  it('resolves publish, changelog and operations outside the sequence', () => {
    expect(stageByKey('publish')).toBe(PUBLISH)
    expect(stageByKey('changelog')).toBe(CHANGELOG)
    expect(stageByKey('operations')).toBe(OPERATIONS)
    expect(stageIndex('publish')).toBe(-1)
    expect(stageIndex('operations')).toBe(-1)
    expect(stageByKey('nope')).toBeNull()
  })

  // Operations is the live version's Manage, without the stage bar.
  it('gives operations the grouped Manage sections', () => {
    const manage = stageByKey('manage')
    expect(OPERATIONS.nav).toBe('groups')
    expect(OPERATIONS.sections).toBe(manage.sections)
    expect(OPERATIONS.groups.map(g => g.labelKey)).toEqual([
      'project.console.groups.work',
      'project.console.groups.categories',
    ])
  })

  // My work lists across categories: no matrix area, read with any category.
  it('reads the work view whenever a category is read', () => {
    const manage = stageByKey('manage')
    const my = manage.sections.find(s => s.key === 'my')
    expect(my.view).toBe(true)
    expect(readsSectionOf(manage, my, area => area === 'manage.incidents')).toBe(true)
    expect(readsSectionOf(manage, my, () => false)).toBe(false)
    expect(readsSectionOf(manage, my, area => area === 'manage.my')).toBe(false)
  })

  // Pages opens one page from its tree, and Automations lists TAQs and
  // workflows together, filtered by type: neither has sub-items.
  it('gives no section sub-items', () => {
    const all = [...STAGES, PUBLISH, CHANGELOG, OPERATIONS].flatMap(s => s.sections)
    expect(all.filter(s => s.subs).map(s => s.key)).toEqual([])
  })

  it('names a sub-item by key, falling back to the first', () => {
    const s = withSubs({ key: 'connections' }, [
      ['taq', 'pi-bolt'],
      ['links', 'pi-link'],
    ])
    expect(s.subs.map(x => [x.key, x.labelKey, x.icon])).toEqual([
      ['taq', 'project.console.subs.connections.taq', 'pi pi-bolt'],
      ['links', 'project.console.subs.connections.links', 'pi pi-link'],
    ])
    expect(subOf(s, 'links').key).toBe('links')
    expect(subOf(s, '').key).toBe('taq')
    expect(subOf(s, 'nope').key).toBe('taq')
    expect(subOf(stageByKey('build').sections[0], 'tree')).toBeNull()
  })
})

describe('landingSection', () => {
  it('sends a section that moved to its heir, anything else to the first', () => {
    const govern = stageByKey('govern')
    expect(landingSection(govern, 'dataGovernance')).toBe('knowledgeBases')
    expect(landingSection(govern, 'foundation')).toBe('sensitiveData')
    expect(landingSection(stageByKey('build'), 'dataGovernance')).toBe('dataLayer')
  })
})

// The sections a role reads, by their matrix area; Operations reads Manage's
// and Publish and the change log are not in the matrix.
describe('readableStage', () => {
  const govern = stageByKey('govern')

  it('keeps only the sections the predicate reads', () => {
    const seen = []
    const out = readableStage(govern, area => (seen.push(area), area === 'govern.dpia'))
    expect(out.sections.map(s => s.key)).toEqual(['dpia'])
    expect(seen).toContain('govern.aiSystems')
    expect(govern.sections.length).toBeGreaterThan(1)
  })

  it('reads Operations through Manage, and leaves Publish and the change log whole', () => {
    expect(sectionAreaOf(OPERATIONS, { key: 'tasks' })).toBe('manage.tasks')
    expect(readableStage(PUBLISH, () => false)).toBe(PUBLISH)
    expect(readableStage(CHANGELOG, () => false)).toBe(CHANGELOG)
    expect(readableStage(null, () => false)).toBe(null)
  })

  it('reads every section of Publish and the change log, whatever the matrix', () => {
    const none = () => false
    expect(readsSectionOf(PUBLISH, PUBLISH.sections[0], none)).toBe(true)
    expect(readsSectionOf(CHANGELOG, CHANGELOG.sections[0], none)).toBe(true)
    expect(readsSectionOf(govern, { key: 'dpia' }, none)).toBe(false)
  })
})
