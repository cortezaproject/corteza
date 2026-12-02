import { mount } from '@vue/test-utils'
import { computed } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import PanelHeader from './PanelHeader.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k, locale: { value: 'en' } }) }))

const Button = {
  emits: ['click'],
  props: ['disabled'],
  template: '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)" />',
}

const SECTION = { label: 'Policies', icon: 'pi pi-book', hue: 'blue' }

const mountHeader = (props, section = SECTION) =>
  mount(PanelHeader, {
    props: { title: 'Data protection policy', backLabel: 'All policies', ...props },
    global: {
      components: { Button },
      directives: { tooltip: {} },
      provide: {
        projectPaneSection: computed(() => section),
      },
      mocks: { $t: k => k },
    },
  })

describe('PanelHeader', () => {
  it('names the item, with what it adds under it and not the section', () => {
    const w = mountHeader({ subtitle: 'How personal data is handled' })
    expect(w.find('[data-test-id="panel-title"]').text()).toBe('Data protection policy')
    expect(w.find('[data-test-id="panel-subtitle"]').text()).toBe('How personal data is handled')
  })

  // Below sm the pane below holds the description, and what sits on the right
  // stays right-aligned when it wraps under the title.
  it('drops the description and keeps the actions right-aligned below sm', () => {
    const w = mountHeader({ subtitle: 'How personal data is handled' })
    expect(w.get('[data-test-id="panel-subtitle"]').classes()).toContain('max-sm:hidden')
    expect(w.get('[data-page-part="head"]').element.lastElementChild.className).toMatch(
      /\bms-auto\b.*\bjustify-end\b/,
    )
  })

  it('leaves the second line out when the item adds nothing', () => {
    expect(mountHeader({}).find('[data-test-id="panel-subtitle"]').exists()).toBe(false)
  })

  it("takes the section's tile when the item names no icon", () => {
    expect(mountHeader({}).find('i.pi-book').exists()).toBe(true)
    const own = mountHeader({ icon: 'pi pi-user', tint: 'emerald' })
    expect(own.find('i.pi-user').exists()).toBe(true)
    expect(own.find('i.pi-book').exists()).toBe(false)
  })

  // The band pins to the top of the scrolling pane body, and the tabs a
  // caller hands it pin under it rather than scrolling off with the item.
  it('pins the band and the tabs under it', () => {
    const w = mount(PanelHeader, {
      props: { title: 'Customer', backLabel: 'All modules' },
      slots: { tabs: '<div data-test-id="dl-tabs" role="tablist" />' },
      global: {
        components: { Button },
        directives: { tooltip: {} },
        provide: { projectPaneSection: computed(() => SECTION) },
        mocks: { $t: k => k },
      },
    })
    const head = w.get('[data-test-id="panel-head"]')
    expect(head.classes()).toEqual(expect.arrayContaining(['sticky', 'top-0']))
    const band = w.get('[data-test-id="panel-band"]')
    const parts = Array.from(band.element.children).map(c => c.getAttribute('data-page-part'))
    expect(parts).toEqual(['head', 'toolbar'])
    expect(band.find('[data-page-part="toolbar"] [data-test-id="dl-tabs"]').exists()).toBe(true)
  })

  // The card sits on the grey pane body, as the section's header card does.
  it('draws the header as a card on the grey pane body', () => {
    const w = mountHeader({})
    expect(w.get('[data-test-id="panel-head"]').classes()).toContain('bg-emphasis')
    expect(w.get('[data-test-id="panel-band"]').attributes('data-page-header')).toBeDefined()
  })

  it('goes back on the arrow', async () => {
    const w = mountHeader({})
    await w.find('[data-test-id="panel-back"]').trigger('click')
    expect(w.emitted('back')).toHaveLength(1)
  })

  it('offers Save while savable, on only with a change it may save', async () => {
    expect(mountHeader({ editable: true }).find('[data-test-id="panel-save"]').exists()).toBe(false)
    const clean = mountHeader({ editable: true, savable: true })
    expect(clean.find('[data-test-id="panel-save"]').attributes('disabled')).toBeDefined()
    const blocked = mountHeader({ editable: true, savable: true, dirty: true, canSave: false })
    expect(blocked.find('[data-test-id="panel-save"]').attributes('disabled')).toBeDefined()
    const w = mountHeader({ editable: true, savable: true, dirty: true })
    await w.find('[data-test-id="panel-save"]').trigger('click')
    expect(w.emitted('save')).toHaveLength(1)
  })

  it('says saved only while nothing has changed since', () => {
    const at = new Date()
    const saved = { editable: true, savable: true, status: 'saved', savedAt: at }
    expect(mountHeader(saved).find('[data-test-id="panel-status"]').exists()).toBe(true)
    expect(
      mountHeader({ ...saved, dirty: true })
        .find('[data-test-id="panel-status"]')
        .exists(),
    ).toBe(false)
  })

  it('retries through Save when it holds Save, and asks its caller otherwise', async () => {
    const failed = { editable: true, status: 'error', error: new Error('no') }
    const own = mountHeader({ ...failed, savable: true, dirty: true })
    await own.find('[data-test-id="panel-retry"]').trigger('click')
    expect(own.emitted('save')).toHaveLength(1)
    expect(own.emitted('retry')).toBeUndefined()
    const theirs = mountHeader(failed)
    await theirs.find('[data-test-id="panel-retry"]').trigger('click')
    expect(theirs.emitted('retry')).toHaveLength(1)
    expect(theirs.emitted('save')).toBeUndefined()
  })

  it('sets the grant between Save and Delete, and keeps it on an item that cannot change', () => {
    const slots = { grant: '<button data-test-id="grant" />' }
    const order = w => w.findAll('button').map(b => b.attributes('data-test-id'))

    const open = mount(PanelHeader, {
      props: {
        title: 'Hiring fairness',
        backLabel: 'All',
        editable: true,
        savable: true,
        deletable: true,
        saveTestId: 'save',
      },
      slots,
      global: {
        components: { Button },
        directives: { tooltip: {} },
        provide: { projectPaneSection: computed(() => SECTION) },
        mocks: { $t: k => k },
      },
    })
    expect(order(open).filter(id => ['save', 'grant', 'panel-delete'].includes(id))).toEqual([
      'save',
      'grant',
      'panel-delete',
    ])

    const locked = mount(PanelHeader, {
      props: { title: 'Hiring fairness', backLabel: 'All', editable: false, deletable: true },
      slots,
      global: {
        components: { Button },
        directives: { tooltip: {} },
        provide: { projectPaneSection: computed(() => SECTION) },
        mocks: { $t: k => k },
      },
    })
    expect(locked.find('[data-test-id="grant"]').exists()).toBe(true)
    expect(locked.find('[data-test-id="panel-delete"]').exists()).toBe(false)
  })
})
