import { describe, expect, it } from 'vitest'
import {
  RECENT_MAX,
  atLimit,
  countLabel,
  groupResults,
  isSpotlightShortcut,
  pageStep,
  highlightParts,
  loadRecent,
  matchPlaces,
  matchScore,
  recentKey,
  saveRecent,
  withRecent,
} from './spotlight'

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

  const security = {
    kind: 'place',
    name: 'Admin › Security',
    keywords: ['sso'],
    about: 'Sign-in methods, password rules, two-factor',
  }

  it('finds a place by what it is for, and shows that as its second line', () => {
    expect(matchPlaces([security], 'password')).toEqual([
      { ...security, sub: 'Sign-in methods, password rules, two-factor' },
    ])
    expect(matchPlaces([security], 'sso')[0].sub).toBe(security.about)
  })

  it('shows no second line when the name answers', () => {
    expect(matchPlaces([security], 'secu')[0].sub).toBeUndefined()
  })

  it('takes only the start of a word from search words and what a place is for', () => {
    expect(matchPlaces([security], 'word')).toEqual([])
    expect(matchPlaces([security], 'so')).toEqual([])
  })

  it('puts places found by name before places found by a word', () => {
    const passwords = { kind: 'place', name: 'Passwords' }
    expect(matchPlaces([security, passwords], 'password').map(p => p.name)).toEqual([
      'Passwords',
      'Admin › Security',
    ])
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
      more: {
        all: false,
        places: false,
        projects: false,
        apps: false,
        modules: false,
        charts: false,
        automation: false,
        people: false,
        desk: false,
      },
    })
  })
})

describe('counts at the limit', () => {
  const policies = (n: number) =>
    Array.from({ length: n }, (_, at) => ({
      kind: 'policy',
      name: `Sidechan ${at}`,
      link: `/p/${at}`,
    }))

  it('says more may match once a kind came back full', () => {
    const r = groupResults(
      [...policies(5), { kind: 'workflow', name: 'Sidechan', link: '/w' }],
      'sidechan',
      5,
    )
    expect(r.more.projects).toBe(true)
    expect(r.more.automation).toBe(false)
    expect(r.more.all).toBe(true)
    expect(countLabel(r.counts.projects, r.more.projects)).toBe('5+')
    expect(countLabel(r.counts.automation, r.more.automation)).toBe('1')
  })

  it('counts exactly when every kind fits', () => {
    const r = groupResults(policies(4), 'sidechan', 5)
    expect(r.more.projects).toBe(false)
    expect(r.more.all).toBe(false)
    expect(countLabel(r.counts.all, r.more.all)).toBe('4')
  })

  it('looks at each kind on its own, not at the filter as a whole', () => {
    const mixed = [
      ...policies(3),
      { kind: 'project', name: 'Sidechan a', link: '/a' },
      { kind: 'project', name: 'Sidechan b', link: '/b' },
    ]
    expect(atLimit(mixed, ['policy', 'project'], 5)).toBe(false)
    expect(atLimit(mixed, ['policy', 'project'], 3)).toBe(true)
  })

  it('never marks the places, which are all held', () => {
    const places = Array.from({ length: 6 }, (_, at) => ({
      kind: 'place',
      name: `Sidechan ${at}`,
      link: `/x/${at}`,
    }))
    expect(groupResults(places, 'sidechan', 5).more.places).toBe(false)
  })

  it('asks for no mark without a limit', () => {
    expect(atLimit(policies(9), ['policy'], 0)).toBe(false)
  })
})

describe('recently opened', () => {
  const memory = (seed: Record<string, string> = {}) => {
    const data = new Map(Object.entries(seed))
    return {
      data,
      getItem: (k: string) => data.get(k) ?? null,
      setItem: (k: string, v: string) => void data.set(k, v),
      removeItem: (k: string) => void data.delete(k),
    }
  }
  const role = { kind: 'role', name: 'Auditors', link: '/admin/system/roles/1' }

  it("gives a user their own list and never another user's", () => {
    const store = memory()
    saveRecent(store, '11', [role])
    expect(loadRecent(store, '11')).toEqual([role])
    expect(loadRecent(store, '22')).toEqual([])
    expect(loadRecent(store, '')).toEqual([])
  })

  it('removes the key every user once shared, unread', () => {
    const store = memory({ 'spotlight-recent': JSON.stringify([role]) })
    expect(loadRecent(store, '11')).toEqual([])
    expect(store.data.has('spotlight-recent')).toBe(false)
  })

  it('leaves nothing behind when the list is emptied', () => {
    const store = memory()
    saveRecent(store, '11', [role])
    saveRecent(store, '11', [])
    expect(store.data.has(recentKey('11'))).toBe(false)
  })

  it('stores nothing without a store or a user', () => {
    const store = memory()
    saveRecent(store, '', [role])
    saveRecent(null, '11', [role])
    expect(store.data.size).toBe(0)
    expect(loadRecent(null, '11')).toEqual([])
  })

  it('survives a list that is not one', () => {
    expect(loadRecent(memory({ [recentKey('11')]: '{broken' }), '11')).toEqual([])
    expect(loadRecent(memory({ [recentKey('11')]: '{"a":1}' }), '11')).toEqual([])
  })

  it('puts what was opened first, once, and keeps the list short', () => {
    const many = Array.from({ length: 8 }, (_, n) => ({
      kind: 'role',
      name: `R${n}`,
      link: `/r/${n}`,
    }))
    const list = withRecent(many, { kind: 'role', name: 'R3', color: 'teal' }, '/r/3')
    expect(list).toHaveLength(RECENT_MAX)
    expect(list[0]).toMatchObject({ name: 'R3', link: '/r/3', hue: 'teal' })
    expect(list.filter(i => i.link === '/r/3')).toHaveLength(1)
  })

  it('keeps the project a hit belongs to', () => {
    const agent = { kind: 'agent', name: 'Intake triage', project: 'Clinic Intake Desk' }
    expect(withRecent([], agent, '/agentic/1/edit')[0].project).toBe('Clinic Intake Desk')
  })

  it('keeps an outside address, so a recent row still opens it in a new tab', () => {
    const outside = { kind: 'place', name: 'Profile', href: 'https://auth.example/' }
    expect(withRecent([], outside, outside.href)[0]).toMatchObject({
      link: 'https://auth.example/',
      href: 'https://auth.example/',
    })
  })
})

describe('the keyboard', () => {
  it('opens on Ctrl+K and ⌘K whatever case the letter arrives in', () => {
    expect(isSpotlightShortcut({ key: 'k', ctrlKey: true })).toBe(true)
    expect(isSpotlightShortcut({ key: 'K', ctrlKey: true })).toBe(true)
    expect(isSpotlightShortcut({ key: 'K', metaKey: true })).toBe(true)
    expect(isSpotlightShortcut({ key: 'k' })).toBe(false)
    expect(isSpotlightShortcut({ key: 'j', ctrlKey: true })).toBe(false)
    expect(isSpotlightShortcut({ key: 'k', ctrlKey: true, altKey: true })).toBe(false)
    expect(isSpotlightShortcut({ ctrlKey: true })).toBe(false)
  })

  it('moves a page of rows and stops at either end', () => {
    expect(pageStep(0, 12, true)).toBe(5)
    expect(pageStep(9, 12, true)).toBe(11)
    expect(pageStep(7, 12, false)).toBe(2)
    expect(pageStep(3, 12, false)).toBe(0)
    expect(pageStep(0, 0, true)).toBe(0)
  })
})
