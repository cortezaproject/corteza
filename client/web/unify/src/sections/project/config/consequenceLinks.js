// Where the configuration a module consequence names is edited, as a route
// location: in a project, the console screen that edits it; otherwise compose
// admin, or the automation and agent editors, which a project opens too. A
// kind with no screen there has none.

const kindOf = use => String(use?.resourceType || '').replace(/^corteza::/, '')

const stage = (projectId, stage, section, query) => ({
  name: 'project.stage',
  params: { projectId: String(projectId), stage, section },
  query,
})

const admin = (name, namespace, params) => ({
  name,
  params: { slug: String(namespace), ...params },
})

// `projectID` is the project of the module's namespace, none outside one;
// `namespace` is the namespace's slug or ID.
export const consequenceUseRoute = ({ projectID, namespace }, use) => {
  const id = String(use?.resourceID || '')
  const parent = String(use?.parentID || '')
  const inProject = !!projectID && projectID !== '0'
  if (!id) return null

  switch (kindOf(use)) {
    case 'compose:module':
      return inProject
        ? stage(projectID, 'build', 'dataLayer', { panel: id })
        : admin('admin.modules.edit', namespace, { moduleID: id })

    case 'compose:page':
    case 'compose:page-layout': {
      const pageID = kindOf(use) === 'compose:page' ? id : parent
      if (!pageID) return null
      return inProject
        ? stage(projectID, 'build', 'pages', { page: pageID })
        : admin('admin.pages.builder', namespace, { pageID })
    }

    case 'compose:chart':
      return admin('admin.charts.edit', namespace, { chartID: id })

    case 'automation:ng-automation':
      return { name: 'taq.builder-edit', params: { id } }

    case 'automation:workflow':
      return { name: 'workflow.edit', params: { workflowID: id } }

    case 'automation:trigger':
      return parent ? { name: 'workflow.edit', params: { workflowID: parent } } : null

    case 'system:agent':
      return { name: 'agentic.edit', params: { agentID: id } }

    case 'system:project-monitoring-rule':
      return inProject ? stage(projectID, 'govern', 'monitoringRules', { panel: id }) : null

    case 'system:project-sensitive-data':
      return inProject ? stage(projectID, 'context', 'sensitiveData', { panel: id }) : null
  }

  return null
}

// The link of a use for CConsequencesDialog's linkOf: the route resolved by
// `router`, or none.
export const consequenceUseLink = (router, where) => use => {
  const to = consequenceUseRoute(where, use)
  return to ? router.resolve(to).href : undefined
}
