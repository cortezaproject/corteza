import { describe, expect, it } from 'vitest'
import { resourceKind } from '@planetcrust/human-vue'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'
import {
  TRANSFER_KINDS,
  exportSelector,
  inProject,
  itemSelector,
  listedSelectors,
  builtinRole,
  mayExportApplication,
  mayExportChart,
  mayExportModule,
  mayExportNamespace,
  mayExportPage,
  mayExportRole,
  mayExportTAQ,
  mayExportTemplate,
  mayExportWorkflow,
  resourceSelector,
  sortTransferItems,
  transferKind,
} from './transferKinds'

const t = (k, n) => `${k}#${n}`
const te = () => true

// The kinds the server names in a manifest or a plan, by the code that emits them
// (export_selection.go selection kinds and shortKind, a TAQ's requirements as
// portable_refs.go kindLabel names them, import_instance.go and the manifest's
// settings count)
const EMITTED = [
  'namespace',
  'module',
  'page',
  'chart',
  'workflow',
  'taq',
  'role',
  'application',
  'template',
  'agent',
  'connection',
  'configured-connection',
  'user',
  'project',
  'settings',
]

const general = yaml.load(
  readFileSync(
    join(
      dirname(fileURLToPath(import.meta.url)),
      '../../../../../../locale/en/human-webapp/general.yaml',
    ),
    'utf8',
  ),
)

describe('transferKind', () => {
  it('draws every kind the server emits with its own glyph and hue', () => {
    for (const kind of EMITTED) {
      const look = transferKind(kind, { t, te })
      expect(resourceKind(look.resource), kind).toBeDefined()
      expect(look.hue).toBe(resourceKind(TRANSFER_KINDS[kind]).hue)
    }
  })

  it('holds only kinds the resource-kinds table knows', () => {
    for (const [kind, type] of Object.entries(TRANSFER_KINDS)) {
      expect(resourceKind(type), kind).toBeDefined()
    }
  })

  it('names every kind it knows, in the singular and the plural', () => {
    for (const kind of Object.keys(TRANSFER_KINDS)) {
      expect(general.transfer.kinds[kind], kind).toMatch(/^[^|]+ \| [^|]+$/)
    }
  })

  it('names a kind through the translation, counted', () => {
    expect(transferKind('module', { t, te }).label).toBe('general.transfer.kinds.module#1')
    expect(transferKind('module', { t, te }, 3).label).toBe('general.transfer.kinds.module#3')
  })

  it('draws a module, a page and a chart in the kind table hues they each have', () => {
    expect(transferKind('module', { t, te })).toMatchObject({
      resource: 'compose:module',
      hue: resourceKind('compose:module').hue,
    })
    expect(transferKind('chart', { t, te }).hue).toBe(resourceKind('compose:chart').hue)
    expect(transferKind('workflow', { t, te }).resource).toBe('automation:workflow')
  })

  it('falls back to a plain chip named by the raw kind', () => {
    expect(transferKind('gizmo', { t, te })).toEqual({ resource: '', hue: '', label: 'gizmo' })
    expect(transferKind('module', { t, te: () => false }).label).toBe('module')
    expect(transferKind('module').label).toBe('module')
  })
})

describe('selectors', () => {
  it('names a namespace or workflow by handle, the rest within their namespace', () => {
    expect(exportSelector('namespace', 'crm')).toBe('namespace:crm')
    expect(exportSelector('workflow', '42')).toBe('workflow:42')
    expect(exportSelector('module', 'lead', 'crm')).toBe('module:crm/lead')
  })

  it('names a role, a template and a TAQ by handle, an application by its name', () => {
    expect(resourceSelector.role({ roleID: '1', handle: 'sales' })).toBe('role:sales')
    expect(resourceSelector.taq({ automationID: '1', handle: 'on_deal' })).toBe('taq:on_deal')
    expect(resourceSelector.template({ templateID: '7', handle: 'invoice' })).toBe(
      'template:invoice',
    )
    expect(resourceSelector.template({ templateID: '7', handle: '' })).toBe('template:7')
  })

  it('keeps an application name with spaces and colons whole', () => {
    expect(resourceSelector.application({ applicationID: '1', name: 'Sales desk: EU' })).toBe(
      'application:Sales desk: EU',
    )
  })

  it('reads a plan row as a selector', () => {
    expect(itemSelector({ kind: 'page', handle: 'crm/leads' })).toBe('page:crm/leads')
  })
})

describe('what may be exported', () => {
  it('reads a project ID as one only when it names a project', () => {
    expect(inProject('42')).toBe(true)
    expect(inProject(42)).toBe(true)
    for (const none of [undefined, null, '', '0', 0]) expect(inProject(none)).toBe(false)
  })

  it('exports a namespace the caller may export, outside a project', () => {
    expect(mayExportNamespace({ canExportNamespace: true, projectID: '0' })).toBe(true)
    expect(mayExportNamespace({ canExportNamespace: true })).toBe(true)
    expect(mayExportNamespace({ canExportNamespace: true, projectID: '42' })).toBe(false)
    expect(mayExportNamespace({ canExportNamespace: false, projectID: '0' })).toBe(false)
    expect(mayExportNamespace(null)).toBe(false)
  })

  it('exports a workflow the caller may export, outside a project', () => {
    const wf = { workflowID: '1', projectID: '0', canExportWorkflow: true }
    expect(mayExportWorkflow(wf)).toBe(true)
    expect(mayExportWorkflow({ ...wf, projectID: '42' })).toBe(false)
    expect(mayExportWorkflow({ ...wf, canExportWorkflow: false })).toBe(false)
    expect(mayExportWorkflow(null)).toBe(false)
  })

  it("exports a module, page or chart only with its namespace's toggle and its own export", () => {
    const cases = [
      [mayExportModule, 'canExportModules', 'canExportModule'],
      [mayExportPage, 'canExportPages', 'canExportPage'],
      [mayExportChart, 'canExportCharts', 'canExportChart'],
    ]
    for (const [may, toggle, own] of cases) {
      const ns = { namespaceID: '9', [toggle]: true }
      const item = { [own]: true }
      expect(may(ns, item), own).toBe(true)
      expect(may({ ...ns, [toggle]: false }, item), toggle).toBe(false)
      expect(may(ns, { [own]: false }), own).toBe(false)
      expect(may({ ...ns, projectID: '7' }, item), own).toBe(false)
      expect(may({ ...ns, canExportNamespace: true, [toggle]: false }, item), own).toBe(false)
      expect(may(null, item), own).toBe(false)
    }
  })
})

describe('what else may be exported', () => {
  it('exports a TAQ the caller may export, outside a project, that has a handle', () => {
    const taq = {
      automationID: '1',
      handle: 'on_deal',
      projectID: '0',
      canExportNgAutomation: true,
    }
    expect(mayExportTAQ(taq)).toBe(true)
    expect(mayExportTAQ({ ...taq, projectID: '42' })).toBe(false)
    expect(mayExportTAQ({ ...taq, handle: '' })).toBe(false)
    expect(mayExportTAQ({ ...taq, canExportNgAutomation: false })).toBe(false)
    expect(mayExportTAQ(null)).toBe(false)
  })

  it('never exports a built-in role, a project role or one the caller may not export', () => {
    const role = { roleID: '1', handle: 'sales', canExportRole: true }
    expect(mayExportRole(role)).toBe(true)
    expect(mayExportRole({ ...role, canExportRole: false })).toBe(false)
    expect(mayExportRole({ ...role, projectID: '42' })).toBe(false)
    expect(mayExportRole({ ...role, handle: '' })).toBe(false)
    for (const handle of ['super-admin', 'Authenticated', 'anonymous']) {
      expect(builtinRole({ handle }), handle).toBe(true)
      expect(mayExportRole({ ...role, handle }), handle).toBe(false)
    }
    expect(mayExportRole({ ...role, isSystem: true })).toBe(false)
    expect(mayExportRole({ ...role, isBypass: true })).toBe(false)
  })

  it('exports an application by its name and a template, outside a project, as the caller may', () => {
    const app = { applicationID: '1', name: 'Desk', canExportApplication: true }
    expect(mayExportApplication(app)).toBe(true)
    expect(mayExportApplication({ ...app, name: ' ' })).toBe(false)
    expect(mayExportApplication({ ...app, projectID: '9' })).toBe(false)
    expect(mayExportApplication({ ...app, canExportApplication: false })).toBe(false)
    const tpl = { templateID: '1', handle: '', canExportTemplate: true }
    expect(mayExportTemplate(tpl)).toBe(true)
    expect(mayExportTemplate({ ...tpl, projectID: '9' })).toBe(false)
    expect(mayExportTemplate({ ...tpl, canExportTemplate: false })).toBe(false)
    expect(mayExportTemplate(null)).toBe(false)
  })
})

describe('listedSelectors', () => {
  it('takes the TAQs with a handle outside a project', () => {
    const items = [
      { automationID: '1', handle: 'notify', canExportNgAutomation: true },
      { automationID: '2', handle: '', canExportNgAutomation: true },
      { automationID: '3', handle: 'desk', projectID: '7', canExportNgAutomation: true },
      { automationID: '4', handle: 'quiet' },
    ]
    expect(listedSelectors('taq', items)).toEqual(['taq:notify'])
  })

  it("leaves out built-in roles, roles without a handle and a project's roles", () => {
    const items = [
      { roleID: '1', handle: 'editors' },
      { roleID: '2', handle: 'super-admin' },
      { roleID: '3', handle: 'authenticated', isSystem: true },
      { roleID: '4', handle: '' },
      { roleID: '5', handle: 'agents', projectID: '7' },
      { roleID: '6', handle: 'auditors', canExportRole: false },
    ].map(r => ({ canExportRole: true, ...r }))
    expect(listedSelectors('role', items)).toEqual(['role:editors'])
  })

  it('takes applications by name and templates by handle or ID', () => {
    expect(
      listedSelectors('application', [
        { applicationID: '1', name: 'CRM', canExportApplication: true },
        { applicationID: '2', name: '  ', canExportApplication: true },
        { applicationID: '3', name: 'HR' },
      ]),
    ).toEqual(['application:CRM'])
    expect(
      listedSelectors(
        'template',
        [
          { templateID: '1', handle: 'invoice' },
          { templateID: '2' },
          { templateID: '3', handle: 'desk', projectID: '7' },
          { templateID: '4', handle: 'quiet', canExportTemplate: false },
        ].map(t => ({ canExportTemplate: true, ...t })),
      ),
    ).toEqual(['template:invoice', 'template:2'])
  })

  it('takes the namespaces the caller may export outside a project', () => {
    const items = [
      { namespaceID: '1', slug: 'crm', canExportNamespace: true },
      { namespaceID: '2', slug: 'hr', canExportNamespace: false },
      { namespaceID: '3', slug: 'desk', canExportNamespace: true, projectID: '7' },
    ]
    expect(listedSelectors('namespace', items)).toEqual(['namespace:crm'])
  })

  it("takes a namespace's modules, pages and charts the caller may each export", () => {
    const cases = [
      ['module', 'moduleID', 'canExportModules', 'canExportModule'],
      ['page', 'pageID', 'canExportPages', 'canExportPage'],
      ['chart', 'chartID', 'canExportCharts', 'canExportChart'],
    ]
    for (const [kind, id, toggle, own] of cases) {
      const items = [
        { [id]: '1', handle: 'home', [own]: true },
        { [id]: '2', [own]: true },
        { [id]: '3', handle: 'secret', [own]: false },
      ]
      const crm = { namespaceID: '9', slug: 'crm', [toggle]: true }
      expect(listedSelectors(kind, items, crm), kind).toEqual([`${kind}:crm/home`, `${kind}:crm/2`])
      expect(listedSelectors(kind, items, { ...crm, projectID: '7' }), kind).toEqual([])
      expect(listedSelectors(kind, items, { ...crm, [toggle]: false }), kind).toEqual([])
      expect(
        listedSelectors(kind, items, { ...crm, [toggle]: false, canExportNamespace: true }),
        kind,
      ).toEqual([])
    }
  })

  it('takes nothing of an empty list or an unknown kind', () => {
    expect(listedSelectors('taq', undefined)).toEqual([])
    expect(listedSelectors('chart', [{ chartID: '1' }])).toEqual([])
    expect(listedSelectors('workflow', [{ workflowID: '1', canExportWorkflow: true }])).toEqual([])
  })
})

describe('sortTransferItems', () => {
  it('lists workflows, then TAQs, then roles, applications and templates', () => {
    const sorted = sortTransferItems([
      { kind: 'template', handle: 'invoice' },
      { kind: 'agent', handle: 'helper' },
      { kind: 'application', handle: 'Desk' },
      { kind: 'role', handle: 'sales' },
      { kind: 'taq', handle: 'on_deal' },
      { kind: 'workflow', handle: 'wf' },
      { kind: 'module', handle: 'crm/deal' },
    ])
    expect(sorted.map(i => i.kind)).toEqual([
      'module',
      'workflow',
      'taq',
      'role',
      'application',
      'template',
      'agent',
    ])
  })

  it('lists a namespace first, then modules, pages, charts and workflows, each by name', async () => {
    const { sortTransferItems } = await import('./transferKinds')
    const sorted = sortTransferItems([
      { kind: 'workflow', name: 'Escalate' },
      { kind: 'chart', name: 'By status' },
      { kind: 'mystery', name: 'Unknown' },
      { kind: 'page', name: 'Detail' },
      { kind: 'module', name: 'Client' },
      { kind: 'module', name: 'Case' },
      { kind: 'namespace', name: 'Case Management' },
    ])
    expect(sorted.map(i => `${i.kind} ${i.name}`)).toEqual([
      'namespace Case Management',
      'module Case',
      'module Client',
      'page Detail',
      'chart By status',
      'workflow Escalate',
      'mystery Unknown',
    ])
  })
})
