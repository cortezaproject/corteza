// Project section — the governance console at /projects. A project is walked
// through six stages (Setup → Context → Build → Govern → Manage → Comply);
// `config/stages.js` is the source of truth for them. The stage bar and
// section nav live inside the view; the sidebar switches between projects.
import ProjectSidebar from './sidebar/ProjectSidebar.vue'

// The project a screen is in, by its RBAC path, for presence.
function presenceContainer(route) {
  const id = route.params?.projectId
  return id ? `corteza::system:project/${id}` : ''
}

export default {
  id: 'project',
  // Registry application gating entry to this section: the user must hold
  // `access` on it. See sections.intent.md.
  app: 'project/',
  routes: [
    {
      // The registry application's url; the app tile lands here.
      path: '/project',
      name: 'project',
      redirect: { name: 'project.list' },
      meta: { section: 'project' },
    },
    {
      path: '/projects',
      name: 'project.list',
      component: () => import('./views/ProjectList.vue'),
      meta: { section: 'project' },
    },
    {
      // Opening a project lands on Operations when a version is live, else on
      // Setup; the shell decides once it knows the chain's versions.
      path: '/projects/:projectId',
      name: 'project.open',
      component: () => import('./views/ProjectShell.vue'),
      meta: { section: 'project' },
    },
    {
      // `stage` is a stage key, or `publish` / `changelog` / `operations`,
      // which share the shell but sit outside the six-step sequence. A page
      // of one section (`publish`, `changelog`) takes no `section`.
      path: '/projects/:projectId/:stage/:section?',
      name: 'project.stage',
      component: () => import('./views/ProjectShell.vue'),
      meta: { section: 'project' },
    },
  ],
  sidebar: ProjectSidebar,
  presenceContainer,
}
