import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useConsoleStore } from './console'

describe('useConsoleStore', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('widens the project list as the scope widens', () => {
    const store = useConsoleStore()
    store.setScope('mine')
    const mine = store.scopedProjects.length
    store.setScope('team')
    const team = store.scopedProjects.length
    store.setScope('all')
    expect(mine).toBeLessThan(team)
    expect(team).toBeLessThan(store.scopedProjects.length)
    expect(store.scopedProjects.length).toBe(store.projects.length)
  })

  // The draft is the only editable version, so it is what opens by default.
  it('opens a project on its draft version until one is picked', () => {
    const store = useConsoleStore()
    const project = store.projectById('notifications')
    expect(store.currentVersion(project).state).toBe('draft')
    store.selectVersion(project.id, 'v3')
    expect(store.currentVersion(project).label).toBe('v3')
  })

  it('starts a new project genuinely empty, with one draft version', () => {
    const store = useConsoleStore()
    const first = store.addProject({ name: 'Fleet Dispatch', description: '' })
    const second = store.addProject({ name: 'Fleet Dispatch' })
    expect(first.id).toBe('fleet-dispatch-2')
    expect(second.id).toBe('fleet-dispatch-3')
    expect(first.versions).toEqual([{ label: 'v1', state: 'draft' }])
    expect(first.fresh).toBe(true)
    expect(store.projects[0].id).toBe(second.id)
  })
})
