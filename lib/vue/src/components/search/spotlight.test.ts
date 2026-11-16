import { describe, expect, it } from 'vitest'
import { groupResults, highlightParts, matchPlaces, matchScore, sectionKind } from './spotlight'

describe('matchScore', () => {
  it('ranks the same name over a prefix, a word start and a mention', () => {
    expect(matchScore('Candidates', 'candidates')).toBe(4)
    expect(matchScore('Candidates', 'can')).toBe(3)
    expect(matchScore('Admin › Candidates', 'can')).toBe(2)
    expect(matchScore('Scan uploads', 'can')).toBe(1)
    expect(matchScore('Projects', 'can')).toBe(0)
    expect(matchScore('Projects', '')).toBe(0)
  })
})

describe('matchPlaces', () => {
  const places = [
    { kind: 'place', name: 'Scanner' },
    { kind: 'place', name: 'Candidates' },
    { kind: 'place', name: 'Users', keywords: ['can sign in'] },
    { kind: 'place', name: 'Home' },
  ]

  it('keeps what the query names, best first, keywords last', () => {
    expect(matchPlaces(places, 'can').map(p => p.name)).toEqual(['Candidates', 'Scanner', 'Users'])
  })
})

describe('highlightParts', () => {
  it('cuts the name at every match, case kept', () => {
    expect(highlightParts('Candidate scan', 'CAN')).toEqual([
      { text: 'Can', match: true },
      { text: 'didate s', match: false },
      { text: 'can', match: true },
    ])
  })

  it('leaves a name without the query whole', () => {
    expect(highlightParts('Home', 'can')).toEqual([{ text: 'Home', match: false }])
  })
})

describe('groupResults', () => {
  const items = [
    { kind: 'place', name: 'Compose', link: '/compose' },
    { kind: 'workflow', name: 'Scan uploads', link: '/workflow/1/edit' },
    { kind: 'project', name: 'Candidate portal', link: '/projects/2' },
    { kind: 'module', name: 'Candidates', link: '/compose/namespace/crm/admin/modules/3/edit' },
    { kind: 'application', name: 'Compose', link: '/compose' },
  ]

  it('groups the items in filter order, the best match of each group first', () => {
    const r = groupResults(
      [
        ...items,
        { kind: 'page', name: 'All candidates', link: '/p/4' },
        { kind: 'application', name: 'Candidates', link: '/a/5' },
      ],
      'candidates',
    )
    expect(r.sections.map(s => s.id)).toEqual([
      'places',
      'projects',
      'apps',
      'modules',
      'automation',
    ])
    expect(r.sections[2].items.map(i => i.kind)).toEqual(['application', 'page'])
  })

  it('keeps one item per link and counts each group', () => {
    const r = groupResults(items, 'candidates')
    expect(r.counts).toMatchObject({
      all: 4,
      places: 1,
      projects: 1,
      apps: 0,
      modules: 1,
      automation: 1,
      people: 0,
    })
  })

  it('has no sections without items', () => {
    expect(groupResults([], 'x')).toEqual({
      sections: [],
      counts: {
        all: 0,
        places: 0,
        projects: 0,
        apps: 0,
        modules: 0,
        charts: 0,
        automation: 0,
        people: 0,
        desk: 0,
      },
    })
  })
})

describe('sectionKind', () => {
  it('names the kind of a one-kind section and nothing for a mixed one', () => {
    expect(sectionKind('modules')).toBe('module')
    expect(sectionKind('charts')).toBe('chart')
    expect(sectionKind('desk')).toBe('request')
    expect(sectionKind('records')).toBe('record')
    expect(sectionKind('places')).toBe('')
    expect(sectionKind('apps')).toBe('')
    expect(sectionKind('automation')).toBe('')
    expect(sectionKind('recent')).toBe('')
  })
})
