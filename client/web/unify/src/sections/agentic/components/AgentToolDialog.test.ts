import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { nextTick } from 'vue'
import AgentToolDialog from './AgentToolDialog.vue'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'
import CCheckbox from '@planetcrust/human-vue/src/components/input/CCheckbox.vue'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, fallback?: unknown) => (typeof fallback === 'string' ? fallback : k),
  }),
}))

beforeAll(() => {
  // PrimeVue overlays bind a matchMedia listener on mount; jsdom has none.
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

const tools = [
  { name: 'compose_record_lookup', title: 'Lookup record', groups: ['usage'], risk: 'read' },
  {
    name: 'compose_record_delete',
    title: 'Delete record',
    description: 'Removes a row. The delete is soft.',
    groups: ['usage'],
    risk: 'destructive',
  },
  { name: 'system_user_create', title: 'Create user', groups: ['configuring'], risk: 'write' },
]

function toolNames(vm: any): string[] {
  return vm.domains.flatMap((d: any) =>
    d.areas.flatMap((a: any) => a.tools.map((t: any) => t.name)),
  )
}

function domain(vm: any, key: string) {
  return vm.domains.find((d: any) => d.key === key)
}

function mountDialog(grants: any[] = [], list = tools) {
  return mount(AgentToolDialog, {
    props: { visible: true, tools: list, grants, disabled: false },
    global: {
      components: { CDialog, CCheckbox, CInputChoices },
      mocks: { $t: (k: string, p?: any) => (p ? `${k}:${JSON.stringify(p)}` : k) },
    },
  })
}

describe('AgentToolDialog grouping', () => {
  // Grouping by `usage` and `configuring` split five subjects across both
  // sections — every TAQ tool but `exec` in one, `exec` in the other. Asking
  // "what can this agent do to TAQs?" then meant looking in two places.
  it('keeps a subject whole, whichever group each tool belongs to', () => {
    const split = [
      { name: 'automation_taq_exec', title: 'Execute TAQ', groups: ['usage'], risk: 'write' },
      {
        name: 'automation_taq_create',
        title: 'Create TAQ',
        groups: ['configuring'],
        risk: 'write',
      },
    ]
    const vm = mountDialog([], split).vm as any

    expect(vm.domains.map((d: any) => d.key)).toEqual(['automation'])
    expect(toolNames(vm)).toEqual(['automation_taq_create', 'automation_taq_exec'])
  })

  // A tool family nobody has placed yet gets a section of its own rather than
  // disappearing from a dialog that claims to list everything.
  it('gives an unplaced family a section rather than dropping it', () => {
    const vm = mountDialog(
      [],
      [...tools, { name: 'discovery_search', title: 'Search', groups: ['usage'], risk: 'read' }],
    ).vm as any

    expect(domain(vm, 'other').areas.map((a: any) => a.key)).toEqual(['discovery'])
    expect(vm.domains.at(-1).key).toBe('other')
  })

  // Reminders are a personal surface — create, snooze, dismiss — and share
  // nothing with records but the group they are registered in.
  it('keeps a subject out of a section it only shares a group with', () => {
    const vm = mountDialog(
      [],
      [
        { name: 'compose_record_lookup', title: 'Lookup record', groups: ['usage'], risk: 'read' },
        {
          name: 'system_reminder_snooze',
          title: 'Snooze reminder',
          groups: ['usage'],
          risk: 'write',
        },
      ],
    ).vm as any

    expect(domain(vm, 'records').areas.map((a: any) => a.key)).toEqual(['compose_record'])
    expect(domain(vm, 'reminders').areas.map((a: any) => a.key)).toEqual(['system_reminder'])
  })

  // The schema a namespace defines is a different job from the pages that
  // display it, and one 26-tool section buried the twelve page tools.
  it('separates what defines the data from what displays it', () => {
    const vm = mountDialog(
      [],
      [
        {
          name: 'compose_module_create',
          title: 'Create module',
          groups: ['configuring'],
          risk: 'write',
        },
        {
          name: 'compose_page_create',
          title: 'Create page',
          groups: ['configuring'],
          risk: 'write',
        },
      ],
    ).vm as any

    expect(domain(vm, 'datamodel').areas.map((a: any) => a.key)).toEqual(['compose_module'])
    expect(domain(vm, 'interface').areas.map((a: any) => a.key)).toEqual(['compose_page'])
  })

  // A subject listed under two sections renders its tools twice, and a mode set
  // on one copy reads as unset on the other.
  it('places every subject in exactly one section', () => {
    const areas = [
      'compose_record',
      'compose_namespace',
      'compose_module',
      'compose_page',
      'compose_chart',
      'automation_taq',
      'automation_workflow',
      'automation_trigger',
      'automation_event',
      'system_user',
      'system_role',
      'system_auth',
      'system_agent',
      'system_chatbot',
      'system_reminder',
      'system_application',
      'system_theme',
    ]
    const vm = mountDialog(
      [],
      areas.map(a => ({ name: `${a}_lookup`, title: a, groups: ['usage'], risk: 'read' })),
    ).vm as any

    const names = toolNames(vm)
    expect(names).toHaveLength(areas.length)
    expect(new Set(names).size).toBe(areas.length)
  })

  // Alphabetical put Charts first, which is nobody's starting point.
  it('leads with what an agent works with, not with C', () => {
    const many = [
      { name: 'compose_chart_lookup', title: 'Lookup chart', groups: ['usage'], risk: 'read' },
      { name: 'compose_record_lookup', title: 'Lookup record', groups: ['usage'], risk: 'read' },
      { name: 'system_user_create', title: 'Create user', groups: ['configuring'], risk: 'write' },
    ]
    const vm = mountDialog([], many).vm as any
    expect(vm.domains.map((d: any) => d.key)).toEqual(['records', 'interface', 'people'])
  })

  // Reads first, then writes, then the one that cannot be taken back.
  it('orders an area by risk, then by name', () => {
    const records = [
      {
        name: 'compose_record_delete',
        title: 'Delete record',
        groups: ['usage'],
        risk: 'destructive',
      },
      { name: 'compose_record_create', title: 'Create record', groups: ['usage'], risk: 'write' },
      { name: 'compose_record_lookup', title: 'Lookup record', groups: ['usage'], risk: 'read' },
    ]
    const vm = mountDialog([], records).vm as any
    expect(toolNames(vm)).toEqual([
      'compose_record_lookup',
      'compose_record_create',
      'compose_record_delete',
    ])
  })

  // A skill is injected when the tool that triggers it is used; offering it
  // here invites a choice that changes nothing.
  it('does not offer skills', () => {
    const vm = mountDialog(
      [],
      [
        ...tools,
        {
          name: 'system_skill_lookup',
          title: 'Lookup skill',
          groups: ['configuring'],
          risk: 'read',
        },
      ],
    ).vm as any
    expect(toolNames(vm)).not.toContain('system_skill_lookup')
  })
})

describe('AgentToolDialog sections', () => {
  // Six shut sections give a fresh agent nothing to act on; six open ones are
  // a list of ninety.
  it('opens the first section when the agent has no named tool', () => {
    const vm = mountDialog().vm as any
    expect(vm.isOpen('records')).toBe(true)
    expect(vm.isOpen('people')).toBe(false)
  })

  it('opens on the sections holding what the agent already has', () => {
    const vm = mountDialog([{ name: 'system_user_create' }]).vm as any
    expect(vm.isOpen('people')).toBe(true)
    expect(vm.isOpen('records')).toBe(false)
  })

  it('folds a section shut and back open', () => {
    const vm = mountDialog().vm as any
    expect(vm.isOpen('records')).toBe(true)
    vm.toggleCollapsed('records')
    expect(vm.isOpen('records')).toBe(false)
    vm.toggleCollapsed('records')
    expect(vm.isOpen('records')).toBe(true)
  })

  // A search that only looked inside open sections would report nothing while
  // showing a shut section holding the match.
  it('shows a match inside a section that is shut', async () => {
    const w = mountDialog()
    const vm = w.vm as any

    expect(vm.isOpen('people')).toBe(false)
    vm.search = 'Create user'
    await w.vm.$nextTick()

    expect(toolNames(vm)).toEqual(['system_user_create'])
    expect(vm.isOpen('people')).toBe(true)
  })

  it('narrows by search, over descriptions too', async () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.search = 'delete'
    await w.vm.$nextTick()
    expect(toolNames(vm)).toEqual(['compose_record_delete'])

    vm.search = 'removes a row'
    await w.vm.$nextTick()
    expect(toolNames(vm)).toEqual(['compose_record_delete'])
  })
})

describe('AgentToolDialog family grants', () => {
  // The dialog chooses tools; a grant naming a whole family is set elsewhere in
  // the editor. It still has to know what a family already covers, and hand
  // every family back exactly as it found it.
  it('shows a covered tool as one the agent has', () => {
    const vm = mountDialog([{ group: 'usage', maxRisk: 'write', allow: [] }]).vm as any
    const lookup = { name: 'compose_record_lookup', groups: ['usage'], risk: 'read' }

    expect(vm.draft.has(lookup.name)).toBe(false)
    expect(vm.toolOn(lookup)).toBe(true)
  })

  it('leaves family grants untouched', () => {
    const group = { group: 'usage', maxRisk: 'read', allow: [] }
    const w = mountDialog([group, { name: 'compose_record_lookup' }])
    const vm = w.vm as any

    vm.setMode({ name: 'compose_record_lookup' }, 'deny')
    vm.apply()

    const [applied] = w.emitted('apply') as any[]
    expect(applied[0]).toEqual([group])
  })
})

describe('AgentToolDialog section control', () => {
  function recordsSection(vm: any) {
    return domain(vm, 'records')
  }

  // A subject is the unit an agent is actually given: every record tool, or
  // none of them. Ticking six boxes to say that is six chances to miss one.
  it('turns a whole section on at one mode', () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.setSectionMode(recordsSection(vm), 'always')
    expect(vm.sectionMode(recordsSection(vm))).toBe('always')
    expect([...vm.draft.keys()].sort()).toEqual(['compose_record_delete', 'compose_record_lookup'])
  })

  it('turns a whole section off', () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.setSectionMode(recordsSection(vm), 'ask')
    expect(vm.sectionMode(recordsSection(vm))).toBe('ask')

    vm.setSectionMode(recordsSection(vm), 'deny')
    expect(vm.sectionMode(recordsSection(vm))).toBe('deny')
    expect([...vm.draft.keys()]).toEqual([])
  })

  // Custom is what the control reads as once the tools disagree — the state it
  // shows back, never a state it is asked to produce. Offering it as a fourth
  // entry made it pickable, and picking it did nothing.
  it('reads as custom once the tools disagree, and never offers it as a choice', () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.setSectionMode(recordsSection(vm), 'always')
    vm.setMode({ name: 'compose_record_delete', risk: 'destructive' }, 'ask')
    expect(vm.sectionMode(recordsSection(vm))).toBe('custom')

    expect(vm.modeOptions.map((o: any) => o.value)).toEqual(['always', 'ask', 'deny'])
  })

  // A total says how big the section is; the split says what it lets the agent
  // do, which is the question the header is there to answer.
  // Blocked is not a third thing a section holds: a tool the agent may not use
  // and one it was never given come to the same thing, so the counts say what
  // the section lets the agent do and nothing else.
  it('shows a section as a split by mode, leaving out what it blocks', () => {
    const w = mountDialog([{ name: 'compose_record_lookup' }])
    const vm = w.vm as any

    expect(vm.sectionCounts(domain(vm, 'records'))).toEqual([{ mode: 'always', n: 1 }])
  })

  it('shows nothing at all for a section the agent has none of', () => {
    const vm = mountDialog().vm as any
    expect(vm.sectionCounts(domain(vm, 'records'))).toEqual([])
  })

  it('reads a section nothing has been chosen in as blocked', () => {
    const vm = mountDialog().vm as any
    expect(vm.sectionMode(domain(vm, 'people'))).toBe('deny')
  })
})

describe('AgentToolDialog modes', () => {
  // The description says what a tool does; the handle says nothing a person
  // needs. Only the first sentence — the rest is written for the model.
  it('summarises a description to its first sentence', () => {
    const vm = mountDialog().vm as any
    expect(vm.summarise('Delete a page. The delete is soft: nothing is erased.')).toBe(
      'Delete a page.',
    )
    expect(vm.summarise('No full stop here')).toBe('No full stop here')
    expect(vm.summarise('')).toBe('')
  })

  it('opens showing what the agent already has', () => {
    const vm = mountDialog([{ name: 'compose_record_lookup', permission: 'ask' }]).vm as any
    expect([...vm.draft.keys()]).toEqual(['compose_record_lookup'])
    expect(vm.rowMode({ name: 'compose_record_lookup', risk: 'read' })).toBe('ask')
  })

  // There is no fourth "default" segment: the default IS one of the three, and
  // a row with nothing set shows the one its risk decides.
  it('shows the risk default as the chosen segment', () => {
    const vm = mountDialog([
      { name: 'compose_record_lookup' },
      { name: 'compose_record_create' },
      { name: 'compose_record_delete' },
    ]).vm as any

    expect(vm.rowMode({ name: 'compose_record_lookup', risk: 'read' })).toBe('always')
    expect(vm.rowMode({ name: 'compose_record_create', risk: 'write' })).toBe('ask')
    expect(vm.rowMode({ name: 'compose_record_delete', risk: 'destructive' })).toBe('ask')
  })

  // Choosing the mode the risk would have given anyway is not a decision to
  // store: pinning it would freeze the tool if the rule ever changed.
  it('stores an override only when it differs from the risk default', () => {
    const w = mountDialog([{ group: 'usage', maxRisk: 'write', allow: [] }])
    const vm = w.vm as any

    vm.setMode({ name: 'compose_record_create', groups: ['usage'], risk: 'write' }, 'ask')
    expect(vm.draft.has('compose_record_create')).toBe(false)

    vm.setMode({ name: 'compose_record_create', groups: ['usage'], risk: 'write' }, 'always')
    expect(vm.draft.has('compose_record_create')).toBe(true)
  })

  // A grant carries a namespace scope set elsewhere in the editor; the dialog
  // chooses tools and modes and must not quietly drop the rest of the entry.
  it('keeps a grant scope through an edit', () => {
    const scoped = {
      name: 'compose_record_lookup',
      description: 'Reads',
      allow: [{ namespaceID: '100', moduleIDs: [] }],
    }
    const w = mountDialog([scoped])
    const vm = w.vm as any

    vm.setMode({ name: 'compose_record_lookup', risk: 'read' }, 'ask')
    vm.apply()

    const [applied] = w.emitted('apply') as any[]
    expect(applied[0]).toEqual([{ ...scoped, permission: 'ask' }])
  })

  // "All data tools, but ask before deleting" is a family grant plus a named
  // entry. Setting a mode on a tool the family covers has to write that entry.
  it('writes a named override beside a family grant', () => {
    const family = { group: 'usage', maxRisk: 'destructive', allow: [] }
    const w = mountDialog([family])
    const vm = w.vm as any

    vm.setMode({ name: 'compose_record_delete', groups: ['usage'], risk: 'destructive' }, 'deny')
    vm.apply()

    const [applied] = w.emitted('apply') as any[]
    expect(applied[0]).toEqual([
      family,
      { name: 'compose_record_delete', description: '', allow: [], permission: 'deny' },
    ])
  })

  // Blocking a tool nothing else grants is saying nothing about it: the entry
  // goes, rather than staying behind as a grant that grants nothing.
  it('drops the entry when blocking a tool no family covers', () => {
    const w = mountDialog()
    const vm = w.vm as any
    const create = { name: 'compose_record_create', risk: 'write' }

    vm.setMode(create, 'ask')
    expect(vm.toolOn(create)).toBe(true)

    vm.setMode(create, 'deny')
    expect(vm.toolOn(create)).toBe(false)

    vm.apply()
    const [applied] = w.emitted('apply') as any[]
    expect(applied[0]).toEqual([])
  })

  // Clearing an override the session added removes the entry rather than
  // leaving a grant that says nothing.
  it('drops an override cleared back to default', () => {
    const family = { group: 'usage', maxRisk: 'destructive', allow: [] }
    const w = mountDialog([family])
    const vm = w.vm as any
    const del = { name: 'compose_record_delete', groups: ['usage'], risk: 'destructive' }

    vm.setMode(del, 'deny')
    vm.setMode(del, 'ask')
    vm.apply()

    const [applied] = w.emitted('apply') as any[]
    expect(applied[0]).toEqual([family])
  })
})

// The dialog teleports to body, so what it renders is not inside the wrapper.
async function mountRendered(grants: any[] = [], extra: Record<string, unknown> = {}) {
  const PrimeVue = (await import('primevue/config')).default
  const Dialog = (await import('primevue/dialog')).default
  const Button = (await import('primevue/button')).default

  const w = mount(AgentToolDialog, {
    props: { visible: true, tools, grants, disabled: false, ...extra },
    global: {
      plugins: [PrimeVue],
      components: { CDialog, CCheckbox, CInputChoices, Dialog, Button },
      mocks: { $t: (k: string) => k },
      stubs: {
        Checkbox: true,
        Select: true,
        Message: true,
        SelectButton: { template: '<div data-testid="mode-toggle" />' },
      },
    },
  })

  await flushPromises()
  return w
}

describe('AgentToolDialog footer', () => {
  // Every other dialog in the app footers at `size="small"`; this one shipped
  // at the default and read a size larger than all of them.
  it('sizes its footer buttons like every other dialog', async () => {
    const w = await mountRendered()

    const buttons = [...document.querySelectorAll('.p-dialog-footer button')]
    expect(buttons.length).toBe(2)
    for (const b of buttons) expect([...b.classList]).toContain('p-button-sm')

    w.unmount()
  })
})

describe('AgentToolDialog section headers', () => {
  // Thirty rows go past in People and access; losing the subject and its
  // permission control off the top means scrolling back to use either.
  it('pins a section header while its rows scroll', async () => {
    const w = await mountRendered()
    const heads = [...document.querySelectorAll('.tool-section-head')]

    expect(heads.length).toBeGreaterThan(0)
    for (const h of heads) {
      expect([...h.classList]).toContain('sticky')
      expect([...h.classList]).toContain('top-0')
    }

    w.unmount()
  })

  // One chevron that turns, rather than two icons swapped for each other.
  it('turns the chevron with the section rather than swapping icons', async () => {
    const w = await mountRendered()
    const chevrons = [...document.querySelectorAll('.tool-section-chevron')]

    expect(chevrons.length).toBeGreaterThan(1)
    expect(chevrons.every(c => c.classList.contains('pi-chevron-right'))).toBe(true)
    expect(chevrons.map(c => c.getAttribute('data-open'))).toContain('true')
    expect(chevrons.map(c => c.getAttribute('data-open'))).toContain('false')

    w.unmount()
  })
})

describe('AgentToolDialog blocked rows', () => {
  // Blocked is the off state, so a row the agent does not have reads as blocked
  // rather than showing a default it is not following.
  it('reads a tool the agent does not have as blocked', () => {
    const vm = mountDialog().vm as any
    const lookup = { name: 'compose_record_lookup', risk: 'read' }

    expect(vm.rowMode(lookup)).toBe('deny')
    vm.setMode(lookup, 'always')
    expect(vm.rowMode(lookup)).toBe('always')
  })

  // Only what the row says recedes. The control is how a blocked tool is turned
  // back on, so dimming it dimmed the one thing on the row that must stay
  // reachable — and left a list where every control looked half-disabled.
  it("recedes a blocked row's text and not its control", async () => {
    const w = await mountRendered()
    const rows = [...document.querySelectorAll('[data-blocked]')]

    expect(rows.length).toBe(2)
    expect(rows.every(r => r.getAttribute('data-blocked') === 'true')).toBe(true)
    expect(rows.every(r => r.classList.contains('tool-mode'))).toBe(true)
    expect(rows.every(r => r.querySelector('[data-testid="mode-toggle"]'))).toBe(true)

    for (const mode of rows) {
      const row = mode.parentElement!
      const receded = [...row.querySelectorAll('.tool-row-blocked')]

      // The row itself must not carry it, or the control recedes with the text.
      expect(row.classList.contains('tool-row-blocked')).toBe(false)
      expect(receded.length).toBe(1)
      expect(receded[0].querySelector('.text-color')).toBeTruthy()
      expect(receded[0].contains(mode)).toBe(false)
    }

    // The band the pointer lights up is the whole row, controls included.
    expect(rows.every(r => r.parentElement!.classList.contains('tool-row'))).toBe(true)

    w.unmount()
  })

  it('leaves out the sub-label when a section holds one subject', async () => {
    const w = await mountRendered()
    const labels = [...document.querySelectorAll('.p-dialog .uppercase')].map(e =>
      e.textContent.trim(),
    )

    // The open section is Records, whose only area repeats its own name.
    expect(labels).toEqual([])
    w.unmount()
  })

  it('shows the control on a tool the agent has', async () => {
    const w = await mountRendered([{ name: 'compose_record_lookup' }])
    const shown = [...document.querySelectorAll('[data-blocked="false"]')]

    expect(shown.length).toBe(1)
    expect(shown[0].getAttribute('data-blocked')).toBe('false')

    w.unmount()
  })
})

describe('AgentToolDialog settings', () => {
  const scoped = {
    name: 'compose_record_lookup',
    permission: 'always',
    description: 'only open leads',
    allow: [{ namespaceID: '100', moduleIDs: ['7', '404'] }],
  }
  const lookup = { name: 'compose_record_lookup', risk: 'read' }

  // The gear looks the same whether or not anything is behind it, so a
  // configured tool could only be found by opening all of them.
  it('names the modules a row is narrowed to', () => {
    const w = mount(AgentToolDialog, {
      props: {
        visible: true,
        tools,
        grants: [scoped],
        disabled: false,
        modules: [{ moduleID: '7', name: 'Orders' }],
      },
      global: {
        components: { CDialog, CCheckbox, CInputChoices },
        mocks: { $t: (k: string) => k },
      },
    })
    const vm = w.vm as any

    // 404 is not in the agent's namespace any more; it stays visible as an ID
    // rather than leaving the row looking narrower than it is.
    expect(vm.settingsModules(lookup)).toEqual(['Orders', '404'])
    expect(vm.settingsSummary(lookup)).toContain('summaryModules')
    expect(vm.settingsSummary(lookup)).toContain('summaryNote')
  })

  it('says nothing for a row carrying only a mode', () => {
    const vm = mountDialog([{ name: 'compose_record_lookup', permission: 'always' }]).vm as any
    expect(vm.settingsModules(lookup)).toEqual([])
    expect(vm.settingsSummary(lookup)).toBe('')
  })

  it('marks the gear of a configured row and leaves the others plain', async () => {
    const w = await mountRendered([scoped, { name: 'compose_record_delete', permission: 'ask' }])

    const configured = document.querySelector('[data-testid="configure-compose_record_lookup"]')!
    const plain = document.querySelector('[data-testid="configure-compose_record_delete"]')!

    expect(configured.classList.contains('p-button-secondary')).toBe(false)
    expect(plain.classList.contains('p-button-secondary')).toBe(true)

    w.unmount()
  })

  // Dropping the gear from a blocked row moved every permission control on it
  // right by the button's width, so the column ran ragged down the list.
  it("keeps the gear's place on a blocked row", async () => {
    const w = await mountRendered()

    const gears = [...document.querySelectorAll('[data-testid^="configure-"]')]
    const rows = [...document.querySelectorAll('.tool-mode')]

    expect(rows.length).toBeGreaterThan(0)
    expect(gears.length).toBe(rows.length)
    expect(gears.every(g => g.classList.contains('invisible'))).toBe(true)
    expect(gears.every(g => (g as HTMLButtonElement).disabled)).toBe(true)

    w.unmount()
  })
})

describe('AgentToolDialog search', () => {
  // A search opens every section so no match hides in a folded one — but the
  // chevron then did nothing, since open was forced rather than defaulted.
  it('still folds a section while a search is running', async () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.search = 'record'
    await nextTick()
    expect(vm.isOpen('people')).toBe(true)

    vm.toggleCollapsed('people')
    expect(vm.isOpen('people')).toBe(false)
  })

  it('hands back an unfolded list when the search clears', async () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.search = 'record'
    await nextTick()
    vm.toggleCollapsed('records')
    expect(vm.isOpen('records')).toBe(false)

    vm.search = ''
    await nextTick()
    expect(vm.isOpen('records')).toBe(true)
  })

  // A fold belongs to the search it was made in. Carried into the next one it
  // hides a section holding a match, which is what forcing everything open was
  // there to prevent.
  it('does not carry a fold from one search into the next', async () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.search = 'record'
    await nextTick()
    vm.toggleCollapsed('people')
    expect(vm.isOpen('people')).toBe(false)

    vm.search = ''
    await nextTick()
    vm.search = 'user'
    await nextTick()
    expect(vm.isOpen('people')).toBe(true)
  })

  // Folds made outside a search are the ones worth keeping.
  it('keeps a fold made before the search through it', async () => {
    const w = mountDialog()
    const vm = w.vm as any

    vm.toggleCollapsed('records')
    expect(vm.isOpen('records')).toBe(false)

    vm.search = 'record'
    await nextTick()
    vm.search = ''
    await nextTick()
    expect(vm.isOpen('records')).toBe(false)
  })

  // An empty list and a search that matched nothing are different states, and
  // "No tool matches that" over an untouched search field reads as a bug.
  it('tells an empty tool list apart from a search that found nothing', async () => {
    const empty = await mountRendered([], { tools: [] })
    expect(document.body.textContent).toContain('agent.editor.tools.dialog.empty')
    expect(document.body.textContent).not.toContain('agent.editor.tools.dialog.noMatches')
    empty.unmount()

    const w = await mountRendered()
    ;(w.vm as any).search = 'nothing matches this'
    await flushPromises()
    expect(document.body.textContent).toContain('agent.editor.tools.dialog.noMatches')
    w.unmount()
  })
})

describe('AgentToolDialog section control', () => {
  // Custom is no longer one of the Select's options, so the control has to show
  // it back through the value slot rather than by matching an option.
  it('displays custom without it being an option', async () => {
    const PrimeVue = (await import('primevue/config')).default
    const Dialog = (await import('primevue/dialog')).default
    const Button = (await import('primevue/button')).default
    const Select = (await import('primevue/select')).default

    const w = mount(AgentToolDialog, {
      props: {
        visible: true,
        tools,
        grants: [
          { name: 'compose_record_lookup', permission: 'always' },
          { name: 'compose_record_delete', permission: 'ask' },
        ],
        disabled: false,
      },
      global: {
        plugins: [PrimeVue],
        components: { CDialog, CCheckbox, CInputChoices, Dialog, Button, Select },
        mocks: { $t: (k: string) => k },
        stubs: { Checkbox: true, Message: true, SelectButton: true },
      },
    })
    await flushPromises()

    const trigger = document.querySelector('[data-testid="section-mode-records"]')!
    expect(trigger.textContent).toContain('agent.editor.tools.mode.custom')

    w.unmount()
  })
})

describe('AgentToolDialog row structure', () => {
  // The risk icon sat inside the title, so every title started one icon-width
  // right of the description belonging to it.
  it('keeps the risk icon out of the title', async () => {
    const w = await mountRendered()

    const titles = [...document.querySelectorAll('.tool-mode')].map(mode => {
      const row = mode.parentElement!
      return row.querySelector('.text-color')!
    })

    expect(titles.length).toBeGreaterThan(0)
    for (const title of titles) {
      expect(title.querySelector('i')).toBeNull()
      // Title and description are siblings, so they share a left edge.
      expect(title.nextElementSibling?.classList.contains('text-muted-color')).toBe(true)
    }

    w.unmount()
  })

  // `last:border-0` matched every row — each was the only element child of its
  // own v-for wrapper — so the list had no rules at all, and the one row that
  // grew one was the row whose settings were open, fencing them off from it.
  it('rules between rows, not between a row and its own settings', async () => {
    const w = await mountRendered([{ name: 'compose_record_lookup', permission: 'always' }])
    const vm = w.vm as any

    const wrappers = () =>
      [...document.querySelectorAll('.tool-mode')].map(m => m.parentElement!.parentElement!)

    const before = wrappers()
    expect(before.length).toBeGreaterThan(1)
    for (const el of before) expect([...el.classList]).toContain('border-b')

    vm.toggleConfiguring('compose_record_lookup')
    await flushPromises()

    // The settings open inside the row's own text column, so the row keeps its
    // rule and nothing is drawn between the two.
    const drawer = document.querySelector('[data-testid="tool-settings-compose_record_lookup"]')!
    expect(drawer).toBeTruthy()

    const column = drawer.closest('.min-w-0')!
    expect(column.querySelector('.text-color')?.textContent?.trim()).toBe('Lookup record')

    for (const el of wrappers()) expect([...el.classList]).toContain('border-b')

    w.unmount()
  })
})

describe('AgentToolDialog actions', () => {
  const actions = [
    {
      name: 'taq_42',
      kind: 'taq',
      title: 'Nightly sweep',
      description: 'Closes stale leads. Runs over every module.',
      params: [
        { name: 'queue', type: 'String', required: true },
        { name: 'note', type: 'String', required: false },
      ],
    },
    { name: 'workflow_7', kind: 'workflow', title: 'Triage', description: '', params: [] },
  ]

  function mountActions(grants: any[] = []) {
    return mount(AgentToolDialog, {
      props: { visible: true, tools, actions, grants, disabled: false },
      global: { mocks: { $t: (k: string) => k } },
    })
  }

  function applied(w: any) {
    w.vm.apply()
    return (w.emitted('apply') as any[]).at(-1)[0]
  }

  it('lists every TAQ and workflow under Actions, each as its own row', () => {
    const vm = mountActions().vm as any
    const section = domain(vm, 'actions')

    expect(section.areas.map((a: any) => a.key)).toEqual(['taq', 'workflow'])
    expect(section.areas.flatMap((a: any) => a.tools.map((t: any) => t.name))).toEqual([
      'taq_42',
      'workflow_7',
    ])
    expect(vm.toolOn({ name: 'taq_42' })).toBe(false)
  })

  it('finds an action by its title or its kind', async () => {
    const w = mountActions()
    const vm = w.vm as any

    vm.search = 'sweep'
    await nextTick()
    expect(toolNames(vm)).toEqual(['taq_42'])

    vm.search = 'agent.editor.tools.dialog.actions.kind.workflow'
    await nextTick()
    expect(toolNames(vm)).toEqual(['workflow_7'])
  })

  // Running an automation writes, so the mode a granted action follows on its
  // own is Needs approval, and choosing it stores no override.
  it('grants an action as a named entry that asks by default', () => {
    const w = mountActions()
    const vm = w.vm as any
    const taq = { name: 'taq_42' }

    vm.setMode(taq, 'ask')
    expect(vm.rowMode(taq)).toBe('ask')
    vm.setMode({ name: 'workflow_7' }, 'always')

    expect(applied(w)).toEqual([
      { name: 'taq_42', description: '', allow: [], permission: '' },
      { name: 'workflow_7', description: '', allow: [], permission: 'always' },
    ])
  })

  // No family covers an action, so blocking one is the same as never naming
  // it: the entry goes, and no deny entry is left behind.
  it('drops the entry of a blocked action', () => {
    const w = mountActions([
      { group: 'usage', maxRisk: 'destructive' },
      { name: 'taq_42', permission: 'always', description: 'only at night' },
    ])
    const vm = w.vm as any

    vm.setMode({ name: 'taq_42' }, 'deny')
    expect(applied(w)).toEqual([{ group: 'usage', maxRisk: 'destructive' }])
  })

  it('keeps a family from covering an action', () => {
    const vm = mountActions([{ group: 'usage', maxRisk: 'destructive' }]).vm as any
    expect(vm.toolOn({ name: 'taq_42', groups: ['usage'] })).toBe(false)
    expect(vm.heldCount).toBe(2)
  })

  it('writes the note for the model to the entry', () => {
    const w = mountActions([{ name: 'taq_42' }])
    const vm = w.vm as any

    vm.patchEntry({ name: 'taq_42' }, { description: 'Only for leads older than a month' })
    expect(applied(w)[0].description).toBe('Only for leads older than a month')
  })

  it("pins a TAQ's input into the entry's overrides, and unpinning removes it", () => {
    const w = mountActions([{ name: 'taq_42', permission: 'always' }])
    const vm = w.vm as any
    const taq = { name: 'taq_42' }

    vm.setPinned(taq, 'queue', true)
    expect(vm.isPinned(taq, 'queue')).toBe(true)
    vm.setPinValue(taq, 'queue', 'ops')
    expect(applied(w)[0].context).toEqual({ overrides: { queue: 'ops' } })
    expect(vm.settingsSummary(taq)).toContain('summaryPins')

    vm.setPinned(taq, 'queue', false)
    expect(vm.isPinned(taq, 'queue')).toBe(false)
    expect(applied(w)[0].context).toBeUndefined()
  })

  it('reads back pins the agent was opened with', () => {
    const vm = mountActions([{ name: 'taq_42', context: { overrides: { queue: 'ops' } } }])
      .vm as any

    expect(vm.isPinned({ name: 'taq_42' }, 'queue')).toBe(true)
    expect(vm.pinValue({ name: 'taq_42' }, 'queue')).toBe('ops')
    expect(vm.isPinned({ name: 'taq_42' }, 'note')).toBe(false)
  })

  it('shows a pin control for each input of a granted TAQ', async () => {
    const w = mount(AgentToolDialog, {
      attachTo: document.body,
      props: { visible: true, tools, actions, grants: [{ name: 'taq_42' }], disabled: false },
      global: { mocks: { $t: (k: string) => k } },
    })
    const vm = w.vm as any

    vm.toggleConfiguring('taq_42')
    await flushPromises()

    expect(document.querySelector('[data-testid="pins-taq_42"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="pin-taq_42-queue"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="pin-taq_42-note"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="action-taq_42"]')).toBeTruthy()

    w.unmount()
  })
})
