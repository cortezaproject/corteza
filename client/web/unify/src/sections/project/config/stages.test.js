import { describe, expect, it } from 'vitest'
import { HUES } from '@planetcrust/human-vue'
import {
  CHANGELOG,
  OPERATIONS,
  PUBLISH,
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
        'chatbots',
        'pages',
        'roles',
        'permissions',
        'users',
        'customApp',
        'guide',
      ],
    ],
    [
      'govern',
      [
        'foundation',
        'dataGovernance',
        'dpia',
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
        'overview',
        'board',
        'activity',
        'incidents',
        'features',
        'privacy',
        'tasks',
        'reviews',
        'reports',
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
      undefined,
      'project.console.groups.categories',
      'project.console.groups.insights',
    ])
  })

  // Pages opens one page from its tree, not a sub-item. Automations lists
  // TAQ and workflow automations; script automations are not listed.
  it('gives sub-items to Build › Automations alone', () => {
    const all = [...STAGES, PUBLISH, CHANGELOG, OPERATIONS].flatMap(s => s.sections)
    expect(all.filter(s => s.subs).map(s => s.key)).toEqual(['automations'])
    const automations = stageByKey('build').sections.find(s => s.key === 'automations')
    expect(automations.subs.map(x => [x.key, x.labelKey, x.icon])).toEqual([
      ['taq', 'project.console.subs.automations.taq', 'pi pi-list-check'],
      ['workflow', 'project.console.subs.automations.workflow', 'pi pi-sitemap'],
    ])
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
