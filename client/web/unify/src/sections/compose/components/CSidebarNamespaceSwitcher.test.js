import { describe, it, expect, vi, beforeAll, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { reactive } from 'vue'
import PrimeVue from 'primevue/config'
import Select from 'primevue/select'

const route = reactive({ name: 'pages', params: { slug: 'alpha' } })
const router = { push: vi.fn() }

vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => router,
}))

const namespaceStore = {
  set: [
    { namespaceID: '1', slug: 'alpha', name: 'Alpha CRM', enabled: true },
    { namespaceID: '2', slug: 'beta', name: 'Beta Sales', enabled: true },
    { namespaceID: '3', slug: 'crm-legacy', name: 'Gamma', enabled: true },
  ],
}

vi.mock('@planetcrust/human-vue', async () => ({
  components: {
    CInputSelect: (await import('@planetcrust/human-vue/src/components/input/CInputSelect.vue'))
      .default,
    CIconTile: (await import('@planetcrust/human-vue/src/components/card/CIconTile.vue')).default,
  },
  useNamespaceStore: () => namespaceStore,
  useBrandLogo: () => ({ value: '' }),
  isHue: () => false,
  resourceKind: () => ({ icon: 'pi pi-box', hue: 'indigo' }),
  ITEM_ICONS: (await import('@planetcrust/human-vue/src/utils/itemIcons')).ITEM_ICONS,
}))

import CSidebarNamespaceSwitcher from './CSidebarNamespaceSwitcher.vue'

beforeAll(() => {
  window.matchMedia = q => ({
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

let wrapper

afterEach(() => {
  wrapper?.unmount()
  document.body.innerHTML = ''
})

const mountSwitcher = (sidebar = {}) =>
  mount(CSidebarNamespaceSwitcher, {
    attachTo: document.body,
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      components: { Select },
      provide: { $Settings: { get: k => (k === 'compose.ui.sidebar' ? sidebar : {}) } },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        FloatLabel: { template: '<div><slot /></div>' },
        Button: true,
        RouterLink: true,
      },
    },
  })

// An element's text without the namespace tile's initials before the name.
const nameIn = el => {
  const copy = el.cloneNode(true)
  copy.querySelectorAll('[data-test-id="namespace-tile"]').forEach(t => t.remove())
  return copy.textContent.trim()
}

const optionLabels = () => [...document.body.querySelectorAll('[role="option"]')].map(nameIn)

const open = async () => {
  await wrapper.find('[role="combobox"]').trigger('click')
  await flushPromises()
}

const search = async text => {
  const input = document.body.querySelector('input[role="searchbox"]')
  input.value = text
  input.dispatchEvent(new Event('input'))
  await flushPromises()
}

describe('CSidebarNamespaceSwitcher search', () => {
  it('narrows the list by name', async () => {
    wrapper = mountSwitcher()
    await open()
    expect(optionLabels()).toEqual(['Alpha CRM', 'Beta Sales', 'Gamma'])

    await search('sales')
    expect(optionLabels()).toEqual(['Beta Sales'])
  })

  it('matches the short name too', async () => {
    wrapper = mountSwitcher()
    await open()

    await search('crm')
    expect(optionLabels()).toEqual(['Alpha CRM', 'Gamma'])
  })

  it('keeps naming the current namespace while the search hides it', async () => {
    wrapper = mountSwitcher()
    await open()

    await search('sales')
    expect(nameIn(wrapper.find('[data-pc-section="label"]').element)).toBe('Alpha CRM')
  })
})

describe('CSidebarNamespaceSwitcher tiles', () => {
  it("draws each namespace's tile before its name, in the field and the menu", async () => {
    wrapper = mountSwitcher()
    expect(wrapper.find('[data-pc-section="label"] [data-test-id="namespace-tile"]').text()).toBe(
      'AC',
    )
    await open()
    const tiles = [
      ...document.body.querySelectorAll('[role="option"] [data-test-id="namespace-tile"]'),
    ]
    expect(tiles.map(t => t.textContent.trim())).toEqual(['AC', 'BS', 'G'])
  })
})

describe('CSidebarNamespaceSwitcher settings', () => {
  it('is shown when the sidebar setting leaves the namespace list on', () => {
    wrapper = mountSwitcher()
    expect(wrapper.find('[role="combobox"]').exists()).toBe(true)
  })

  it('is hidden when the sidebar setting hides the namespace list', () => {
    wrapper = mountSwitcher({ hideNamespaceList: true })
    expect(wrapper.find('[role="combobox"]').exists()).toBe(false)
  })
})
