import { createTestPinia } from '@planetcrust/human-test-utils'
import { PermissionsKey, useRBACStore } from '@planetcrust/human-vue'
import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { createI18n } from 'vue-i18n'
import { useItemMenu } from './useItemMenu'

// A confirm accepts at once, so Delete reaches its call.
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: o => o.accept() }) }))

const setup = ({ grants = true } = {}) => {
  const open = vi.fn()
  const errors = vi.fn()
  const pinia = createTestPinia()
  vi.spyOn(useRBACStore(pinia), 'can').mockImplementation((_, op) => op === 'grant' && grants)
  let api
  mount(
    {
      setup() {
        api = useItemMenu()
        return () => null
      },
    },
    {
      global: {
        plugins: [
          pinia,
          createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false }),
          [PrimeVue, { unstyled: true }],
          ConfirmationService,
        ],
        provide: {
          [PermissionsKey]: { open },
          $toast: { toastErrorHandler: () => errors },
        },
      },
    },
  )
  return { api, open, errors }
}

const keys = items => items.map(i => i.key)
const run = async (items, key) => {
  items.find(i => i.key === key).command()
  await flushPromises()
}

describe('useItemMenu', () => {
  const item = { id: '7', name: 'Retention policy', canDelete: true }

  it('ends a register menu with Permissions on the item and Delete', async () => {
    const { api, open } = setup()
    const remove = vi.fn(async () => {})
    const menuOf = api.registerMenu({
      type: 'corteza::system:project-policy',
      nameOf: i => i.name,
      editable: ref(true),
      remove,
      actions: () => [{ key: 'publish', label: 'Publish' }],
    })
    const items = menuOf(item)
    expect(keys(items)).toEqual(['publish', 'permissions', 'delete'])
    expect(items.at(-1).danger).toBe(true)
    await run(items, 'permissions')
    expect(open).toHaveBeenCalledWith({
      resource: 'corteza::system:project-policy/7',
      title: 'Retention policy',
      target: 'Retention policy',
    })
    await run(items, 'delete')
    expect(remove).toHaveBeenCalledWith(item)
  })

  it('leaves Delete off a read-only version or an item it may not delete', () => {
    const { api } = setup()
    const base = { type: 't', nameOf: i => i.name, remove: () => {} }
    expect(keys(api.registerMenu({ ...base, editable: false })(item))).toEqual(['permissions'])
    expect(
      keys(api.registerMenu({ ...base, editable: true, canDelete: () => false })(item)),
    ).toEqual(['permissions'])
    expect(
      keys(api.registerMenu({ ...base, editable: true })({ ...item, canDelete: false })),
    ).toEqual(['permissions'])
  })

  it('leaves Permissions off for whoever may not grant, or by the item’s own flag', () => {
    const { api } = setup({ grants: false })
    const base = { type: 't', nameOf: i => i.name, editable: true, remove: () => {} }
    expect(keys(api.registerMenu(base)(item))).toEqual(['delete'])
    expect(keys(api.registerMenu({ ...base, canGrant: () => true })(item))).toEqual([
      'permissions',
      'delete',
    ])
  })

  it('deletes a useRecords item through its destroy', async () => {
    const { api } = setup()
    const records = { destroy: vi.fn(async () => {}) }
    const items = api.recordsMenu(records, { type: 't', nameOf: i => i.name, editable: true })(item)
    await run(items, 'delete')
    expect(records.destroy).toHaveBeenCalledWith('7')
  })

  it('reports a failed delete', async () => {
    const { api, errors } = setup()
    const items = api.registerMenu({
      type: 't',
      nameOf: i => i.name,
      editable: true,
      remove: async () => {
        throw new Error('refused')
      },
    })(item)
    await run(items, 'delete')
    expect(errors).toHaveBeenCalled()
  })
  it('hands Delete to a register’s own confirming delete', async () => {
    const { api } = setup()
    const onDelete = vi.fn()
    const items = api.registerMenu({ type: 't', nameOf: i => i.name, editable: true, onDelete })(
      item,
    )
    await run(items, 'delete')
    expect(onDelete).toHaveBeenCalledWith(item)
  })
})
