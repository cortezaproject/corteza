import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import CEditorToolbar from './CEditorToolbar.vue'

function mountToolbar(props: Record<string, unknown>, slots: Record<string, string> = {}) {
  return mount(CEditorToolbar, { props, slots, global: { plugins: [PrimeVue] } })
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

  it('falls back to the resource kind icon without a tile', () => {
    const toolbar = mountToolbar({ title: 'Support agents', resource: 'system:role' })
    expect(toolbar.find('[data-page-part="icon"]').exists()).toBe(true)
  })

  it('puts the status top right and the actions in a band beneath, end group on the right', () => {
    const toolbar = mountToolbar(
      { title: 'Test' },
      {
        status: '<span data-test="state">Active</span>',
        default: '<button data-test="act">Set password</button>',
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
})
