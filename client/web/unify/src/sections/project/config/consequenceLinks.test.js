import { describe, expect, it } from 'vitest'
import { consequenceUseLink, consequenceUseRoute } from './consequenceLinks'

const use = (kind, resourceID = '7', parentID) => ({
  resourceType: `corteza::${kind}`,
  resourceID,
  parentID,
})

const project = { projectID: '42', namespace: '900' }
const plain = { projectID: '0', namespace: 'crm' }

describe('consequenceUseRoute', () => {
  it('opens a project use on its console screen, or the editor a project uses too', () => {
    const at = kind => consequenceUseRoute(project, use(kind, '7', '3'))
    expect(at('compose:module')).toEqual({
      name: 'project.stage',
      params: { projectId: '42', stage: 'build', section: 'dataLayer' },
      query: { panel: '7' },
    })
    expect(at('compose:page').query).toEqual({ page: '7' })
    expect(at('compose:page-layout').query).toEqual({ page: '3' })
    expect(at('compose:chart')).toEqual({
      name: 'admin.charts.edit',
      params: { slug: '900', chartID: '7' },
    })
    expect(at('automation:ng-automation')).toEqual({
      name: 'taq.builder-edit',
      params: { id: '7' },
    })
    expect(at('automation:workflow')).toEqual({
      name: 'workflow.edit',
      params: { workflowID: '7' },
    })
    expect(at('automation:trigger')).toEqual({ name: 'workflow.edit', params: { workflowID: '3' } })
    expect(at('system:agent')).toEqual({ name: 'agentic.edit', params: { agentID: '7' } })
    expect(at('system:project-monitoring-rule').params).toEqual({
      projectId: '42',
      stage: 'govern',
      section: 'monitoringRules',
    })
    expect(at('system:project-sensitive-data').params).toEqual({
      projectId: '42',
      stage: 'context',
      section: 'sensitiveData',
    })
  })

  it('opens a use outside a project in compose admin', () => {
    const at = kind => consequenceUseRoute(plain, use(kind, '7', '3'))
    expect(at('compose:module')).toEqual({
      name: 'admin.modules.edit',
      params: { slug: 'crm', moduleID: '7' },
    })
    expect(at('compose:page')).toEqual({
      name: 'admin.pages.builder',
      params: { slug: 'crm', pageID: '7' },
    })
    expect(at('compose:page-layout').params.pageID).toBe('3')
    expect(at('system:project-monitoring-rule')).toBeNull()
    expect(at('system:project-sensitive-data')).toBeNull()
  })

  it('has no link without what it is edited in, or for a kind it does not know', () => {
    expect(consequenceUseRoute(plain, use('compose:page-layout'))).toBeNull()
    expect(consequenceUseRoute(plain, use('automation:trigger'))).toBeNull()
    expect(consequenceUseRoute(plain, use('system:chatbot'))).toBeNull()
  })
})

describe('consequenceUseLink', () => {
  it('resolves the route to a link, or none', () => {
    const router = { resolve: to => ({ href: `/x/${to.name}` }) }
    const link = consequenceUseLink(router, plain)
    expect(link(use('compose:module'))).toBe('/x/admin.modules.edit')
    expect(link(use('system:chatbot'))).toBeUndefined()
  })
})
