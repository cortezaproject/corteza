import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import InstallPackageDialog from './InstallPackageDialog.vue'

const t = (k, p = {}) => `${k}${Object.keys(p).length ? ' ' + JSON.stringify(p) : ''}`
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t, te: () => true }) }))

const Button = {
  props: ['label', 'disabled', 'loading'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const CDialog = {
  props: ['visible', 'title'],
  template:
    '<div v-if="visible" v-bind="$attrs"><h2 data-part="title">{{ title }}</h2><slot /><footer><slot name="footer" /></footer></div>',
}
// The drop zone hands the test's files straight to `select`.
const CFileDropZone = {
  props: ['error', 'uploading'],
  emits: ['select'],
  template: '<div v-bind="$attrs"><p v-if="error" data-part="error">{{ error }}</p></div>',
}
const CInputSelect = {
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template:
    '<select v-bind="$attrs" :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"><option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option></select>',
}
const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input v-bind="$attrs" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}
const CFormGroup = { props: ['label'], template: '<label>{{ label }}<slot /></label>' }
const slotted = { template: '<span v-bind="$attrs"><slot /></span>' }
const CTypeChip = {
  props: ['label', 'resource'],
  template: '<span v-bind="$attrs">{{ label }}</span>',
}

const pkg = { format: 'human-project-package', version: 1, name: 'Helpdesk' }
const fileOf = obj => ({ text: () => Promise.resolve(JSON.stringify(obj)) })

const checked = (requires = {}) => ({
  name: 'Helpdesk',
  source: { handle: 'helpdesk', revision: 0 },
  counts: { modules: 3, pages: 0, agents: 1 },
  requires: {
    llmProviders: [],
    connectors: [],
    users: [],
    connections: [],
    authClients: [],
    ...requires,
  },
})

let api

const mountDialog = (props = {}) =>
  mount(InstallPackageDialog, {
    props: { visible: false, ...props },
    global: {
      provide: { $SystemAPI: api },
      components: { Button, InputText, CFormGroup },
      stubs: {
        CDialog,
        CFileDropZone,
        CInputSelect,
        CTypeChip,
        CPill: slotted,
        CNotice: slotted,
        CFieldMessage: slotted,
      },
    },
  })

// Opens the dialog and drops a file on it.
const choose = async (w, file) => {
  await w.setProps({ visible: true })
  w.findComponent(CFileDropZone).vm.$emit('select', [file])
  await flushPromises()
}

const submit = w => w.get('[data-test-id="package-install-submit"]')

describe('InstallPackageDialog', () => {
  beforeEach(() => {
    api = {
      projectCheckPackage: vi.fn().mockResolvedValue(checked()),
      projectInstallPackage: vi.fn().mockResolvedValue({ project: { projectID: '99' } }),
      llmProviderList: vi.fn().mockResolvedValue({
        set: [
          { llmProviderID: '5', name: 'Claude', status: 'active' },
          { llmProviderID: '6', name: 'Guard', status: 'active', isGuard: true },
          { llmProviderID: '7', name: 'Gone', status: 'active', deletedAt: '2026-01-01' },
        ],
      }),
    }
  })

  it('refuses a file that is not a project package and stays on the file step', async () => {
    const w = mountDialog()
    await choose(w, fileOf({ workflows: [] }))

    expect(w.get('[data-part="error"]').text()).toBe('project.console.packages.install.notPackage')
    expect(w.find('[data-test-id="package-install-upload"]').exists()).toBe(true)
    expect(w.find('[data-test-id="package-install-review"]').exists()).toBe(false)
    expect(api.projectCheckPackage).not.toHaveBeenCalled()
  })

  it('refuses a file that is not JSON at all', async () => {
    const w = mountDialog()
    await choose(w, { text: () => Promise.resolve('not json') })

    expect(w.get('[data-part="error"]').text()).toBe('project.console.packages.install.notPackage')
    expect(api.projectCheckPackage).not.toHaveBeenCalled()
  })

  it('shows what the server says when the check fails', async () => {
    api.projectCheckPackage.mockRejectedValue(new Error('package version 9 is not supported'))
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    expect(w.get('[data-part="error"]').text()).toBe('package version 9 is not supported')
    expect(w.find('[data-test-id="package-install-review"]').exists()).toBe(false)
  })

  it('checks a package and reviews it with a chip for each kind it holds', async () => {
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    expect(api.projectCheckPackage).toHaveBeenCalledWith({ pkg })
    expect(w.get('[data-part="title"]').text()).toBe(
      'project.console.packages.install.titleNamed {"name":"Helpdesk"}',
    )
    const chips = w.findAll('[data-test-id^="package-install-count-"]')
    expect(chips.map(c => c.attributes('data-test-id'))).toEqual([
      'package-install-count-modules',
      'package-install-count-agents',
    ])
    expect(chips[0].text()).toBe('project.console.packages.kinds.modules {"count":3}')
    expect(w.get('[data-test-id="package-install-name"]').element.value).toBe('Helpdesk')
    expect(submit(w).attributes('disabled')).toBeUndefined()
  })

  it('holds Install until a provider is chosen for one this instance lacks', async () => {
    api.projectCheckPackage.mockResolvedValue(
      checked({
        llmProviders: [
          { ref: '41', handle: 'openai-main', name: 'OpenAI', resolvedID: '0' },
          { ref: '42', handle: 'claude', name: 'Claude', resolvedID: '5' },
        ],
      }),
    )
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    expect(w.find('[data-test-id="package-install-provider-42"]').exists()).toBe(false)
    const select = w.get('[data-test-id="package-install-provider-41"]')
    expect(select.findAll('option').map(o => o.text())).toEqual(['Claude'])
    expect(submit(w).attributes('disabled')).toBeDefined()

    await select.setValue('5')
    expect(submit(w).attributes('disabled')).toBeUndefined()

    await submit(w).trigger('click')
    await flushPromises()
    expect(api.projectInstallPackage).toHaveBeenCalledWith({
      pkg,
      projectID: undefined,
      name: 'Helpdesk',
      llmProviders: { 41: '5' },
    })
  })

  it('holds Install while a connector the package needs is missing', async () => {
    api.projectCheckPackage.mockResolvedValue(
      checked({
        connectors: [
          { ref: '8', handle: 'jira', name: 'Jira', resolvedID: '0' },
          { ref: '9', handle: 'slack', name: 'Slack', resolvedID: '12' },
        ],
      }),
    )
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    const row = w.get('[data-test-id="package-install-connector-8"]')
    expect(row.text()).toContain('pills.neededFirst')
    expect(w.find('[data-test-id="package-install-connector-9"]').exists()).toBe(false)
    expect(submit(w).attributes('disabled')).toBeDefined()
  })

  it('lists credentials to set and people stood in for after the install', async () => {
    api.projectCheckPackage.mockResolvedValue(
      checked({
        connections: [{ name: 'CRM', credentials: ['apiKey', 'secret'] }],
        users: [{ ref: '3', email: 'ana@example.com', handle: 'ana' }],
        authClients: ['The auth client "portal" arrives without its secret'],
      }),
    )
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    expect(w.get('[data-test-id="package-install-connection-0"]').text()).toContain(
      '"credentials":"apiKey, secret"',
    )
    expect(w.get('[data-test-id="package-install-user-3"]').text()).toContain('ana@example.com')
    expect(w.get('[data-test-id="package-install-auth-client"]').text()).toContain('portal')
    expect(submit(w).attributes('disabled')).toBeUndefined()
  })

  it('installs as the next version of a chosen project, with no name to give', async () => {
    const w = mountDialog({ projects: [{ projectID: '20', meta: { short: 'Desk' } }] })
    await choose(w, fileOf(pkg))

    const target = w.get('[data-test-id="package-install-target"]')
    expect(target.findAll('option').map(o => o.text())).toEqual([
      'project.console.packages.install.targetOwn',
      'project.console.packages.install.targetNext {"name":"Desk"}',
    ])
    // The select opens on a real option, not on an empty value it cannot show
    expect(target.element.value).toBe('own')
    await target.setValue('20')
    expect(w.find('[data-test-id="package-install-name"]').exists()).toBe(false)

    await submit(w).trigger('click')
    await flushPromises()
    expect(api.projectInstallPackage).toHaveBeenCalledWith(
      expect.objectContaining({ projectID: '20' }),
    )
  })

  it('shows a refused install in the dialog and keeps it open', async () => {
    api.projectInstallPackage.mockRejectedValue(new Error('a draft revision already exists'))
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    await submit(w).trigger('click')
    await flushPromises()
    expect(w.get('[data-test-id="package-install-error"]').text()).toBe(
      'a draft revision already exists',
    )
    expect(w.emitted('installed')).toBeUndefined()
    expect(w.emitted('update:visible')).toBeUndefined()
  })

  it('emits the installed project and closes', async () => {
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    await submit(w).trigger('click')
    await flushPromises()
    expect(w.emitted('installed')).toEqual([[{ projectID: '99' }, []]])
    expect(w.emitted('update:visible')).toEqual([[false]])
  })

  it('names what arrived without its file', async () => {
    api.projectInstallPackage.mockResolvedValue({
      project: { projectID: '99' },
      filesNotCarried: ['Refund policy'],
      pageFilesNotCarried: ['page "Downloads", file "price-list.pdf"'],
    })
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    await submit(w).trigger('click')
    await flushPromises()
    expect(w.emitted('installed')[0][1]).toEqual([
      'project.console.packages.install.sourceWithoutFile {"source":"Refund policy"}',
      'project.console.packages.install.pageWithoutFile {"what":"page \\"Downloads\\", file \\"price-list.pdf\\""}',
    ])
  })

  it('sends a bundle to the server as an upload, for the check and for the install', async () => {
    const bundle = { name: 'helpdesk-v1.zip', type: 'application/zip' }
    const fetched = vi
      .fn()
      .mockResolvedValueOnce({ ok: true, json: () => Promise.resolve({ response: checked() }) })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ response: { project: { projectID: '77' } } }),
      })
    vi.stubGlobal('fetch', fetched)
    Object.assign(api, {
      baseURL: 'http://api/system',
      accessTokenFn: () => 'tok',
      projectCheckPackageBundleEndpoint: () => '/projects/package/bundle/check',
      projectInstallPackageBundleEndpoint: () => '/projects/package/bundle/install',
    })

    const w = mountDialog()
    await choose(w, bundle)
    expect(w.find('[data-test-id="package-install-review"]').exists()).toBe(true)
    expect(api.projectCheckPackage).not.toHaveBeenCalled()

    await submit(w).trigger('click')
    await flushPromises()
    expect(api.projectInstallPackage).not.toHaveBeenCalled()
    expect(fetched.mock.calls.map(c => c[0])).toEqual([
      'http://api/system/projects/package/bundle/check',
      'http://api/system/projects/package/bundle/install',
    ])
    const sent = fetched.mock.calls[1][1]
    expect(sent.headers.Authorization).toBe('Bearer tok')
    expect(sent.body.get('upload')).toBeTruthy()
    expect(sent.body.get('name')).toBe('Helpdesk')
    expect(sent.body.get('projectID')).toBeNull()
    expect(w.emitted('installed')).toEqual([[{ projectID: '77' }, []]])
    vi.unstubAllGlobals()
  })

  it('shows what the server says is wrong with a bundle', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: () =>
          Promise.resolve({ error: { message: 'the bundle does not match its manifest' } }),
      }),
    )
    Object.assign(api, {
      baseURL: 'http://api/system',
      projectCheckPackageBundleEndpoint: () => '/projects/package/bundle/check',
    })

    const w = mountDialog()
    await choose(w, { name: 'broken.zip' })
    expect(w.get('[data-part="error"]').text()).toBe('the bundle does not match its manifest')
    expect(w.find('[data-test-id="package-install-review"]').exists()).toBe(false)
    vi.unstubAllGlobals()
  })

  it('goes back to the file step, and starts over each time it opens', async () => {
    const w = mountDialog()
    await choose(w, fileOf(pkg))

    await w.get('[data-test-id="package-install-back"]').trigger('click')
    expect(w.find('[data-test-id="package-install-upload"]').exists()).toBe(true)

    await choose(w, fileOf(pkg))
    expect(w.find('[data-test-id="package-install-review"]').exists()).toBe(true)
    await w.setProps({ visible: false })
    await w.setProps({ visible: true })
    expect(w.find('[data-test-id="package-install-upload"]').exists()).toBe(true)
  })
})
