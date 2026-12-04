import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import { createI18n } from 'vue-i18n'
import CEditorToolbar from './CEditorToolbar.vue'
import { PermissionsKey } from '../../composables/usePermissions'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      general: {
        label: {
          back: 'Back',
          savedAt: 'Saved {time}',
          actions: 'Actions',
          permissions: 'Permissions',
          delete: 'Delete',
          cancel: 'Cancel',
        },
        export: 'Export',
      },
    },
  },
})

function mountToolbar(
  props: Record<string, unknown>,
  slots: Record<string, string> = {},
  router = { push: vi.fn() },
) {
  return mount(CEditorToolbar, {
    props,
    slots,
    global: {
      plugins: [PrimeVue, ConfirmationService, i18n],
      config: { globalProperties: { $router: router } },
    },
  })
}

describe('CEditorToolbar', () => {
  it('names the resource with its tile, title and the line under it', () => {
    const toolbar = mountToolbar(
      { title: 'Test', description: 'test@example.com' },
      { tile: '<span data-test="avatar">T</span>' },
    )
    expect(toolbar.find('[data-page-part="title"]').text()).toBe('Test')
    expect(toolbar.find('[data-page-part="description"]').text()).toBe('test@example.com')
    expect(toolbar.find('[data-test="avatar"]').exists()).toBe(true)
  })

  it('draws the description as one Markdown line', () => {
    const toolbar = mountToolbar({ title: 'Role', description: 'Grants **all** access' })
    const line = toolbar.find('[data-page-part="description"]')
    expect(line.text()).toBe('Grants all access')
    expect(line.find('strong').text()).toBe('all')
  })

  it('draws no tile for an item that has no icon of its own', () => {
    const toolbar = mountToolbar({ title: 'Support agents', resource: 'system:role' })
    expect(toolbar.find('[data-page-part="icon"]').exists()).toBe(false)
  })

  it("draws the item's own icon on its kind's colour", () => {
    const toolbar = mountToolbar({
      title: 'Support agents',
      resource: 'system:role',
      icon: 'pi pi-star',
    })
    expect(toolbar.find('[data-page-part="icon"] .pi-star').exists()).toBe(true)
  })

  it('puts more than two actions in a band beneath, end group on the right', () => {
    const toolbar = mountToolbar(
      { title: 'Test' },
      {
        status: '<span data-test="state">Active</span>',
        default:
          '<button data-test="act">Set password</button><button data-test="act2">Impersonate</button>',
        end: '<button data-test="end">Suspend</button>',
      },
    )
    const head = toolbar.find('[data-page-part="actions"]')
    expect(head.find('[data-test="state"]').exists()).toBe(true)
    expect(head.find('[data-test="end"]').exists()).toBe(false)
    const band = toolbar.find('[data-toolbar-part="band"]')
    expect(band.find('[data-toolbar-part="start"] [data-test="act"]').exists()).toBe(true)
    expect(band.find('[data-toolbar-part="end"] [data-test="end"]').exists()).toBe(true)
  })

  it('keeps two actions in the top row, before Save, with no band', () => {
    const toolbar = mountToolbar(
      { title: 'Internal CRM API' },
      {
        default: '<button data-test="enable">Enable</button>',
        end: '<button data-test="archive">Archive</button>',
        save: '<button data-test="save">Save</button>',
      },
    )
    expect(toolbar.find('[data-toolbar-part="band"]').exists()).toBe(false)
    const order = toolbar
      .find('[data-page-part="actions"]')
      .findAll('[data-test]')
      .map(n => n.attributes('data-test'))
    expect(order).toEqual(['enable', 'archive', 'save'])
  })

  it('puts the buttons of Corredor scripts in a band', () => {
    const toolbar = mount(CEditorToolbar, {
      props: { title: 'Role', scripts: { resourceType: 'system:role', uiPage: 'role/editor' } },
      slots: { end: '<button data-test="archive">Archive</button>' },
      global: {
        plugins: [PrimeVue, ConfirmationService, i18n],
        provide: { $UIHooks: { Find: () => [{ script: 's', label: 'Greet role' }] } },
      },
    })
    const band = toolbar.find('[data-toolbar-part="band"]')
    expect(band.find('[data-toolbar-part="start"]').text()).toContain('Greet role')
    expect(band.find('[data-toolbar-part="end"] [data-test="archive"]').exists()).toBe(true)
  })

  it('draws no band when nothing is on the left and lifts the end group into the title row', () => {
    const toolbar = mountToolbar(
      { title: 'Onboard new hire' },
      {
        default: '<button v-if="false">Hidden</button>',
        end: '<button data-test="lock">Permissions</button>',
      },
    )
    expect(toolbar.find('[data-toolbar-part="band"]').exists()).toBe(false)
    expect(
      toolbar
        .find('[data-page-part="actions"] [data-toolbar-part="end"] [data-test="lock"]')
        .exists(),
    ).toBe(true)
  })

  it('holds the title row alone when there is nothing to act on', () => {
    const toolbar = mountToolbar(
      { title: 'New user', resource: 'system:user' },
      { end: '<button v-if="false">Permissions</button>' },
    )
    expect(toolbar.find('[data-page-part="actions"]').exists()).toBe(false)
    expect(toolbar.find('[data-page-part="toolbar"]').exists()).toBe(false)
  })

  it('draws an arrow back to backTo only when given one', async () => {
    const router = { push: vi.fn() }
    const toolbar = mountToolbar({ title: 'Test', backTo: { name: 'system.users' } }, {}, router)
    const back = toolbar.find('[data-test-id="editor-back"]')
    expect(back.attributes('aria-label')).toBe('Back')
    await back.trigger('click')
    expect(router.push).toHaveBeenCalledWith({ name: 'system.users' })
    expect(toolbar.emitted('back')).toHaveLength(1)
    expect(mountToolbar({ title: 'Test' }).find('[data-test-id="editor-back"]').exists()).toBe(
      false,
    )
  })

  it('puts an end group without a band between the status and Save', () => {
    const toolbar = mountToolbar(
      { title: 'Snippet' },
      {
        status: '<span data-test="state">Enabled</span>',
        save: '<button data-test="save">Save</button>',
        end: '<button data-test="end">Delete</button>',
      },
    )
    const head = toolbar.find('[data-page-part="actions"]')
    const order = head.findAll('[data-test]').map(n => n.attributes('data-test'))
    expect(order).toEqual(['state', 'end', 'save'])
  })

  it('shows when it was last saved, but not while there are changes', async () => {
    const savedAt = new Date(2026, 11, 4, 14, 32)
    const toolbar = mountToolbar({ title: 'Test', savedAt })
    expect(toolbar.find('[data-toolbar-part="saved"]').text()).toMatch(/^Saved .*32/)
    await toolbar.setProps({ dirty: true })
    expect(toolbar.find('[data-toolbar-part="saved"]').exists()).toBe(false)
    expect(mountToolbar({ title: 'Test' }).find('[data-toolbar-part="saved"]').exists()).toBe(false)
  })

  it("puts the item's ⋮ after Save, and none without actions", () => {
    const toolbar = mountToolbar(
      { title: 'Test', menu: [{ key: 'suspend', label: 'Suspend' }] },
      { save: '<button data-test="save">Save</button>' },
    )
    const head = toolbar.find('[data-page-part="actions"]')
    const parts = head.findAll('[data-test], [data-test-id="editor-menu"]')
    expect(parts.map(n => n.attributes('data-test') || n.attributes('data-test-id'))).toEqual([
      'save',
      'editor-menu',
    ])
    expect(toolbar.find('[data-test-id="editor-menu"]').attributes('aria-label')).toBe('Actions')
    expect(
      mountToolbar({ title: 'Test', menu: [] }).find('[data-test-id="editor-menu"]').exists(),
    ).toBe(false)
  })

  it('holds Save as copy, export, permissions and, last, delete in the ⋮', async () => {
    const open = vi.fn()
    const toolbar = mount(CEditorToolbar, {
      props: {
        title: 'Accounts',
        copy: { label: 'Save as copy' },
        exportable: true,
        permissions: { resource: 'corteza::compose:module/1', title: 'Accounts' },
        remove: { label: 'Delete module', message: 'Sure?' },
      },
      global: {
        plugins: [PrimeVue, ConfirmationService, i18n],
        provide: { [PermissionsKey as symbol]: { open } },
      },
      attachTo: document.body,
    })
    await toolbar.find('[data-test-id="editor-menu"]').trigger('click')
    const keys = [...document.querySelectorAll('[data-test-id^="editor-menu-"]')].map(n =>
      n.getAttribute('data-test-id'),
    )
    expect(keys).toEqual([
      'editor-menu-copy',
      'editor-menu-export',
      'editor-menu-permissions',
      'editor-menu-delete',
    ])
    ;(document.querySelector('[data-test-id="editor-menu-copy"]') as HTMLElement).click()
    expect(toolbar.emitted('copy')).toHaveLength(1)
    ;(document.querySelector('[data-test-id="editor-menu-permissions"]') as HTMLElement).click()
    expect(open).toHaveBeenCalledWith({ resource: 'corteza::compose:module/1', title: 'Accounts' })
    toolbar.unmount()
  })
})
