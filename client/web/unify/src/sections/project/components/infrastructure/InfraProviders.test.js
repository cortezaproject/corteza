import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import CChoiceCard from '@planetcrust/human-vue/src/components/input/CChoiceCard.vue'
import CFormGroup from '@planetcrust/human-vue/src/components/input/CFormGroup.vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import InfraProviders from './InfraProviders.vue'
import { auth, rolesWith } from '../connections/fixtures'

const CheckboxStub = {
  props: ['modelValue', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}

const InputTextStub = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const ToggleStub = {
  props: ['modelValue', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}

const EDIT_SETUP = { setup: ['read', 'edit'] }

describe('InfraProviders', () => {
  let api, stored

  const mountInfra = (props = {}) =>
    mountWithContext(
      InfraProviders,
      { systemAPI: api, auth },
      {
        props: {
          project: { projectID: '11', rootProjectID: '10', status: 'draft' },
          editable: true,
          ...props,
        },
        global: {
          components: { CChoiceCard, CFormGroup },
          stubs: {
            Checkbox: CheckboxStub,
            ToggleSwitch: ToggleStub,
            InputText: InputTextStub,
            ProgressSpinner: true,
            CDialog: {
              name: 'CDialog',
              props: ['visible'],
              template: '<div v-if="visible" data-test-id="ip-new-dialog"><slot /></div>',
            },
          },
          directives: { tooltip: {} },
        },
      },
    )

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(EDIT_SETUP) })
    api.userList = vi.fn().mockResolvedValue({ set: [] })
    stored = {
      entries: [{ id: 'a', name: 'Hetzner — Helsinki', production: true }],
      backup: false,
      backupAt: [],
    }
    api.projectGetInfrastructure = vi.fn(async () => stored)
    api.projectSetInfrastructure = vi.fn(async ({ entries, backup, backupAt }) => {
      stored = {
        entries: entries.map((e, i) => ({ ...e, id: e.id || `new${i}` })),
        backup,
        backupAt,
      }
      return stored
    })
  })

  it('lists the declared entries and counts production', async () => {
    const w = mountInfra()
    await flushPromises()

    expect(api.projectGetInfrastructure).toHaveBeenCalledWith({ projectID: '11' })
    expect(w.findAll('[data-test-id="ip-name"]').map(n => n.text())).toEqual(['Hetzner — Helsinki'])
    expect(w.vm.$.setupState.production).toBe(1)
  })

  // New infrastructure provider sits in the pane header and asks for the
  // name in a dialog, which closes once the entry is added.
  it('adds an entry from the header, running production, and closes the dialog', async () => {
    const w = mountInfra()
    await flushPromises()

    expect(w.find('[data-test-id="ip-entries"] form').exists()).toBe(false)
    expect(w.find('[data-test-id="ip-toolbar"] [data-test-id="ip-new"]').exists()).toBe(true)
    await w.find('[data-test-id="ip-new"]').trigger('click')
    await w.find('[data-test-id="ip-add-input"]').setValue('OVHcloud — Roubaix')
    await w.find('[data-test-id="ip-new-dialog"] form').trigger('submit')
    await flushPromises()

    expect(api.projectSetInfrastructure).toHaveBeenCalledWith({
      projectID: '11',
      entries: [
        {
          id: 'a',
          name: 'Hetzner — Helsinki',
          production: true,
          selfHosted: false,
          failover: '',
        },
        {
          id: '',
          name: 'OVHcloud — Roubaix',
          production: true,
          selfHosted: false,
          failover: '',
        },
      ],
      backup: false,
      backupAt: [],
    })
    expect(w.findAll('[data-test-id="ip-name"]')).toHaveLength(2)
    expect(w.find('[data-test-id="ip-new-dialog"]').exists()).toBe(false)
  })

  it('declares an entry self-hosted, and its failover when the field is left', async () => {
    const w = mountInfra()
    await flushPromises()
    expect(w.find('[data-test-id="ip-no-failover-a"]').exists()).toBe(true)

    await w.find('[data-test-id="ip-hosting-self"]').trigger('click')
    await flushPromises()
    expect(api.projectSetInfrastructure).toHaveBeenLastCalledWith(
      expect.objectContaining({ entries: [expect.objectContaining({ selfHosted: true })] }),
    )

    const field = w.find('[data-test-id="ip-failover-a"]')
    await field.setValue('  Falkenstein ')
    await field.trigger('blur')
    await flushPromises()
    expect(api.projectSetInfrastructure).toHaveBeenLastCalledWith(
      expect.objectContaining({
        entries: [expect.objectContaining({ selfHosted: true, failover: 'Falkenstein' })],
      }),
    )
    expect(w.find('[data-test-id="ip-no-failover-a"]').exists()).toBe(false)

    const calls = api.projectSetInfrastructure.mock.calls.length
    await field.trigger('blur')
    await flushPromises()
    expect(api.projectSetInfrastructure).toHaveBeenCalledTimes(calls)
  })

  it('a backups-only entry is not flagged for its missing failover', async () => {
    stored.entries[0].production = false
    const w = mountInfra()
    await flushPromises()
    expect(w.find('[data-test-id="ip-no-failover-a"]').exists()).toBe(false)
  })

  it('a published version reads how each entry is hosted and fails over', async () => {
    stored.entries[0] = { ...stored.entries[0], selfHosted: true, failover: 'Falkenstein' }
    const w = mountInfra({ editable: false })
    await flushPromises()
    expect(w.find('[data-test-id="ip-failover-a"]').exists()).toBe(false)
    expect(w.find('[data-test-id="ip-continuity-a"]').text()).toContain('continuity')
    expect(w.vm.$.setupState.continuityLine(stored.entries[0])).toBe(
      'project.console.infraProviders.continuity',
    )
  })

  it('a name already entered cannot be added again', async () => {
    const w = mountInfra()
    await flushPromises()

    await w.find('[data-test-id="ip-new"]').trigger('click')
    await w.find('[data-test-id="ip-add-input"]').setValue('hetzner — helsinki')
    expect(w.find('[data-test-id="ip-add"]').attributes('disabled')).toBeDefined()
    await w.find('[data-test-id="ip-new-dialog"] form').trigger('submit')
    expect(api.projectSetInfrastructure).not.toHaveBeenCalled()
  })

  it('turning backup on asks where, and warns when every location runs production', async () => {
    const w = mountInfra()
    await flushPromises()

    expect(w.find('[data-test-id="ip-backup-at-a"]').exists()).toBe(false)
    await w.find('[data-test-id="ip-backup-toggle"] input').setValue(true)
    await flushPromises()
    expect(w.find('[data-test-id="ip-backup-note"]').text()).toBe(
      'project.console.infraProviders.backupNote.none',
    )

    await w.find('[data-test-id="ip-backup-at-a"] input').setValue(true)
    await flushPromises()
    expect(api.projectSetInfrastructure).toHaveBeenLastCalledWith(
      expect.objectContaining({ backup: true, backupAt: ['a'] }),
    )
    expect(w.find('[data-test-id="ip-backup-note"]').text()).toBe(
      'project.console.infraProviders.backupNote.allProduction',
    )
  })

  it('is read-only without Edit on Setup › Infrastructure Providers', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({
      set: rolesWith({ setup: ['read', 'edit'], 'setup.infraProviders': ['read'] }),
    })
    const w = mountInfra()
    await flushPromises()

    expect(w.find('[data-test-id="ip-read-only"]').exists()).toBe(true)
    expect(w.find('[data-test-id="ip-new"]').exists()).toBe(false)
    expect(w.find('[data-test-id="ip-remove-a"]').exists()).toBe(false)
  })

  it('is read-only on a version that is not a draft, leaving the notice to the lock band', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(EDIT_SETUP) })
    const w = mountInfra({ editable: false })
    await flushPromises()

    expect(w.find('[data-test-id="ip-read-only"]').exists()).toBe(false)
    expect(w.find('[data-test-id="ip-new"]').exists()).toBe(false)
    expect(w.find('[data-test-id="ip-remove-a"]').exists()).toBe(false)
  })
})
