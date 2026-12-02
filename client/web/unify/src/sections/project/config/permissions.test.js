import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { resourceKind } from '@planetcrust/human-vue'
import {
  accessIn,
  absorbOwnerRules,
  absorbTraces,
  agentVerbs,
  appVerbs,
  buildPermissionGroups,
  byComponent,
  chatbotVerbs,
  componentOf,
  customAppVerbs,
  fieldVerbFor,
  fieldVerbs,
  ownerRoleBase,
  ownerRoleExpr,
  ownerResources,
  ownerRolePayload,
  pageVerbs,
  readOwnerRules,
  recordVerbs,
  rowVerb,
  taqVerbs,
  togglePlan,
  tracePermissions,
  traceResources,
  verbScope,
  verbState,
  workflowVerbs,
  writePermissions,
} from './permissions'

const NS = '10'

const groups = () =>
  buildPermissionGroups({
    namespaceID: NS,
    applicationID: '7',
    modules: [
      {
        moduleID: '20',
        name: 'Tickets',
        createdAt: '2026-01-01',
        fields: [{ fieldID: '21', name: 'medical_note', label: 'Medical note' }],
      },
    ],
    pages: [
      { pageID: '30', title: 'Tickets', weight: 1 },
      { pageID: '31', title: 'Ticket', selfID: '30', moduleID: '20', weight: 1 },
    ],
    agents: [{ agentID: '40', meta: { short: 'Helper' } }],
    chatbots: [{ chatbotID: '50', name: 'Desk' }],
    taqs: [{ automationID: '60', meta: { short: 'Notify' } }],
    workflows: [{ workflowID: '70', meta: { name: 'Escalate' } }],
    customApps: [
      { applicationID: '90', name: 'b-app', unify: { kind: 'custom', name: 'Ticket board' } },
      { applicationID: '80', name: 'Aging', unify: { kind: 'custom' } },
    ],
  })

const rowOf = key =>
  groups()
    .flatMap(g => g.rows)
    .find(r => r.key === key)

describe('what each row shows besides its cells', () => {
  const shown = (overrides = {}) =>
    buildPermissionGroups({
      namespaceID: NS,
      modules: [
        {
          moduleID: '20',
          name: 'Tickets',
          meta: { icon: 'pi pi-ticket', color: 'rose' },
          fields: [{ fieldID: '21', name: 'due', kind: 'DateTime' }],
        },
      ],
      ...overrides,
    }).flatMap(g => g.rows.flatMap(r => [r, ...(r.fields || [])]))
  const find = (rows, key) => rows.find(r => r.key === key)

  it('gives a module its configured icon and hue, and a field its kind', () => {
    const rows = shown()
    expect(find(rows, 'module:20')).toMatchObject({ icon: 'pi pi-ticket', hue: 'rose' })
    expect(find(rows, 'field:20:21').fieldKind).toBe('DateTime')
  })

  it('gives an agent, chatbot, TAQ or workflow its own icon and colour', () => {
    const rows = shown({
      agents: [{ agentID: '40', status: 'active', meta: { icon: 'pi pi-bolt', color: 'rose' } }],
      chatbots: [{ chatbotID: '50', enabled: true, icon: 'pi pi-inbox', color: 'teal' }],
      taqs: [{ automationID: '60', meta: { icon: { type: 'name', value: 'bell' } } }],
      workflows: [{ workflowID: '70', enabled: true, meta: { icon: 'pi pi-truck' } }],
    })
    expect(find(rows, 'agent:40')).toMatchObject({ icon: 'pi pi-bolt', hue: 'rose' })
    expect(find(rows, 'chatbot:50')).toMatchObject({ icon: 'pi pi-inbox', hue: 'teal' })
    expect(find(rows, 'taq:60')).toMatchObject({ icon: 'pi pi-bell', hue: 'orange' })
    expect(find(rows, 'workflow:70')).toMatchObject({ icon: 'pi pi-truck', hue: 'orange' })
  })

  it('gives every other resource its register icon and hue', () => {
    const rows = shown({
      agents: [{ agentID: '40', status: 'active' }],
      chatbots: [{ chatbotID: '50', enabled: true }],
      taqs: [{ automationID: '60' }],
      workflows: [{ workflowID: '70', enabled: true }],
      customApps: [{ applicationID: '80', enabled: true, unify: { kind: 'custom' } }],
    })
    expect(find(rows, 'agent:40')).toMatchObject({
      icon: 'pi pi-sparkles',
      hue: 'violet',
      state: '',
    })
    expect(find(rows, 'chatbot:50')).toMatchObject({
      icon: 'pi pi-comments',
      hue: 'blue',
      state: '',
    })
    expect(find(rows, 'taq:60')).toMatchObject({
      icon: 'pi pi-bolt',
      hue: 'orange',
      state: '',
    })
    expect(find(rows, 'workflow:70')).toMatchObject({
      icon: 'pi pi-sitemap',
      hue: 'orange',
      state: '',
    })
    expect(find(rows, 'customApp:80')).toMatchObject({
      icon: resourceKind('system:application').icon,
      hue: 'blue',
      state: '',
    })
  })

  it('marks a hidden page, an inactive agent and disabled resources', () => {
    const rows = shown({
      pages: [{ pageID: '30', title: 'Tickets', visible: false }],
      agents: [{ agentID: '40', status: 'draft' }],
      chatbots: [{ chatbotID: '50', enabled: false }],
      taqs: [{ automationID: '60', enabled: false }],
      workflows: [{ workflowID: '70', enabled: false }],
      customApps: [{ applicationID: '80', enabled: false, unify: { kind: 'custom' } }],
    })
    expect(find(rows, 'page:30').state).toBe('hidden')
    expect(find(rows, 'agent:40').state).toBe('inactive')
    expect(
      ['chatbot:50', 'taq:60', 'workflow:70', 'customApp:80'].map(k => find(rows, k).state),
    ).toEqual(['disabled', 'disabled', 'disabled', 'disabled'])
  })
})

const opsOf = verb => verb.ops.map(o => `${o.resource} ${o.op}`)

describe('the operations each capability folds', () => {
  it('opens the app with the entry application and the namespace browse operations', () => {
    expect(opsOf(rowOf('app').verbs.open)).toEqual([
      'corteza::system:application/7 read',
      'corteza::system:application/7 access',
      'corteza::compose/ namespaces.search',
      'corteza::compose:namespace/10 read',
      'corteza::compose:namespace/10 pages.search',
      'corteza::compose:namespace/10 modules.search',
      'corteza::compose:namespace/10 charts.search',
      'corteza::compose:chart/10/* read',
    ])
  })

  it('folds records view, create, edit and delete onto the module, its records and its fields', () => {
    const { verbs } = rowOf('module:20')
    expect(opsOf(verbs.view)).toEqual([
      'corteza::compose:module/10/20 read',
      'corteza::compose:module/10/20 records.search',
      'corteza::compose:record/10/20/* read',
      'corteza::compose:module-field/10/20/* record.value.read',
    ])
    expect(opsOf(verbs.create)).toEqual(['corteza::compose:module/10/20 record.create'])
    expect(opsOf(verbs.edit)).toEqual(['corteza::compose:record/10/20/* update'])
    expect(opsOf(verbs.delete)).toEqual(['corteza::compose:record/10/20/* delete'])
    for (const v of [verbs.create, verbs.edit]) {
      expect(v.needs.map(o => `${o.resource} ${o.op}`)).toEqual([
        'corteza::compose:module-field/10/20/* record.value.update',
      ])
    }
  })

  it('gives pages, agents, chatbots and automations one runtime capability each', () => {
    expect(opsOf(rowOf('page:30').verbs.view)).toEqual([
      'corteza::compose:page/10/30 read',
      'corteza::compose:page-layout/10/30/* read',
    ])
    expect(opsOf(rowOf('agent:40').verbs.use)).toEqual(['corteza::system:agent/40 read'])
    expect(opsOf(rowOf('chatbot:50').verbs.answer)).toEqual([
      'corteza::system:chatbot/50 read',
      'corteza::system:chatbot/50 sessions.view',
      'corteza::system:chatbot/50 sessions.manage',
      'corteza::system:chatbot/50 sessions.handoff.manage',
    ])
    expect(opsOf(rowOf('taq:60').verbs.run)).toEqual([
      'corteza::automation:ng-automation/60 read',
      'corteza::automation:ng-automation/60 execute',
    ])
    expect(opsOf(rowOf('workflow:70').verbs.run)).toEqual([
      'corteza::automation:workflow/70 read',
      'corteza::automation:workflow/70 execute',
    ])
  })

  it('grants no builder operation anywhere', () => {
    const builder = /(^| )(update|delete|grant|manage|.*\.create|.*\.manage)$/
    const runtime = new Set([
      'corteza::compose:record/10/20/* update',
      'corteza::compose:record/10/20/* delete',
      'corteza::compose:module/10/20 record.create',
      'corteza::compose:module-field/10/20/* record.value.update',
      'corteza::system:chatbot/50 sessions.manage',
      'corteza::system:chatbot/50 sessions.handoff.manage',
    ])
    const all = groups().flatMap(g =>
      g.rows.flatMap(r =>
        Object.values(r.verbs).flatMap(v => [...opsOf(v), ...opsOf({ ops: v.needs || [] })]),
      ),
    )
    expect(all.filter(o => builder.test(o) && !runtime.has(o))).toEqual([])
  })

  it('lists the groups in order, pages as a tree, and leaves empty groups out', () => {
    expect(groups().map(g => g.key)).toEqual([
      'app',
      'records',
      'pages',
      'agents',
      'chatbots',
      'automations',
      'customApps',
    ])
    const pages = groups().find(g => g.key === 'pages').rows
    expect(pages.map(r => [r.name, r.kind, r.depth])).toEqual([
      ['Tickets', 'page', 0],
      ['Ticket', 'recordPage', 1],
    ])
    expect(buildPermissionGroups({ namespaceID: NS }).map(g => g.key)).toEqual(['app'])
  })

  it("lists the version's custom apps by name, each opened with read and access", () => {
    const rows = groups().find(g => g.key === 'customApps').rows
    expect(rows.map(r => [r.key, r.kind, r.name])).toEqual([
      ['customApp:80', 'customApp', 'Aging'],
      ['customApp:90', 'customApp', 'Ticket board'],
    ])
    expect(opsOf(rows[1].verbs.open)).toEqual([
      'corteza::system:application/90 read',
      'corteza::system:application/90 access',
    ])
    expect(rowVerb(rows[0], 'delete')).toBe('open')
  })

  it('shows the switched records capability on module rows only', () => {
    expect(rowVerb(rowOf('module:20'), 'edit')).toBe('edit')
    expect(rowVerb(rowOf('page:30'), 'edit')).toBe('view')
    expect(rowVerb(rowOf('taq:60'), 'delete')).toBe('run')
  })
})

describe('cell state', () => {
  const lookup = map => o => map[`${o.resource} ${o.op}`]
  const view = rowOf('module:20').verbs.view
  const create = rowOf('module:20').verbs.create
  const allOf = (verb, state) => Object.fromEntries(opsOf(verb).map(k => [k, state]))

  it('is allowed when every operation is, denied when none is', () => {
    expect(verbState(view, lookup(allOf(view, 'allow')))).toBe('allow')
    expect(verbState(view, lookup(allOf(view, 'inherit')))).toBe('deny')
    expect(verbState(view, lookup(allOf(view, 'deny')))).toBe('deny')
  })

  it('is partial when the folded operations disagree', () => {
    const map = allOf(view, 'allow')
    map['corteza::compose:module/10/20 records.search'] = 'deny'
    expect(verbState(view, lookup(map))).toBe('partial')
  })

  it('is partial when its operations are allowed and a shared need is not', () => {
    const map = allOf(create, 'allow')
    map['corteza::compose:module-field/10/20/* record.value.update'] = 'inherit'
    expect(verbState(create, lookup(map))).toBe('partial')
    map['corteza::compose:module-field/10/20/* record.value.update'] = 'allow'
    expect(verbState(create, lookup(map))).toBe('allow')
  })

  it('is denied when its own operations are, whatever its needs', () => {
    const map = {
      'corteza::compose:module/10/20 record.create': 'inherit',
      'corteza::compose:module-field/10/20/* record.value.update': 'allow',
    }
    expect(verbState(create, lookup(map))).toBe('deny')
  })

  it('is unknown while any operation is not loaded', () => {
    const map = allOf(view, 'allow')
    delete map['corteza::compose:record/10/20/* read']
    expect(verbState(view, lookup(map))).toBe('unknown')
  })

  it('reads traces per role', () => {
    const access = absorbTraces({}, '1', [
      { resource: 'corteza::system:agent/40', operation: 'read', access: 'allow' },
      { resource: 'corteza::system:agent/40', operation: 'update', access: 'inherit' },
      { resource: 'corteza::system/', operation: 'ai-conversation.create', access: 'allow' },
    ])
    absorbTraces(access, '2', [
      { resource: 'corteza::system:agent/40', operation: 'read', access: 'deny' },
    ])
    const use = rowOf('agent:40').verbs.use
    expect(verbState(use, accessIn(access, '1'))).toBe('allow')
    expect(verbState(use, accessIn(access, '2'))).toBe('deny')
    expect(verbState(use, accessIn(access, '3'))).toBe('unknown')
  })

  // An agent the role may read but not start a conversation with answers
  // nothing, so it is not yet held in full.
  it('is partial on an agent without the conversation it shares', () => {
    const use = rowOf('agent:40').verbs.use
    const map = {
      'corteza::system:agent/40 read': 'allow',
      'corteza::system/ ai-conversation.create': 'inherit',
    }
    expect(verbState(use, o => map[`${o.resource} ${o.op}`])).toBe('partial')
  })
})

// TL;DR: using an agent grants starting a conversation, and revoking one agent
// leaves it for the others.
// Example: an applicant allowed to use the help agent was refused "not allowed
// to create AI conversations" — the cell granted only the agent's read.
describe('agent use', () => {
  const row = rowOf('agent:40')
  const rules = list => list.map(r => `${r.resource} ${r.operation} ${r.access}`)

  it('allowing writes the agent read and the shared conversation', () => {
    expect(rules(togglePlan(row, 'use', true, () => 'inherit'))).toEqual([
      'corteza::system:agent/40 read allow',
      'corteza::system/ ai-conversation.create allow',
    ])
  })

  it('revoking takes the agent read and leaves the conversation', () => {
    expect(rules(togglePlan(row, 'use', false, () => 'allow'))).toEqual([
      'corteza::system:agent/40 read inherit',
    ])
  })
})

describe('toggling', () => {
  const row = rowOf('module:20')
  const VALUES = 'corteza::compose:module-field/10/20/* record.value.update'
  const rules = list =>
    list.map(r => `${r.own ? 'own ' : ''}${r.resource} ${r.operation} ${r.access}`)
  const accessOf = map => o => map[`${o.resource} ${o.op}`] || 'inherit'

  it('allowing writes the operations and their needs as allow', () => {
    expect(rules(togglePlan(row, 'create', true, accessOf({})))).toEqual([
      'corteza::compose:module/10/20 record.create allow',
      `${VALUES} allow`,
    ])
  })

  it('revoking removes the rules rather than denying', () => {
    expect(rules(togglePlan(row, 'view', false, accessOf({})))).toEqual([
      'corteza::compose:module/10/20 read inherit',
      'corteza::compose:module/10/20 records.search inherit',
      'corteza::compose:record/10/20/* read inherit',
      'corteza::compose:module-field/10/20/* record.value.read inherit',
      'own corteza::compose:record/10/20/* read inherit',
    ])
  })

  it('allowing in a scope moves the scoped op and clears the other scope', () => {
    expect(rules(togglePlan(row, 'delete', true, accessOf({}), 'own'))).toEqual([
      'own corteza::compose:record/10/20/* delete allow',
      'corteza::compose:record/10/20/* delete inherit',
    ])
    expect(rules(togglePlan(row, 'delete', true, accessOf({})))).toEqual([
      'corteza::compose:record/10/20/* delete allow',
      'own corteza::compose:record/10/20/* delete inherit',
    ])
  })

  it('hiding a field denies it; showing it removes the deny', () => {
    const field = rowOf('module:20').fields[0]
    expect(rules(togglePlan(field, 'view', false, accessOf({})))).toEqual([
      'corteza::compose:module-field/10/20/21 record.value.read deny',
    ])
    expect(rules(togglePlan(field, 'edit', true, accessOf({})))).toEqual([
      'corteza::compose:module-field/10/20/21 record.value.update inherit',
    ])
  })

  it('revoking keeps a need another held capability of the row uses', () => {
    const editHeld = accessOf({
      'corteza::compose:record/10/20/* update': 'allow',
      [VALUES]: 'allow',
    })
    expect(rules(togglePlan(row, 'create', false, editHeld))).toEqual([
      'corteza::compose:module/10/20 record.create inherit',
    ])
    expect(rules(togglePlan(row, 'create', false, accessOf({ [VALUES]: 'allow' })))).toEqual([
      'corteza::compose:module/10/20 record.create inherit',
      `${VALUES} inherit`,
    ])
  })

  it('batches the rules per component, one write each', async () => {
    const app = rowOf('app')
    const plan = togglePlan(app, 'open', true, accessOf({}))
    expect(Object.keys(byComponent(plan))).toEqual(['system', 'compose'])

    const apis = {
      system: { permissionsUpdate: vi.fn(async () => ({})) },
      compose: { permissionsUpdate: vi.fn(async () => ({})) },
      automation: { permissionsUpdate: vi.fn(async () => ({})) },
    }
    await writePermissions(apis, '99', plan)
    expect(apis.system.permissionsUpdate).toHaveBeenCalledTimes(1)
    expect(apis.compose.permissionsUpdate).toHaveBeenCalledTimes(1)
    expect(apis.automation.permissionsUpdate).not.toHaveBeenCalled()
    expect(apis.system.permissionsUpdate.mock.calls[0][0]).toEqual({
      roleID: '99',
      rules: [
        { resource: 'corteza::system:application/7', operation: 'read', access: 'allow' },
        { resource: 'corteza::system:application/7', operation: 'access', access: 'allow' },
      ],
    })
    expect(apis.compose.permissionsUpdate.mock.calls[0][0].rules.map(r => r.resource)).toEqual([
      'corteza::compose/',
      'corteza::compose:namespace/10',
      'corteza::compose:namespace/10',
      'corteza::compose:namespace/10',
      'corteza::compose:namespace/10',
      'corteza::compose:chart/10/*',
    ])
  })
})

describe('reading', () => {
  it('names the component of each resource kind', () => {
    expect(componentOf('corteza::compose/')).toBe('compose')
    expect(componentOf('corteza::compose:record/1/2/*')).toBe('compose')
    expect(componentOf('corteza::system:agent/4')).toBe('system')
    expect(componentOf('corteza::automation:workflow/4')).toBe('automation')
  })

  it('traces every resource once, per component', () => {
    const r = traceResources(groups())
    expect(Object.keys(r).sort()).toEqual(['automation', 'compose', 'system'])
    expect(new Set(r.compose).size).toBe(r.compose.length)
    expect(r.automation).toEqual([
      'corteza::automation:ng-automation/60',
      'corteza::automation:workflow/70',
    ])
  })

  it('traces per role, component and chunk, and leaves a failed call unknown', async () => {
    const trace = component =>
      vi.fn(async ({ roleID, resource }) => {
        if (component === 'automation') throw new Error('refused')
        return resource.map(res => ({
          resource: res,
          operation: 'read',
          access: `allow-${roleID[0]}`,
        }))
      })
    const apis = {
      system: { permissionsTrace: trace('system') },
      compose: { permissionsTrace: trace('compose') },
      automation: { permissionsTrace: trace('automation') },
    }
    const compose = Array.from({ length: 45 }, (_, i) => `corteza::compose:page/10/${i}`)
    const access = await tracePermissions(apis, ['1', '2'], {
      compose,
      system: ['corteza::system:agent/40'],
      automation: ['corteza::automation:workflow/70'],
    })
    expect(apis.compose.permissionsTrace).toHaveBeenCalledTimes(4)
    expect(apis.system.permissionsTrace).toHaveBeenCalledTimes(2)
    expect(apis.compose.permissionsTrace.mock.calls[0][0].resource).toHaveLength(40)
    expect(access['2|corteza::system:agent/40|read']).toBe('allow-2')
    expect(access['1|corteza::automation:workflow/70|read']).toBeUndefined()
  })
})

// The server's project permission tools fold the same capabilities into the
// same rules; the golden file is written from the Go table and both sides are
// held to it.
describe('the server mirror', () => {
  const golden = JSON.parse(
    readFileSync(
      join(
        __dirname,
        '../../../../../../../server/system/agentic/testdata/project_permission_verbs.json',
      ),
      'utf8',
    ),
  )

  const verbs = {
    app: appVerbs('1', '9'),
    appWithoutEntry: appVerbs('1', ''),
    module: recordVerbs('1', '2'),
    field: fieldVerbs('1', '2', '10'),
    page: pageVerbs('1', '3'),
    agent: agentVerbs('4'),
    chatbot: chatbotVerbs('5'),
    taq: taqVerbs('6'),
    workflow: workflowVerbs('7'),
    application: customAppVerbs('8'),
  }

  const key = o => `${o.own ? 'own:' : ''}${o.resource}|${o.op}`
  const heldAccess =
    (held, denied = []) =>
    o => {
      if (held.includes(key(o))) return 'allow'
      if (denied.includes(key(o))) return 'deny'
      return 'inherit'
    }

  it('takes the same operations per capability', () => {
    expect(JSON.parse(JSON.stringify(verbs))).toEqual(golden.verbs)
  })

  it('plans the same rules for a toggle', () => {
    for (const c of golden.plans) {
      const access = heldAccess(c.held, c.denied)
      const plan = togglePlan({ verbs: verbs[c.kind] }, c.verb, c.allow, access, c.scope)
      expect(plan, `${c.kind} ${c.verb} ${c.allow} ${c.scope || ''}`).toEqual(c.plan)
    }
  })

  it('reads the same state', () => {
    for (const c of golden.states) {
      const access = heldAccess(c.held, c.denied)
      const label = `${c.kind} ${c.verb} ${c.held.join(',')}`
      expect(verbState(verbs[c.kind][c.verb], access), label).toBe(c.state)
      expect(verbScope(verbs[c.kind][c.verb], access), label).toBe(c.scope || '')
    }
  })

  it("writes the server's owner role condition", () => {
    expect(ownerRoleExpr('42')).toBe(golden.ownerRoleExpr)
  })
})

describe('own records', () => {
  const views = recordVerbs('1', '2').view
  const OWN_READ = 'corteza::compose:record/1/2/*'

  it('reads an own op as inherit once the owner role was read, unknown before', () => {
    const access = {}
    expect(accessIn(access, 'r1')({ resource: OWN_READ, op: 'read', own: true })).toBeUndefined()
    absorbOwnerRules(access, 'r1', [{ resource: OWN_READ, operation: 'read', access: 'allow' }])
    expect(accessIn(access, 'r1')({ resource: OWN_READ, op: 'read', own: true })).toBe('allow')
    expect(accessIn(access, 'r1')({ resource: OWN_READ, op: 'delete', own: true })).toBe('inherit')
    expect(
      accessIn(access, 'r1')({ resource: OWN_READ, op: 'read' }),
      'not the role',
    ).toBeUndefined()
  })

  it('folds view in the scope it is held in', () => {
    const access = {}
    absorbTraces(
      access,
      'r1',
      views.ops
        .filter(o => o.resource !== OWN_READ)
        .map(o => ({ resource: o.resource, operation: o.op, access: 'allow' }))
        .concat([{ resource: OWN_READ, operation: 'read', access: 'inherit' }]),
    )
    absorbOwnerRules(access, 'r1', [{ resource: OWN_READ, operation: 'read', access: 'allow' }])
    expect(verbState(views, accessIn(access, 'r1'))).toBe('allow')
    expect(verbScope(views, accessIn(access, 'r1'))).toBe('own')
  })

  it('knows an owner role by its condition', () => {
    expect(ownerRoleBase({ meta: { context: { expr: ownerRoleExpr('42') } } })).toBe('42')
    expect(ownerRoleBase({ meta: { context: { expr: 'true' } } })).toBe('')
    expect(ownerRoleBase({ meta: {} })).toBe('')
    expect(ownerRolePayload('7', { roleID: '42', name: 'Staff', handle: 'proj_7_staff' })).toEqual({
      projectID: '7',
      name: 'Staff (own records)',
      handle: 'proj_7_staff_own',
      meta: { context: { resourceTypes: ['corteza::compose:record'], expr: ownerRoleExpr('42') } },
    })
  })

  it('writes own rules to the owner role, made only when one allows', async () => {
    const calls = []
    const apis = {
      compose: { permissionsUpdate: vi.fn(async a => calls.push(a)) },
    }
    const ensure = vi.fn(async allows => (allows ? 'o1' : ''))
    await writePermissions(
      apis,
      'r1',
      [
        { resource: OWN_READ, operation: 'read', access: 'allow', own: true },
        { resource: OWN_READ, operation: 'read', access: 'inherit' },
      ],
      ensure,
    )
    expect(ensure).toHaveBeenCalledWith(true)
    expect(calls).toEqual([
      { roleID: 'o1', rules: [{ resource: OWN_READ, operation: 'read', access: 'allow' }] },
      { roleID: 'r1', rules: [{ resource: OWN_READ, operation: 'read', access: 'inherit' }] },
    ])

    calls.length = 0
    await writePermissions(
      apis,
      'r1',
      [{ resource: OWN_READ, operation: 'read', access: 'inherit', own: true }],
      ensure,
    )
    expect(ensure).toHaveBeenLastCalledWith(false)
    expect(calls, 'nothing to clear without an owner role').toEqual([])
  })

  it('a re-read clears an own op whose rule is gone', () => {
    const access = {}
    absorbOwnerRules(access, 'r1', [{ resource: OWN_READ, operation: 'delete', access: 'allow' }])
    absorbOwnerRules(access, 'r1', [], [OWN_READ])
    expect(accessIn(access, 'r1')({ resource: OWN_READ, op: 'delete', own: true })).toBe('inherit')
  })

  it("reads the owner roles' rules under their base role", async () => {
    const apis = {
      compose: {
        permissionsRead: vi.fn(async () => [
          { resource: OWN_READ, operation: 'read', access: 'allow' },
        ]),
      },
    }
    const access = await readOwnerRules(apis, { r1: 'o1', r2: '' }, [OWN_READ])
    expect(apis.compose.permissionsRead).toHaveBeenCalledWith({
      roleID: 'o1',
      resource: [OWN_READ],
    })
    expect(accessIn(access, 'r1')({ resource: OWN_READ, op: 'read', own: true })).toBe('allow')
    expect(accessIn(access, 'r2')({ resource: OWN_READ, op: 'read', own: true })).toBe('inherit')
  })
})

it('reads owner rules on the record resources only', () => {
  expect(ownerResources(groups())).toEqual(['corteza::compose:record/10/20/*'])
})

describe('field rows', () => {
  it('lists every field of a module under it', () => {
    const [field] = rowOf('module:20').fields
    expect(field).toMatchObject({
      key: 'field:20:21',
      kind: 'field',
      name: 'Medical note',
      depth: 1,
    })
    expect(opsOf(field.verbs.view)).toEqual([
      'corteza::compose:module-field/10/20/21 record.value.read',
    ])
  })

  it('shows reading for view, writing for create and edit, nothing for delete', () => {
    expect(['view', 'create', 'edit', 'delete'].map(fieldVerbFor)).toEqual([
      'view',
      'edit',
      'edit',
      '',
    ])
  })

  it('is hidden when the field is denied, and follows the module otherwise', () => {
    const v = fieldVerbs('1', '2', '3').view
    expect(verbState(v, () => 'deny')).toBe('hidden')
    expect(verbState(v, () => 'allow')).toBe('allow')
    expect(verbState(v, () => 'inherit')).toBe('deny')
  })
})
