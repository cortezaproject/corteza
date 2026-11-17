import { describe, expect, it } from 'vitest'
import { CONCERN_HUES, HUES, resourceKind } from '@planetcrust/human-vue'
import {
  CHANGELOG,
  landingSection,
  movedSection,
  DESK,
  paneLook,
  QUEUES,
  queuesOf,
  PUBLISH,
  readableStage,
  readsSectionOf,
  sectionAreaOf,
  sectionOf,
  sectionParam,
  soloStage,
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
        'summary',
        'members',
        'gates',
        'auth',
        'encryption',
        'aiProviders',
        'infraProviders',
        'cdn',
        'connections',
        'labels',
        'history',
      ],
    ],
    ['context', ['policies', 'sensitiveData', 'privacyNotice', 'riskScenarios']],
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
        'userGroups',
        'clients',
        'pages',
        'customApp',
        'chatbots',
        'externalForms',
        'pwa',
        'guide',
      ],
    ],
    [
      'govern',
      [
        'sensitiveData',
        'dpia',
        'privacyNotice',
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
        'deskSettings',
        'eventLog',
      ],
    ],
    ['comply', ['euAiAct', 'iso42001', 'gdpr', 'nistAiRmf']],
  ])('%s lists its sections in order', (key, sections) => {
    expect(stageByKey(key).sections.map(s => s.key)).toEqual(sections)
  })

  it('names a palette hue on every stage and section', () => {
    for (const stage of [...STAGES, PUBLISH, CHANGELOG, DESK]) {
      expect(HUES, stage.key).toHaveProperty(stage.hue)
      for (const section of stage.sections) expect(HUES, section.key).toHaveProperty(section.hue)
    }
  })

  // Every stage but Manage lists its steps under headings, each heading's
  // steps together and in the colour key's hue for the heading's concern.
  it.each([
    ['setup', ['overview', 'access', 'ai', 'providers', 'housekeeping']],
    ['context', ['rules', 'privacy', 'risk']],
    ['build', ['data', 'automation', 'ai', 'access', 'interface', 'guides']],
    ['govern', ['privacy', 'ai', 'riskControls']],
    ['comply', ['frameworks']],
  ])("heads %s steps by concern, a kind's section in its kind's look", (key, headings) => {
    const stage = stageByKey(key)
    expect(stage.groups.map(g => g.key)).toEqual(headings)
    expect([...new Set(stage.sections.map(s => s.group))]).toEqual(headings)
    for (const g of stage.groups) {
      expect(g.labelKey).toBe(`project.console.groups.${g.key}`)
      expect(CONCERN_HUES, g.key).toHaveProperty(g.concern)
      for (const s of stage.sections.filter(s => s.group === g.key)) {
        const kind = s.kind && resourceKind(s.kind)
        expect(s.hue, `${key}.${s.key}`).toBe(kind ? kind.hue : CONCERN_HUES[g.concern])
        if (kind) expect(s.icon, `${key}.${s.key}`).toBe(kind.icon)
      }
    }
  })

  it("draws Manage's privacy category in the colour key's privacy hue", () => {
    expect(stageByKey('manage').sections.find(s => s.key === 'privacy').hue).toBe(
      CONCERN_HUES.privacy,
    )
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

  it('resolves publish and changelog outside the sequence', () => {
    expect(stageByKey('publish')).toBe(PUBLISH)
    expect(stageByKey('changelog')).toBe(CHANGELOG)
    expect(stageByKey('operations')).toBeNull()
    expect(stageIndex('publish')).toBe(-1)
    expect(stageByKey('nope')).toBeNull()
  })

  // The Service Desk shows Manage's sidebar: the work views, each category as
  // a heading over the design's queues, the desk's settings and the event
  // log, each under its own heading.
  it('gives the Service Desk the grouped Manage sections', () => {
    const manage = stageByKey('manage')
    expect(DESK.nav).toBe('groups')
    expect(DESK.sections).toBe(manage.sections)
    expect(DESK.groups).toEqual(manage.groups)
    expect(manage.groups.map(g => [g.key, g.labelKey || '', !!g.queues])).toEqual([
      ['work', 'project.console.groups.work', false],
      ['categories', '', true],
      ['settings', 'project.console.groups.settings', false],
      ['log', 'project.console.groups.log', false],
    ])
  })

  // The event log is the sidebar's last entry, an area of the role matrix
  // (not a work view), read in a project's Manage and in the desk alike.
  it('ends the Manage sidebar with the event log', () => {
    const manage = stageByKey('manage')
    const last = manage.sections[manage.sections.length - 1]
    expect(last).toMatchObject({
      key: 'eventLog',
      group: 'log',
      icon: resourceKind('console:action-log').icon,
    })
    expect(last.view).toBeUndefined()
    expect(last.deskOnly).toBeUndefined()
    const reads = area => area !== 'manage.eventLog'
    expect(readableStage(manage, reads).sections.map(s => s.key)).not.toContain('eventLog')
    expect(readableStage(manage, () => true).sections.at(-1).key).toBe('eventLog')
    expect(
      readableStage(DESK, () => true)
        .sections.slice(-2)
        .map(s => s.key),
    ).toEqual(['deskSettings', 'eventLog'])
  })

  it("lists the design's queues under each category", () => {
    const categories = stageByKey('manage').sections.filter(s => s.group === 'categories')
    expect(categories.map(c => [c.key, c.subs.map(q => q.key)])).toEqual(
      Object.entries(QUEUES).map(([k, qq]) => [k, qq.map(([q]) => q)]),
    )
    expect(QUEUES.incidents.map(([q]) => q)).toEqual(['firstLine', 'aiBehaviour', 'problems'])
    expect(categories.find(c => c.key === 'privacy').subs[1].labelKey).toBe(
      'project.console.subs.privacy.erasure',
    )
  })

  it('stores each queue as the server routes requests to it', () => {
    // server/system/types/project_request.go ProjectRequestQueues
    expect(Object.keys(QUEUES).map(s => [s, queuesOf(s).map(q => q.value)])).toEqual([
      ['approvals', ['gate_approvals']],
      ['incidents', ['first_line', 'ai_behaviour', 'problems']],
      ['features', ['feature_requests']],
      ['privacy', ['subject_access', 'erasure', 'breach', 'complaints']],
      ['tasks', ['operational_tasks']],
      ['reviews', ['oversight_reviews', 'post_incident_reviews']],
      ['backlog', ['corrective_actions', 'fixes', 'work_items']],
    ])
    expect(queuesOf('privacy')[1].labelKey).toBe('project.console.subs.privacy.erasure')
  })

  it('keeps the desk settings out of the role matrix', () => {
    const settings = stageByKey('manage').sections.find(s => s.key === 'deskSettings')
    expect(settings.group).toBe('settings')
    expect(settings.view).toBe(true)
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
  // workflows together, filtered by type: only Manage's categories have
  // sub-items, their queues.
  it("gives sub-items to Manage's categories only", () => {
    const all = [...STAGES, PUBLISH, CHANGELOG].flatMap(s => s.sections.map(x => [s.key, x]))
    expect(all.filter(([, s]) => s.subs).map(([stage, s]) => `${stage}.${s.key}`)).toEqual(
      Object.keys(QUEUES).map(k => `manage.${k}`),
    )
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

describe('movedSection', () => {
  it("sends Setup's Clients to Build's, where it is now, and nothing else anywhere", () => {
    expect(movedSection('setup', 'clients')).toEqual(['build', 'clients'])
    expect(stageByKey('build').sections.map(s => s.key)).toContain('clients')
    expect(movedSection('setup', 'members')).toBeNull()
    expect(movedSection('build', 'clients')).toBeNull()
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

  it('leaves Gate approvals and the desk settings to the Service Desk', () => {
    const manage = stageByKey('manage')
    expect(readableStage(manage, () => true).sections.map(s => s.key)).not.toContain('approvals')
    expect(readableStage(manage, () => true).sections.map(s => s.key)).not.toContain('deskSettings')
    expect(manage.sections.map(s => s.key)).toContain('approvals')
    expect(DESK.sections.map(s => s.key)).toContain('approvals')
  })

  it('reads the Service Desk through Manage, and leaves Publish and the change log whole', () => {
    expect(sectionAreaOf(DESK, { key: 'tasks' })).toBe('manage.tasks')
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

// A pane header names its section the way the menu row does.
describe('paneLook', () => {
  const sectionOf = (stage, key) => stageByKey(stage).sections.find(s => s.key === key)

  it('shows a section by its menu icon and label', () => {
    expect(paneLook(sectionOf('build', 'pages'))).toEqual({
      icon: 'pi pi-box',
      labelKey: 'project.console.navLabels.pages',
      leadKey: 'project.console.leads.pages',
    })
    expect(paneLook(sectionOf('build', 'dataLayer'))).toMatchObject({
      icon: 'pi pi-database',
      labelKey: 'project.console.sections.dataLayer',
    })
  })

  it('shows a category of queues as the queue open, its first when none is', () => {
    const incidents = sectionOf('manage', 'incidents')
    expect(paneLook(incidents, 'aiBehaviour')).toEqual({
      icon: 'pi pi-sparkles',
      labelKey: 'project.console.subs.incidents.aiBehaviour',
      leadKey: 'project.console.subLeads.incidents.aiBehaviour',
    })
    expect(paneLook(incidents).labelKey).toBe('project.console.subs.incidents.firstLine')
    expect(
      paneLook(
        DESK.sections.find(s => s.key === 'privacy'),
        'erasure',
      ).icon,
    ).toBe('pi pi-eraser')
  })

  it('keeps a work view as itself', () => {
    expect(paneLook(sectionOf('manage', 'my')).labelKey).toBe('project.console.sections.my')
  })
})

// A page of one section goes without a section menu; every stage with a
// sequence of sections keeps it.
describe('soloStage', () => {
  it('is Publish and the change log, and no stage of the sequence or the desk', () => {
    expect(soloStage(PUBLISH)).toBe(true)
    expect(soloStage(CHANGELOG)).toBe(true)
    expect(STAGES.filter(soloStage)).toEqual([])
    expect(soloStage(DESK)).toBe(false)
    expect(soloStage(null)).toBe(false)
  })
})

describe('sectionOf', () => {
  it('names a page of one section by no key, and treats any key as unknown', () => {
    expect(sectionOf(PUBLISH, '')?.key).toBe('publish')
    expect(sectionOf(CHANGELOG, '')?.key).toBe('changelog')
    expect(sectionOf(PUBLISH, 'publish')).toBeNull()
  })

  it('names a section of any other stage by its key', () => {
    const setup = stageByKey('setup')
    expect(sectionOf(setup, setup.sections[1].key)).toBe(setup.sections[1])
    expect(sectionOf(setup, '')).toBeNull()
    expect(sectionOf(setup, 'nope')).toBeNull()
    expect(sectionOf(null, 'members')).toBeNull()
  })
})

describe('sectionParam', () => {
  it('gives a page of one section no param, and any other stage its key', () => {
    expect(sectionParam('publish', 'publish')).toBeUndefined()
    expect(sectionParam('changelog', 'changelog')).toBeUndefined()
    expect(sectionParam('setup', 'members')).toBe('members')
    expect(sectionParam('setup', '')).toBeUndefined()
    expect(sectionParam('operations', 'approvals')).toBe('approvals')
  })
})
