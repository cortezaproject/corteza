import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { PermissionsKey, useRBACStore } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import Button from 'primevue/button'
import Column from 'primevue/column'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import DataTable from 'primevue/datatable'
import Menu from 'primevue/menu'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import RegisterToolbar from '../components/shared/RegisterToolbar.vue'
import { useConsoleStore } from '../stores/console'
import ProjectList from './ProjectList.vue'

const ME = '7'

const project = (id, name, extra = {}) => ({
  projectID: id,
  rootProjectID: id,
  name,
  status: 'draft',
  revision: 0,
  meta: { description: `${name} description` },
  createdAt: '2026-10-01T00:00:00Z',
  ...extra,
})

const mountList = api =>
  mountWithContext(
    ProjectList,
    { systemAPI: api, auth: { user: { userID: ME } } },
    {
      attachTo: document.body,
      global: {
        plugins: [[PrimeVue, { unstyled: true }], ConfirmationService],
        components: { Button, Column, DataTable, Menu },
        directives: { tooltip: {} },
        provide: { [PermissionsKey]: { open: vi.fn() } },
      },
    },
  )

const shownIDs = (w, prefix) =>
  w
    .findAll(`[data-test-id^="${prefix}"]`)
    .map(e => e.attributes('data-test-id'))
    .filter(id => /^project-(card|row)-\d+$/.test(id))

describe('ProjectList', () => {
  let api
  let mayCreate
  let mayImport

  beforeEach(() => {
    window.localStorage.clear()
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: { user: { userID: ME } } })
    mayCreate = true
    mayImport = true
    vi.spyOn(useRBACStore(), 'can').mockImplementation(
      (res, op) =>
        res === 'system/' &&
        ((op === 'project.create' && mayCreate) || (op === 'projects.import' && mayImport)),
    )
    const mine = { members: [{ userID: ME, role: 'builder' }] }
    api.projectList = vi.fn().mockResolvedValue({
      set: [project('1', 'Alpha', mine), project('2', 'Bravo', mine), project('3', 'Charlie')],
    })
    api.userList = vi.fn().mockResolvedValue({ set: [{ userID: ME, name: 'Kai Tan' }] })
  })

  it('shows every project as cards, then only mine once the filter is set', async () => {
    const w = mountList(api)
    await flushPromises()

    expect(shownIDs(w, 'project-card-')).toEqual([
      'project-card-1',
      'project-card-2',
      'project-card-3',
    ])

    useConsoleStore().setScope('mine')
    await flushPromises()
    expect(shownIDs(w, 'project-card-')).toEqual(['project-card-1', 'project-card-2'])
  })

  // A card says its version only through its status pill and shows the
  // project's domain under its name; the List view names the draft in progress.
  it('shows the domain under a card title, and the draft in progress only on its row', async () => {
    api.projectList = vi.fn(({ headsOnly }) =>
      Promise.resolve({
        set: headsOnly
          ? [project('11', 'Alpha', { rootProjectID: '10', revision: 1 }), project('2', 'Bravo')]
          : [
              project('10', 'Alpha', {
                status: 'active',
                meta: { description: 'A', domain: 'Procurement · ERP' },
              }),
              project('2', 'Bravo'),
            ],
      }),
    )
    const w = mountList(api)
    await flushPromises()

    const alpha = w.find('[data-test-id="project-card-10"]')
    expect(alpha.find('[data-entity-part="subtitle"]').text()).toBe('Procurement · ERP')
    // Messages render as their keys here.
    expect(alpha.text()).not.toContain('draft')
    expect(w.find('[data-test-id="project-card-2"] [data-entity-part="subtitle"]').exists()).toBe(
      false,
    )

    window.localStorage.setItem('project.console.views', JSON.stringify({ landing: 'list' }))
    const list = mountList(api)
    await flushPromises()
    expect(list.find('[data-test-id="project-draft-10"]').text()).toContain('card.draftInProgress')
    expect(list.find('[data-test-id="project-draft-2"]').exists()).toBe(false)
  })

  it('shows nothing under a card or row title when a project has no description', async () => {
    api.projectList = vi.fn().mockResolvedValue({ set: [project('4', 'Delta', { meta: {} })] })
    const w = mountList(api)
    await flushPromises()
    const card = w.find('[data-test-id="project-card-4"]')
    expect(card.find('.line-clamp-2').exists()).toBe(false)
    expect(card.text()).not.toContain('noDescription')

    window.localStorage.setItem('project.console.views', JSON.stringify({ landing: 'list' }))
    const list = mountList(api)
    await flushPromises()
    const row = list.find('[data-test-id="project-row-4"]')
    expect(row.find('[data-entity-part="subtitle"]').exists()).toBe(false)
  })

  // The ⋮ is the top bar's More options for the version shown, built from
  // what the list says the viewer may do (incViewer): nothing is fetched on
  // click, on the card or on the List view row.
  it('opens the menu from what the list says, on a card and on a row', async () => {
    api.projectList = vi.fn().mockResolvedValue({
      set: [
        project('5', 'Echo', {
          canExportProject: true,
          viewer: { deletes: 'project', readsAll: false, reads: ['manage.eventLog'] },
        }),
        project('6', 'Foxtrot', { viewer: { deletes: '', readsAll: true, reads: [] } }),
      ],
    })
    api.projectListRevisions = vi.fn()
    api.projectListRoles = vi.fn()
    const w = mountList(api)
    await flushPromises()
    expect(api.projectList).toHaveBeenCalledWith(expect.objectContaining({ incViewer: true }))

    const itemsOf = id =>
      [...document.body.querySelectorAll(`[data-test-id^="project-menu-${id}-"]`)].map(e =>
        e.getAttribute('data-test-id'),
      )

    await w.find('[data-test-id="project-menu-5"]').trigger('click')
    await flushPromises()
    expect(itemsOf(5)).toEqual([
      'project-menu-5-export',
      'project-menu-5-changelog',
      'project-menu-5-eventLog',
      'project-menu-5-delete',
    ])
    expect(w.emitted()).not.toHaveProperty('open')
    w.unmount()

    window.localStorage.setItem('project.console.views', JSON.stringify({ landing: 'list' }))
    const list = mountList(api)
    await flushPromises()
    await list.find('[data-test-id="project-menu-6"]').trigger('click')
    await flushPromises()
    expect(itemsOf(6)).toEqual(['project-menu-6-changelog', 'project-menu-6-eventLog'])
    expect(api.projectListRevisions).not.toHaveBeenCalled()
    expect(api.projectListRoles).not.toHaveBeenCalled()
    list.unmount()
  })

  it("shows a member's menu only the logs their roles read", async () => {
    api.projectList = vi.fn().mockResolvedValue({
      set: [
        project('7', 'Golf', {
          canExportProject: true,
          viewer: { deletes: '', readsAll: false, reads: [] },
        }),
      ],
    })
    const w = mountList(api)
    await flushPromises()
    await w.find('[data-test-id="project-menu-7"]').trigger('click')
    await flushPromises()
    const items = [...document.body.querySelectorAll('[data-test-id^="project-menu-7-"]')].map(e =>
      e.getAttribute('data-test-id'),
    )
    // The change log is always read; the event log is a Manage section.
    expect(items).toEqual(['project-menu-7-export', 'project-menu-7-changelog'])
    w.unmount()
  })

  it('lists the filtered projects as rows in the list view, and searches both', async () => {
    const w = mountList(api)
    await flushPromises()
    useConsoleStore().setScope('mine')

    await w.find('[data-test-id="landing-view-list"]').trigger('click')
    await flushPromises()

    expect(w.find('[data-test-id="project-grid"]').exists()).toBe(false)
    expect(shownIDs(w, 'project-row-')).toEqual(['project-row-1', 'project-row-2'])

    w.findComponent(RegisterToolbar).vm.$emit('update:query', 'bravo')
    await flushPromises()
    expect(shownIDs(w, 'project-row-')).toEqual(['project-row-2'])
  })

  it('offers to start a project when there is none at all', async () => {
    api.projectList = vi.fn().mockResolvedValue({ set: [] })
    const w = mountList(api)
    await flushPromises()

    expect(w.find('[data-test-id="landing-empty-add"]').exists()).toBe(true)
  })

  it('offers no way to start a project to someone who may not create one', async () => {
    mayCreate = false
    api.projectList = vi.fn().mockResolvedValue({ set: [] })
    const w = mountList(api)
    await flushPromises()

    expect(w.find('[data-test-id="landing-add"]').exists()).toBe(false)
    expect(w.find('[data-test-id="landing-empty-add"]').exists()).toBe(false)
    expect(w.find('[data-test-id="landing-empty"]').text()).toContain('landing.noneCannotCreate')
  })

  it('offers to install a package beside adding a project to someone who may import one', async () => {
    const w = mountList(api)
    await flushPromises()

    expect(w.find('[data-test-id="landing-add"]').exists()).toBe(true)
    expect(w.find('[data-test-id="landing-install"]').exists()).toBe(true)
  })

  it('offers no package install to someone who may not import a project', async () => {
    mayImport = false
    const w = mountList(api)
    await flushPromises()

    expect(w.find('[data-test-id="landing-add"]').exists()).toBe(true)
    expect(w.find('[data-test-id="landing-install"]').exists()).toBe(false)
  })

  it('offers the package install to someone who may import but not create a project', async () => {
    mayCreate = false
    const w = mountList(api)
    await flushPromises()

    expect(w.find('[data-test-id="landing-add"]').exists()).toBe(false)
    expect(w.find('[data-test-id="landing-install"]').exists()).toBe(true)
  })

  it('says the search matched nothing when projects exist', async () => {
    const w = mountList(api)
    await flushPromises()

    w.findComponent(RegisterToolbar).vm.$emit('update:query', 'nothing like this')
    await flushPromises()
    expect(w.find('[data-test-id="landing-empty"]').exists()).toBe(true)
    expect(w.find('[data-test-id="landing-empty-add"]').exists()).toBe(false)
  })

  describe('in the list view', () => {
    const headers = w => w.findAll('[data-test-id="project-table"] thead th').map(th => th.text())

    beforeEach(() => {
      window.localStorage.setItem('project.console.views', JSON.stringify({ landing: 'list' }))
    })

    it('shows the table with its columns and placeholder rows while loading', async () => {
      api.projectList = vi.fn(() => new Promise(() => {}))
      const w = mountList(api)
      await flushPromises()

      // Project, Status, Members, Updated and the ⋮ menu.
      expect(headers(w)).toHaveLength(5)
      expect(w.find('[data-test-id="project-table"] [data-table-part="skeleton"]').exists()).toBe(
        true,
      )
      expect(w.find('[data-card-part="skeleton"]').exists()).toBe(false)
      expect(w.find('[data-test-id="landing-empty"]').exists()).toBe(false)
    })

    it('holds the placeholder rows up for a moment once they have appeared', async () => {
      const wait = ms => new Promise(r => setTimeout(r, ms))
      const pending = []
      api.projectList = vi.fn(() => new Promise(r => pending.push(r)))
      const w = mountList(api)
      await wait(200)
      pending.forEach(resolve => resolve({ set: [project('1', 'Alpha')] }))
      await flushPromises()

      const skeleton = () => w.find('[data-test-id="project-table"] [data-table-part="skeleton"]')
      expect(skeleton().exists()).toBe(true)
      expect(shownIDs(w, 'project-row-')).toEqual([])

      await wait(500)
      expect(skeleton().exists()).toBe(false)
      expect(shownIDs(w, 'project-row-')).toEqual(['project-row-1'])
    })

    it('keeps the columns when there is nothing to list, and says so in the table', async () => {
      api.projectList = vi.fn().mockResolvedValue({ set: [] })
      const w = mountList(api)
      await flushPromises()

      // Project, Status, Members, Updated and the ⋮ menu.
      expect(headers(w)).toHaveLength(5)
      const empty = w.find('[data-test-id="project-table"] [data-test-id="landing-empty"]')
      expect(empty.exists()).toBe(true)
      expect(empty.find('[data-test-id="landing-empty-add"]').exists()).toBe(true)
      expect(w.find('[data-table-part="skeleton"]').exists()).toBe(false)
    })
  })
})
