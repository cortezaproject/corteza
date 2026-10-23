import { describe, expect, it, vi } from 'vitest'
import { useAgentRouteContextProvider } from './useAgentRouteContextProvider'

vi.mock('vue-router', () => ({
  useRoute: () => ({
    name: 'project.stage',
    path: '/projects/1/govern/policies',
    params: { projectId: '1', stage: 'govern', section: '' },
    query: { tab: ['a', 'b'], q: 'late' },
  }),
}))

describe('useAgentRouteContextProvider', () => {
  it('snapshots the route and names no webapp the user never sees', () => {
    const ctx = useAgentRouteContextProvider()()

    expect(ctx).toEqual({
      routeName: 'project.stage',
      routePath: '/projects/1/govern/policies',
      routeParams: { projectId: '1', stage: 'govern' },
      routeQuery: { tab: 'a,b', q: 'late' },
    })
    expect(JSON.stringify(ctx).toLowerCase()).not.toContain('unify')
  })
})
