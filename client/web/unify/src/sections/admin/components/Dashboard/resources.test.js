import { describe, expect, it } from 'vitest'
import {
  RESOURCES,
  TAQ_OUTCOMES,
  WORKFLOW_OUTCOMES,
  foldOutcomes,
  liveCount,
  orderedStatuses,
  tileHue,
} from './resources'
import { CONCERN_HUES } from '@planetcrust/human-vue'
import { adminNav, routeHue } from '../../sidebar/adminNav'

describe('dashboard resources', () => {
  it('shows each resource with its kind icon', () => {
    expect(RESOURCES.find(r => r.key === 'users').icon).toBe('pi pi-user')
    expect(RESOURCES.find(r => r.key === 'taqs').icon).toBe('pi pi-bolt')
    for (const r of RESOURCES) expect(r.icon, r.key).toMatch(/^pi pi-/)
  })

  it('colours each icon by its concern, the way the admin drawer draws it', () => {
    const hue = key => tileHue(RESOURCES.find(r => r.key === key))
    for (const r of RESOURCES) {
      const drawn = routeHue(adminNav, r.route.name)
      if (drawn) expect(tileHue(r), r.key).toBe(drawn)
    }
    expect([hue('users'), hue('roles'), hue('userGroups'), hue('authClients')]).toEqual(
      Array(4).fill(CONCERN_HUES.access),
    )
    expect([hue('namespaces'), hue('modules'), hue('dataSources')]).toEqual(
      Array(3).fill(CONCERN_HUES.data),
    )
    expect([hue('agents'), hue('chatbots'), hue('llmProviders')]).toEqual(
      Array(3).fill(CONCERN_HUES.ai),
    )
    expect([hue('workflows'), hue('taqs')]).toEqual(Array(2).fill(CONCERN_HUES.automation))
    expect(hue('templates')).toBe(CONCERN_HUES.interface)
    expect(hue('projects')).toBe('gray')
  })

  it('orders listed statuses first and appends unknown ones sorted', () => {
    const projects = RESOURCES.find(r => r.key === 'projects')
    const status = { deleted: 3, zzz: 1, active: 2, aaa: 4, draft: 5 }
    expect(orderedStatuses(projects, status)).toEqual(['active', 'draft', 'deleted', 'aaa', 'zzz'])
  })

  it('counts only live statuses toward the leading number', () => {
    expect(liveCount({ active: 2, enabled: 3, published: 1, deleted: 9, disabled: 4 })).toBe(6)
    expect(liveCount({})).toBe(0)
  })

  it('folds raw session statuses into display outcomes, per bucket', () => {
    const runs = {
      byStatus: { completed: 5, failed: 2, started: 1, prompted: 1, suspended: 1, canceled: 0 },
      series: {
        completed: [1, 4],
        failed: [0, 2],
        started: [1, 0],
        prompted: [0, 1],
        suspended: [1, 0],
      },
    }
    const { byStatus, series } = foldOutcomes(runs, WORKFLOW_OUTCOMES, 2)
    expect(byStatus).toEqual({ failed: 2, running: 3, canceled: 0, completed: 5 })
    expect(series.running).toEqual([2, 1])
    expect(series.canceled).toEqual([0, 0])
    expect(series.completed).toEqual([1, 4])
  })

  it('folds raw TAQ run statuses into the same outcomes, running ones included', () => {
    const runs = {
      byStatus: { completed: 4, failed: 1, cancelled: 2, created: 1, running: 2, paused: 1 },
      series: { running: [2, 0], paused: [0, 1], created: [1, 0], cancelled: [0, 2] },
    }
    const { byStatus, series } = foldOutcomes(runs, TAQ_OUTCOMES, 2)
    expect(byStatus).toEqual({ failed: 1, running: 4, canceled: 2, completed: 4 })
    expect(series.running).toEqual([3, 1])
    expect(series.canceled).toEqual([0, 2])
  })

  it('folds a missing section into zeros of the bucket length', () => {
    const { byStatus, series } = foldOutcomes(null, WORKFLOW_OUTCOMES, 3)
    expect(byStatus.failed).toBe(0)
    expect(series.failed).toEqual([0, 0, 0])
  })
})
