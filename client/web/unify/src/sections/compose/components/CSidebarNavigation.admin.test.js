import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { reactive } from 'vue'

// The admin panel is the namespace's administration, and the server's `manage`
// op is what opens it. Offering it to a user who does not hold that op costs a
// tree of links that all refuse on arrival, so the whole group is absent
// rather than disabled — and when it is present it says what it is, and sits
// at the foot of the nav when there is room.

const route = reactive({ name: 'page', params: { slug: 'ns' } })

vi.mock('vue-router', () => ({
  useRoute: () => route,
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

let namespace

const namespaceStore = { getByUrlPart: urlPart => (urlPart === 'ns' ? namespace : null) }
const moduleStore = { set: [{ moduleID: 'M1', name: 'Leads' }] }
const pageStore = {
  set: [{ pageID: 'P1', selfID: '0', title: 'Home', visible: true, weight: 1 }],
}

vi.mock('@planetcrust/human-vue', async () => ({
  ...(await vi.importActual('@planetcrust/human-vue/src/utils/pageIcons')),
  CONCERN_HUES: (await vi.importActual('@planetcrust/human-vue/src/utils/hues')).CONCERN_HUES,
  isHue: (await vi.importActual('@planetcrust/human-vue/src/utils/hues')).isHue,
  resourceKind: (await vi.importActual('@planetcrust/human-vue/src/utils/resourceKinds'))
    .resourceKind,
  useModuleStore: () => moduleStore,
  useNamespaceStore: () => namespaceStore,
  usePageStore: () => pageStore,
  components: {
    CGroupedNav: {
      name: 'CGroupedNav',
      props: ['groups', 'current', 'searchPlaceholder', 'noResultsLabel'],
      template: '<nav />',
    },
  },
}))

import CSidebarNavigation from './CSidebarNavigation.vue'

let wrapper

function mountNav() {
  wrapper = mount(CSidebarNavigation, {
    global: {
      mocks: { $t: k => k },
      provide: { $ComposeAPI: { baseURL: '' } },
    },
  })
  return wrapper
}

const groups = () => wrapper.findComponent({ name: 'CGroupedNav' }).props('groups')
const admin = () => groups().find(g => g.key === 'admin')
const labels = items => items.flatMap(i => [i.label, ...labels(i.children || [])])

beforeEach(() => {
  route.name = 'page'
  route.params = { slug: 'ns' }
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('Compose sidebar admin panel', () => {
  it('withholds it from a user without manage on the namespace', () => {
    namespace = { namespaceID: 'N1', slug: 'ns', canManageNamespace: false }

    mountNav()

    expect(admin()).toBeUndefined()
    // The module tree goes with it — its names are the admin panel's content.
    expect(groups().flatMap(g => labels(g.items))).not.toContain('Leads')
  })

  it('withholds it when the namespace is not in the store yet', () => {
    namespace = null

    mountNav()

    expect(admin()).toBeUndefined()
  })

  it('shows it, named and at the foot, to a user with manage', () => {
    namespace = { namespaceID: 'N1', slug: 'ns', canManageNamespace: true }

    mountNav()

    expect(admin()).toMatchObject({ label: 'sidebar.adminPanel', foot: true })
    expect(admin().items.map(i => i.label)).toEqual([
      'sidebar.modules',
      'sidebar.pages',
      'sidebar.charts',
    ])
    expect(labels(admin().items)).toContain('Leads')
  })

  it('leaves the public page tree alone either way', () => {
    namespace = { namespaceID: 'N1', slug: 'ns', canManageNamespace: false }
    mountNav()
    expect(groups()[0].items.map(i => i.label)).toEqual(['Home'])
  })

  it('marks the row of the screen in view', () => {
    namespace = { namespaceID: 'N1', slug: 'ns', canManageNamespace: true }
    route.name = 'admin.modules.edit'
    route.params = { slug: 'ns', moduleID: 'M1' }

    mountNav()

    expect(wrapper.findComponent({ name: 'CGroupedNav' }).props('current')).toBe('module-M1')
  })
})
