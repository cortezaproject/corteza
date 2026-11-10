import yaml from 'js-yaml'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { sectionOf, stageByKey } from './stages'
import {
  advanceNote,
  areaRoute,
  coverageOf,
  latestOf,
  OBLIGATION_HUES,
  OBLIGATION_ICONS,
  obligationIcon,
  REGIMES,
  regimeOf,
  regulatorCounts,
  regulatorMatches,
  roleMatches,
  rowFilled,
  rowState,
  sectionGaps,
  STATUS_FILTERS,
  STATUS_TONE,
  statusMatches,
  STATUSES,
  submissionFromApi,
  trailOf,
} from './comply'

const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const L = locale.console.comply

// Each regime's catalogue, by the key it is stored under.
const catalogueDir = join(repo, 'server/system/comply/catalogue')
const catalogues = Object.fromEntries(
  readdirSync(catalogueDir).map(f => [
    f.replace('.json', ''),
    JSON.parse(readFileSync(join(catalogueDir, f), 'utf8')),
  ]),
)
const obligations = Object.values(catalogues).flat()

// Every leaf path of a locale object, as "a.b.c".
const paths = (o, at = '') =>
  Object.entries(o).flatMap(([k, v]) =>
    v && typeof v === 'object' ? paths(v, `${at}${k}.`) : [`${at}${k}`],
  )
const get = (o, path) => path.split('.').reduce((x, k) => x?.[k], o)

const sourced = { requirement: 'Intended purpose', area: 'govern.aiSystems', sourced: 'Ranks CVs' }
const empty = { requirement: 'Interaction with hardware', area: 'build.connections' }
const written = { requirement: 'Forms placed on the market', written: 'Self-hosted' }
const accepted = { ...written, acceptedBy: '9', acceptedAt: '2026-11-05T13:00:00Z' }

describe('comply rows', () => {
  it('counts a row filled by its source or by an accepted answer', () => {
    expect([sourced, empty, written, accepted].map(rowFilled)).toEqual([true, false, false, true])
    expect([sourced, empty, written, accepted].map(rowState)).toEqual([
      'sourced',
      'gap',
      'gap',
      'accepted',
    ])
  })

  it('counts coverage across sections', () => {
    const sections = [
      { title: 'A', rows: [sourced, empty] },
      { title: 'B', rows: [written, accepted] },
    ]
    expect(coverageOf(sections)).toEqual({ total: 4, filled: 2, gaps: 2, pct: 50 })
    expect(sections.map(sectionGaps)).toEqual([1, 1])
    expect(coverageOf([])).toEqual({ total: 0, filled: 0, gaps: 0, pct: 0 })
  })
})

describe('comply statuses', () => {
  it('gives every status a tone, a label and a next step', () => {
    for (const s of STATUSES) {
      expect(STATUS_TONE[s], s).toBeTruthy()
      expect(L.status[s], s).toBeTruthy()
      expect(L.details.next[s], s).toBeTruthy()
      expect(L.details.notes[advanceNote(s)], s).toBeTruthy()
    }
    for (const f of STATUS_FILTERS) expect(L.list.filters.statuses[f], f).toBeTruthy()
  })

  it('holds the drafts and the overdue ones under Needs attention', () => {
    expect(STATUSES.filter(s => statusMatches(s, 'attention'))).toEqual([
      'auto',
      'draft',
      'overdue',
    ])
    expect(STATUSES.filter(s => statusMatches(s, 'review'))).toEqual(['review'])
    expect(STATUSES.every(s => statusMatches(s, ''))).toBe(true)
  })

  it('reads the trail from the record, oldest first', () => {
    const sub = {
      status: 'overdue',
      createdAt: '2026-11-01T10:00:00Z',
      createdBy: '9',
      generatedAt: '2026-11-03T10:00:00Z',
      dueAt: '2026-11-04T10:00:00Z',
    }
    expect(trailOf(sub, new Date('2026-11-05T10:00:00Z')).map(e => e.key)).toEqual([
      'generated',
      'regenerated',
      'overdue',
    ])
    const sent = {
      status: 'ack',
      createdAt: '2026-11-01T10:00:00Z',
      generatedAt: '2026-11-01T10:00:00Z',
      submittedAt: '2026-11-02T10:00:00Z',
      acknowledgedAt: '2026-11-03T10:00:00Z',
    }
    expect(trailOf(sent).map(e => e.key)).toEqual(['generated', 'submitted', 'ack'])
    for (const e of [...trailOf(sub, new Date('2026-11-05')), ...trailOf(sent)])
      expect(L.details.events[e.key], e.key).toBeTruthy()
  })
})

describe('comply catalogue', () => {
  it('draws every obligation in a console icon and hue', () => {
    expect(obligations.length).toBeGreaterThan(0)
    for (const o of obligations) {
      expect(OBLIGATION_ICONS, `${o.key} icon`).toHaveProperty([o.icon])
      expect(OBLIGATION_HUES, `${o.key} colour`).toHaveProperty([o.color.toLowerCase()])
      expect(obligationIcon(o)).toBe(OBLIGATION_ICONS[o.icon])
    }
  })

  it('has a regime for every catalogue the server holds', () => {
    expect(
      Object.values(REGIMES)
        .map(r => r.regime)
        .sort(),
    ).toEqual(Object.keys(catalogues).sort())
    expect(regimeOf('iso42001').regime).toBe('iso_42001')
    expect(regimeOf('nope')).toBe(REGIMES.euAiAct)
  })

  it("files every obligation under one of its regime's filters, each labelled", () => {
    for (const r of Object.values(REGIMES)) {
      for (const o of catalogues[r.regime])
        expect(
          r.roles.filter(k => k !== 'all').some(k => roleMatches(o, k)),
          `${r.key}: ${o.key}`,
        ).toBe(true)
      for (const k of r.roles)
        expect(
          L.regimes?.[r.key]?.catalogue?.filters?.roles?.[k] || L.catalogue.filters.roles[k],
          `${r.key}: ${k}`,
        ).toBeTruthy()
    }
  })

  it('opens every row source in a console section', () => {
    const areas = new Set(
      obligations.flatMap(o => o.sections.flatMap(s => s.rows.map(r => r.area).filter(Boolean))),
    )
    for (const a of areas) {
      const { stage, section } = areaRoute(a)
      expect(sectionOf(stageByKey(stage), section)?.key, a).toBe(a.split('.')[1])
    }
    expect(areaRoute('publish.changelog')).toEqual({ stage: 'changelog' })
    expect(areaRoute('')).toBeNull()
  })
})

describe('comply submissions', () => {
  const raw = {
    submissionID: '11',
    projectID: '1',
    revisionID: '2',
    aiSystemID: '0',
    requestID: '5',
    regime: 'eu_ai_act',
    obligation: 'art73',
    status: 'draft',
    ref: 'DRAFT-0002',
    meta: { scope: 'INC-0006', sections: [{ title: 'A', rows: [sourced, empty] }] },
    createdAt: '2026-11-05T10:00:00Z',
    canUpdate: true,
  }

  it('reads one from the API, a zero ID as none', () => {
    const s = submissionFromApi(raw)
    expect(s).toMatchObject({ id: '11', aiSystemID: '', requestID: '5', scope: 'INC-0006' })
    expect(s.coverage).toMatchObject({ total: 2, filled: 1 })
    expect(s.generatedAt).toBe(raw.createdAt)
    expect([s.canUpdate, s.canAdvance, s.canDelete]).toEqual([true, false, false])
  })

  it('takes the newest of an obligation as its latest', () => {
    const subs = [
      { id: '1', obligation: 'annex4', createdAt: '2026-11-01T10:00:00Z' },
      { id: '2', obligation: 'annex4', createdAt: '2026-11-03T10:00:00Z' },
      { id: '3', obligation: 'art4', createdAt: '2026-11-04T10:00:00Z' },
    ]
    expect(latestOf(subs, 'annex4').id).toBe('2')
    expect(latestOf(subs, 'art5')).toBeNull()
  })
})

describe('comply wording', () => {
  it('words a regime only where the shared message exists, or as its own filter', () => {
    for (const [key, words] of Object.entries(L.regimes)) {
      expect(REGIMES[key], key).toBeTruthy()
      for (const path of paths(words)) {
        const filter = path.startsWith('catalogue.filters.roles.')
        expect(filter || get(L, path) !== undefined, `${key}: ${path}`).toBe(true)
        if (filter) expect(REGIMES[key].roles, `${key}: ${path}`).toContain(path.split('.').pop())
      }
    }
  })

  it('calls ISO/IEC 42001 records approved and audited', () => {
    const iso = L.regimes.iso42001
    expect([iso.status.submitted, iso.status.ack]).toEqual(['Approved', 'Audited'])
    expect(iso.views).toEqual({ submissions: 'Records', obligations: 'Requirements' })
  })

  it('calls GDPR records filed and closed', () => {
    const gdpr = L.regimes.gdpr
    expect([gdpr.status.submitted, gdpr.status.ack]).toEqual(['Filed', 'Closed'])
    expect(gdpr.record.tabs).toEqual({ report: 'Record', submission: 'Filing' })
  })

  it('calls UK records evidenced and assured', () => {
    const uk = L.regimes.uk
    expect([uk.status.submitted, uk.status.ack]).toEqual(['Evidenced', 'Assured'])
    expect(uk.views).toEqual({ submissions: 'Records', obligations: 'Evidence areas' })
  })

  it('labels every report a Manage request opens, by an obligation its regime holds', () => {
    const labels = locale.console.requests.reports
    expect(Object.keys(labels).sort()).toEqual(['art73', 'gdpr_breach'])
    expect(catalogues.eu_ai_act.map(o => o.key)).toContain('art73')
    expect(catalogues.gdpr.map(o => o.key)).toContain('gdpr_breach')
  })
})

describe('comply regulators', () => {
  const regulators = [{ key: 'ICO' }, { key: 'EHRC' }, { key: 'Ofcom' }]

  it('narrows to what answers to the regulator picked, and keeps everything with none', () => {
    const ico = catalogues.uk.filter(o => regulatorMatches(o, 'ICO')).map(o => o.key)
    expect(ico.sort()).toEqual(['uk_audit', 'uk_explain', 'uk_notice', 'uk_redress'])
    expect(catalogues.uk.filter(o => regulatorMatches(o, ''))).toHaveLength(15)
  })

  it('counts the areas each regulator owns and the records there that need a person', () => {
    const subs = [
      { obligation: 'uk_notice', status: 'draft' },
      { obligation: 'uk_audit', status: 'ack' },
      { obligation: 'uk_eqia', status: 'review' },
    ]
    expect(
      regulatorCounts(regulators, catalogues.uk, subs).map(r => [r.key, r.areas, r.attention]),
    ).toEqual([
      ['ICO', 4, 1],
      ['EHRC', 2, 0],
      ['Ofcom', 1, 0],
    ])
  })

  it('files every UK area under its principle', () => {
    for (const o of catalogues.uk)
      expect(
        REGIMES.uk.roles.filter(k => roleMatches(o, k) && k !== 'all'),
        o.key,
      ).toEqual([o.principle])
  })
})
