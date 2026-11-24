import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const upload = vi.hoisted(() => ({ raw: null }))

vi.mock(import('@planetcrust/human-vue'), async importOriginal => {
  const { ref } = await import('vue')
  return {
    ...(await importOriginal()),
    useFileUpload: () => ({
      uploading: ref(false),
      uploadError: ref(''),
      uploadFileRaw: (...args) => upload.raw(...args),
      reset: vi.fn(),
    }),
  }
})

const t = (k, p = {}) =>
  `${k}${typeof p === 'object' && Object.keys(p).length ? ' ' + JSON.stringify(p) : ''}`
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t, te: () => true }) }))

import ImportDialog from './ImportDialog.vue'

const Button = {
  props: ['label', 'disabled', 'loading'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const CDialog = {
  props: ['visible', 'title'],
  emits: ['update:visible'],
  template:
    '<div v-if="visible" v-bind="$attrs"><h2>{{ title }}</h2><slot /><footer><slot name="footer" /></footer></div>',
}
const CFileDropZone = {
  props: ['error', 'uploading'],
  emits: ['select'],
  template: '<div v-bind="$attrs"><p v-if="error" data-part="error">{{ error }}</p></div>',
}
// A choice of buttons: one per option, pressed by its data-choice
const CInputChoices = {
  props: ['modelValue', 'options', 'label'],
  emits: ['update:modelValue'],
  template:
    '<div v-bind="$attrs"><button v-for="o in options" :key="o.value" :data-choice="o.value" :data-on="o.value === modelValue" @click="$emit(\'update:modelValue\', o.value)">{{ o.label }}</button></div>',
}
const CCheckbox = {
  props: ['modelValue', 'label', 'hint', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" v-bind="$attrs" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}
const CPill = {
  props: ['tone'],
  template: '<span v-bind="$attrs" :data-tone="tone"><slot /></span>',
}
const CTypeChip = {
  props: ['label', 'resource', 'hue'],
  template: '<span v-bind="$attrs" :data-resource="resource" :data-hue="hue">{{ label }}</span>',
}
const slotted = { template: '<div v-bind="$attrs"><slot /></div>' }
// A segmented choice: one button per option, aria-checked on the chosen one
const CSegmented = {
  props: ['modelValue', 'options', 'testId', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<div v-bind="$attrs"><button v-for="o in options" :key="o.value" :data-choice="o.value" :aria-checked="o.value === modelValue" @click="$emit(\'update:modelValue\', o.value)">{{ o.label }}</button></div>',
}

const zip = { name: 'release.zip' }

const session = {
  sessionID: '7',
  name: 'release.zip',
  manifest: {
    format: 'human-bundle',
    exportedAt: '2026-11-20T12:50:30Z',
    parts: [
      {
        kind: 'resources',
        partial: true,
        holds: [
          { kind: 'namespace', handle: 'crm', name: 'CRM' },
          { kind: 'module', handle: 'crm/lead', name: 'Lead' },
          { kind: 'module', handle: 'crm/deal', name: 'Deal' },
        ],
      },
    ],
  },
}

const planned = (over = {}) => ({
  resources: 'resources/selection.yaml',
  items: [
    { kind: 'namespace', handle: 'crm', name: 'CRM', action: 'update' },
    { kind: 'module', handle: 'crm/lead', name: 'Lead', action: 'create' },
    { kind: 'module', handle: 'crm/deal', name: 'Deal', action: 'skip' },
  ],
  refusals: [],
  leftovers: [],
  requires: [],
  usedBy: [],
  ...over,
})

let api

const mountDialog = (props = {}) =>
  mount(ImportDialog, {
    props: { visible: false, ...props },
    global: {
      provide: { $SystemAPI: api },
      components: { Button },
      stubs: {
        CDialog,
        CFileDropZone,
        CInputChoices,
        CCheckbox,
        CPill,
        CTypeChip,
        CSegmented,
        CNotice: slotted,
      },
    },
  })

// Opens the dialog and drops a file on it
const choose = async (w, file = zip) => {
  await w.setProps({ visible: true })
  w.findComponent(CFileDropZone).vm.$emit('select', [file])
  await flushPromises()
}

const applyButton = w => w.get('[data-test-id="import-apply"]')

describe('ImportDialog', () => {
  beforeEach(() => {
    upload.raw = vi.fn().mockResolvedValue(session)
    api = {
      baseURL: 'http://api',
      accessTokenFn: () => 'tok',
      bundleImportUploadEndpoint: () => '/import/',
      bundleImportPlan: vi.fn().mockResolvedValue(planned()),
      bundleImportApply: vi.fn().mockResolvedValue({
        items: planned().items,
        leftovers: [],
        pruned: false,
        installed: [{ project: { projectID: '9', handle: 'desk', meta: { name: 'Desk' } } }],
      }),
      bundleImportDiscard: vi.fn().mockResolvedValue({}),
    }
  })

  it('uploads the file into a session and shows the plan of what it does here', async () => {
    const w = mountDialog()
    await choose(w)

    expect(upload.raw).toHaveBeenCalledWith(zip, { url: 'http://api/import/', token: 'tok' })
    expect(api.bundleImportPlan).toHaveBeenCalledWith({
      sessionID: '7',
      onExisting: 'update',
      prune: false,
      allowUnresolved: false,
      nameMatches: [],
    })

    const card = w.get('[data-test-id="import-file-card"]')
    expect(card.get('[data-part="file-name"]').text()).toBe('release.zip')
    expect(card.text()).toContain('general.transfer.import.file.selection')
    expect(w.get('[data-test-id="import-file-count-module"]').text()).toContain('2')

    const rows = w.findAll('[data-part="item"]')
    expect(rows.map(r => r.attributes('data-handle'))).toEqual(['crm', 'crm/deal', 'crm/lead'])
    expect(rows[2].get('[data-part="name"]').text()).toBe('Lead')
    expect(rows[2].get('[data-part="handle"]').text()).toBe('crm/lead')
    expect(rows.map(r => r.get('[data-tone]').attributes('data-tone'))).toEqual([
      'info',
      'neutral',
      'positive',
    ])

    // each row's kind is drawn in that kind's own glyph and hue
    const chip = rows[1].get('[data-part="kind"]')
    expect(chip.attributes('data-resource')).toBe('compose:module')
    expect(chip.attributes('data-hue')).toBeTruthy()

    // two of the three are written
    expect(applyButton(w).text()).toContain('"count":2')
    expect(applyButton(w).attributes('disabled')).toBeUndefined()
  })

  it('lists every refusal and holds the import while there are any', async () => {
    api.bundleImportPlan.mockResolvedValue(
      planned({
        items: [
          { kind: 'project', handle: 'desk', name: 'Desk', action: 'refuse', reason: 'not yours' },
          { kind: 'module', handle: 'crm/lead', name: 'Lead', action: 'create' },
        ],
        refusals: ['project "desk": not allowed to create projects', 'a second reason'],
      }),
    )
    const w = mountDialog()
    await choose(w)

    const refusals = w.get('[data-test-id="import-refusals"]')
    expect(refusals.findAll('[data-part="refusal"]').map(r => r.text())).toEqual([
      'project "desk": not allowed to create projects',
      'a second reason',
    ])
    const refused = w.get('[data-part="item"][data-kind="project"]')
    expect(refused.get('[data-part="note"]').text()).toBe('not yours')
    expect(refused.get('[data-tone]').attributes('data-tone')).toBe('negative')
    expect(applyButton(w).attributes('disabled')).toBeDefined()
  })

  it('asks for the plan again when a choice changes', async () => {
    const w = mountDialog()
    await choose(w)

    await w.get('[data-test-id="import-on-existing"] [data-choice="copy"]').trigger('click')
    await flushPromises()

    expect(api.bundleImportPlan).toHaveBeenLastCalledWith({
      sessionID: '7',
      onExisting: 'copy',
      prune: false,
      allowUnresolved: false,
      nameMatches: [],
    })
  })

  it('offers to delete leftovers only when there are some, and sends the choice', async () => {
    const w = mountDialog()
    await choose(w)
    expect(w.find('[data-test-id="import-leftovers"]').exists()).toBe(false)

    api.bundleImportPlan.mockResolvedValue(planned({ leftovers: ['module crm/old'] }))
    await w.get('[data-test-id="import-on-existing"] [data-choice="skip"]').trigger('click')
    await flushPromises()

    const leftovers = w.get('[data-test-id="import-leftovers"]')
    expect(leftovers.text()).toContain('module crm/old')
    await leftovers.get('[data-test-id="import-prune"]').setValue(true)
    await flushPromises()

    expect(api.bundleImportPlan).toHaveBeenLastCalledWith(
      expect.objectContaining({ onExisting: 'skip', prune: true }),
    )
  })

  it('lets references nothing holds through when told to import anyway', async () => {
    api.bundleImportPlan.mockResolvedValue(
      planned({
        refusals: [
          'resources/selection.yaml: references not found in the import or on this instance:\n  agent "42"',
        ],
      }),
    )
    const w = mountDialog()
    await choose(w)

    expect(applyButton(w).attributes('disabled')).toBeDefined()
    const notice = w.get('[data-test-id="import-unresolved"]')

    api.bundleImportPlan.mockResolvedValue(planned())
    await notice.get('[data-test-id="import-allow-unresolved"]').setValue(true)
    await flushPromises()

    expect(api.bundleImportPlan).toHaveBeenLastCalledWith(
      expect.objectContaining({ allowUnresolved: true }),
    )
    // the box stays to be unticked once the refusal is gone
    expect(w.find('[data-test-id="import-unresolved"]').exists()).toBe(true)
    expect(w.find('[data-test-id="import-refusals"]').exists()).toBe(false)
    expect(applyButton(w).attributes('disabled')).toBeUndefined()
  })

  it('lists what this instance must already have', async () => {
    api.bundleImportPlan.mockResolvedValue(
      planned({ requires: [{ kind: 'role', handle: 'sales', name: 'Sales' }] }),
    )
    const w = mountDialog()
    await choose(w)

    const requires = w.get('[data-test-id="import-requires"]')
    expect(requires.text()).toContain('Sales')
    expect(requires.get('[data-part="kind"]').attributes('data-resource')).toBe('system:role')
  })

  it('applies with the choices made, shows what it did and tells the host', async () => {
    const w = mountDialog()
    await choose(w)
    await applyButton(w).trigger('click')
    await flushPromises()

    expect(api.bundleImportApply).toHaveBeenCalledWith({
      sessionID: '7',
      onExisting: 'update',
      prune: false,
      allowUnresolved: false,
      nameMatches: [],
    })
    expect(w.emitted('imported')).toHaveLength(1)
    expect(w.get('[data-test-id="import-result-create"]').text()).toContain('"count":1')
    expect(w.get('[data-test-id="import-result-update"]').text()).toContain('"count":1')
    expect(w.get('[data-test-id="import-installed"]').text()).toContain('Desk')

    // the session closed with the apply: nothing to discard
    await w.get('[data-test-id="import-done"]').trigger('click')
    expect(w.emitted('update:visible')).toEqual([[false]])
    expect(api.bundleImportDiscard).not.toHaveBeenCalled()
  })

  it('keeps the plan and says why when the apply fails', async () => {
    api.bundleImportApply.mockRejectedValue(new Error('refused at the last moment'))
    const w = mountDialog()
    await choose(w)
    await applyButton(w).trigger('click')
    await flushPromises()

    expect(w.get('[data-test-id="import-apply-error"]').text()).toBe('refused at the last moment')
    expect(w.find('[data-test-id="import-plan-step"]').exists()).toBe(true)
    expect(w.emitted('imported')).toBeUndefined()
  })

  it('discards the session when the dialog closes', async () => {
    const w = mountDialog()
    await choose(w)
    await w.get('[data-test-id="import-cancel"]').trigger('click')

    expect(api.bundleImportDiscard).toHaveBeenCalledWith({ sessionID: '7' })
    expect(w.emitted('update:visible')).toEqual([[false]])

    // the host closing it after does not discard again
    await w.setProps({ visible: false })
    expect(api.bundleImportDiscard).toHaveBeenCalledTimes(1)
  })

  it('discards the session when another file is chosen', async () => {
    const w = mountDialog()
    await choose(w)
    await w.get('[data-test-id="import-choose-another"]').trigger('click')

    expect(api.bundleImportDiscard).toHaveBeenCalledWith({ sessionID: '7' })
    expect(w.find('[data-test-id="import-file-step"]').exists()).toBe(true)
  })

  it('refuses a file of another type before uploading it', async () => {
    const w = mountDialog()
    await choose(w, { name: 'notes.txt' })

    expect(w.get('[data-part="error"]').text()).toBe('general.transfer.import.invalidFile')
    expect(upload.raw).not.toHaveBeenCalled()
  })

  it('lets the host take a file of its own and closes', async () => {
    const takeFile = vi.fn().mockResolvedValue(true)
    const w = mountDialog({ takeFile })
    await choose(w, { name: 'old.json' })

    expect(takeFile).toHaveBeenCalledWith({ name: 'old.json' })
    expect(upload.raw).not.toHaveBeenCalled()
    expect(w.emitted('update:visible')).toEqual([[false]])
  })

  it('uploads a file the host does not take', async () => {
    const w = mountDialog({ takeFile: vi.fn().mockResolvedValue(false) })
    await choose(w)
    expect(upload.raw).toHaveBeenCalled()
  })

  it('lists TAQs, roles, applications and templates in their order, each in its own chip', async () => {
    api.bundleImportPlan.mockResolvedValue(
      planned({
        items: [
          { kind: 'template', handle: 'invoice', action: 'create' },
          { kind: 'application', handle: 'Desk', action: 'update' },
          { kind: 'role', handle: 'sales', name: 'Sales', action: 'create' },
          {
            kind: 'taq',
            handle: 'on_deal_copy',
            name: 'On deal (copy)',
            action: 'copy',
            reason: 'next to on_deal',
          },
          { kind: 'workflow', handle: 'wf', action: 'update' },
        ],
      }),
    )
    const w = mountDialog()
    await choose(w)

    const rows = w.findAll('[data-part="item"]')
    expect(rows.map(r => r.attributes('data-kind'))).toEqual([
      'workflow',
      'taq',
      'role',
      'application',
      'template',
    ])
    expect(rows.map(r => r.get('[data-part="kind"]').attributes('data-resource'))).toEqual([
      'automation:workflow',
      'automation:ng-automation',
      'system:role',
      'system:application',
      'system:template',
    ])
    expect(rows[1].get('[data-part="note"]').text()).toBe('next to on_deal')
  })

  it('words the line of a built-in role the import leaves to this instance', async () => {
    api.bundleImportPlan.mockResolvedValue(
      planned({
        items: [
          {
            kind: 'role',
            handle: 'super-admin',
            name: 'Super admin',
            action: 'skip',
            reason: 'built in; this instance keeps its own',
          },
        ],
      }),
    )
    const w = mountDialog()
    await choose(w)

    const row = w.get('[data-part="item"]')
    expect(row.get('[data-part="note"]').text()).toBe('general.transfer.import.builtinRole')
    expect(row.get('[data-tone]').text()).toBe('general.transfer.import.actions.skip')
  })
})

describe('resources matched by name', () => {
  const matchedPlan = () =>
    planned({
      items: [
        {
          kind: 'namespace',
          handle: '41',
          name: 'Validation',
          action: 'update',
          matchedByName: true,
          ref: 'namespace:11',
          matched: { name: 'Validation', createdAt: '2026-03-03T10:00:00Z' },
        },
        {
          kind: 'module',
          handle: '42',
          name: 'Test',
          action: 'update',
          matchedByName: true,
          ref: 'module:12',
          matched: { name: 'Test', namespace: 'Validation', createdAt: '2026-03-03T10:00:00Z' },
        },
        {
          kind: 'role',
          handle: '43',
          name: 'TestRole',
          action: 'update',
          matchedByName: true,
          ref: 'role:13',
          matched: { name: 'TestRole', createdAt: '2026-03-03T10:00:00Z', members: 4 },
        },
        { kind: 'module', handle: 'crm/invoice', name: 'Invoice', action: 'create' },
      ],
    })

  beforeEach(() => {
    upload.raw = vi.fn().mockResolvedValue(session)
    api = {
      baseURL: 'http://api',
      accessTokenFn: () => 'tok',
      bundleImportUploadEndpoint: () => '/import/',
      bundleImportPlan: vi.fn().mockImplementation(() => Promise.resolve(matchedPlan())),
      bundleImportApply: vi.fn().mockResolvedValue({ items: [], installed: [] }),
      bundleImportDiscard: vi.fn().mockResolvedValue({}),
    }
  })

  it('asks for each one in place of its pill and holds the import until all are answered', async () => {
    const w = mountDialog()
    await choose(w)

    const rows = w.findAll('[data-part="item"]')
    const matchedRows = rows.filter(r => r.find('[data-test-id^="import-name-match-"]').exists())
    expect(matchedRows).toHaveLength(3)
    for (const r of matchedRows) {
      expect(r.find('[data-tone]').exists()).toBe(false)
      expect(r.findAll('[aria-checked="true"]')).toHaveLength(0)
    }
    expect(
      rows
        .find(r => r.text().includes('Invoice'))
        .find('[data-tone]')
        .exists(),
    ).toBe(true)

    expect(w.get('[data-test-id="import-name-matches"]').text()).toContain('"count":3')
    expect(w.get('[data-test-id="import-name-match-pending"]').text()).toContain('"count":3')
    expect(applyButton(w).attributes('disabled')).toBeDefined()

    await w
      .get('[data-test-id="import-name-match-namespace"] [data-choice="update"]')
      .trigger('click')
    await w.get('[data-test-id="import-name-match-module"] [data-choice="skip"]').trigger('click')
    await flushPromises()
    expect(api.bundleImportPlan).toHaveBeenLastCalledWith(
      expect.objectContaining({ nameMatches: ['namespace:11=update', 'module:12=skip'] }),
    )
    expect(w.get('[data-test-id="import-name-match-pending"]').text()).toContain('"count":1')
    expect(applyButton(w).attributes('disabled')).toBeDefined()

    await w.get('[data-test-id="import-name-match-role"] [data-choice="update"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test-id="import-name-matches"]').exists()).toBe(false)
    expect(w.find('[data-test-id="import-name-match-pending"]').exists()).toBe(false)
    expect(applyButton(w).attributes('disabled')).toBeUndefined()

    await applyButton(w).trigger('click')
    await flushPromises()
    expect(api.bundleImportApply).toHaveBeenCalledWith(
      expect.objectContaining({
        nameMatches: ['namespace:11=update', 'module:12=skip', 'role:13=update'],
      }),
    )
  })

  it('says what each one was matched to here', async () => {
    const w = mountDialog()
    await choose(w)
    const matchedRows = w
      .findAll('[data-part="item"]')
      .filter(r => r.find('[data-test-id^="import-name-match-"]').exists())
    expect(matchedRows).toHaveLength(3)
    for (const r of matchedRows) expect(r.find('[data-part="handle"]').exists()).toBe(false)
    const notes = w.findAll('[data-part="note"]').map(n => n.text())
    expect(notes[0]).toContain('general.transfer.import.nameMatch.matched')
    expect(notes[0]).toContain('"name":"Validation"')
    expect(notes).toContainEqual(expect.stringContaining('nameMatch.matchedIn'))
    expect(notes).toContainEqual(expect.stringContaining('"namespace":"Validation"'))
    expect(notes).toContainEqual(expect.stringContaining('nameMatch.matchedRole'))
    expect(notes).toContainEqual(expect.stringContaining('"count":4'))
  })
})

describe('import wording', () => {
  it('says a copy is made of workflows and TAQs, and everything else is updated', async () => {
    const { readFileSync } = await import('node:fs')
    const { dirname, join } = await import('node:path')
    const { fileURLToPath } = await import('node:url')
    const yaml = (await import('js-yaml')).default
    const general = yaml.load(
      readFileSync(
        join(
          dirname(fileURLToPath(import.meta.url)),
          '../../../../../../locale/en/human-webapp/general.yaml',
        ),
        'utf8',
      ),
    )
    const hint = general.transfer.import.onExisting.copyHint
    expect(hint).toMatch(/workflow/i)
    expect(hint).toMatch(/TAQ/)
    expect(hint).toMatch(/everything else is updated/)
    expect(general.transfer.import.builtinRole).toMatch(/built in/i)
  })
})
