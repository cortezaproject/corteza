import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import PrimeVue from 'primevue/config'
import CAppList from './CAppList.vue'
import { useApplicationsStore } from '../../stores/useApplicationsStore'

vi.mock('primevue/usetoast', () => ({ useToast: () => ({ add: () => {} }) }))

// A grouped list shows only its group's applications, says how many it shows,
// and leaves an empty group's message to its host.

beforeAll(() => {
  window.matchMedia = (q: string) =>
    ({
      matches: false,
      media: q,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
    }) as unknown as MediaQueryList
})

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/:p(.*)*', component: { template: '<div />' } }],
})

const APPS = [
  { applicationID: '1', name: 'Projects', enabled: true, unify: { listed: true, url: 'project/' } },
  {
    applicationID: '2',
    name: 'Service Desk',
    enabled: true,
    meta: { icon: 'pi pi-ticket', color: 'teal' },
    unify: { listed: true, url: 'desk/', group: 'run' },
  },
  { applicationID: '3', name: 'Admin', enabled: true, unify: { listed: true, url: 'admin/' } },
]

async function mountList(props: Record<string, unknown>) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const $SystemAPI = {
    baseURL: '',
    applicationList: async () => ({ set: APPS }),
    permissionsEffective: async () => [],
  }
  const wrapper = mount(CAppList, {
    props: { variant: 'tile', ...props },
    global: { plugins: [pinia, router, PrimeVue], provide: { $SystemAPI, $Auth: { user: {} } } },
  })
  await useApplicationsStore().fetchApplications()
  await flushPromises()
  return wrapper
}

const names = (w: any) => w.findAll('[data-drag-item]').map((d: any) => d.text())
const lastCount = (w: any) => (w.emitted('visible-count') || []).at(-1)?.[0]

describe('CAppList groups', () => {
  it('lists an application without a group under build', async () => {
    const w = await mountList({ group: 'build' })
    expect(names(w)).toEqual(['Projects', 'Admin'])
    expect(lastCount(w)).toBe(2)
  })

  it('takes the group from the host when it has one to give', async () => {
    const groupOf = (app: any) =>
      app.unify?.url === 'admin/' ? 'administer' : app.unify?.group || 'build'
    const w = await mountList({ group: 'administer', groupOf })
    expect(names(w)).toEqual(['Admin'])
  })

  it('filters a group by the search as well', async () => {
    const w = await mountList({ group: 'run', query: 'proj' })
    expect(names(w)).toEqual([])
    expect(lastCount(w)).toBe(0)
    expect(w.text()).not.toContain('No applications')
  })

  it("rests an application's icon tile soft and fills it while its entry is hovered", async () => {
    const w = await mountList({ group: 'run' })
    expect(w.find('[data-drag-item] a').classes()).toContain('group')
    const tile = w.find('[data-drag-item] [data-entity-part="tile"]').classes()
    expect(tile).toContain('bg-teal-100')
    expect(tile).toContain('group-hover:bg-teal-600')
  })

  it('describes each application through the host', async () => {
    const w = await mountList({ group: 'run', describe: () => 'Requests and incidents' })
    expect(w.find('[data-test-id="app-tile-description"]').text()).toBe('Requests and incidents')
  })
})
