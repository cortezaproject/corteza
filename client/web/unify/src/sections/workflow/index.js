// Workflow section — mounted under /workflow, paths mirror the legacy app 1:1
// (prefixed). Route names were already namespaced (`workflow.*`); the legacy
// `root` redirect becomes the section index `workflow`.
import WorkflowSidebar from './sidebar/WorkflowSidebar.vue'
import { CONCERN_HUES } from '@planetcrust/human-vue'

export default {
  id: 'workflow',
  // Registry application gating entry to this section: the user must hold
  // `access` on it. See sections.intent.md.
  app: 'workflow/',
  // The colour key's hue for automation: its drawer's rows and its screens' header tiles.
  hue: CONCERN_HUES.automation,
  routes: [
    {
      path: '/workflow',
      name: 'workflow',
      redirect: { name: 'workflow.list' },
      meta: { section: 'workflow' },
    },
    {
      path: '/workflow/list',
      name: 'workflow.list',
      component: () => import('./views/Home.vue'),
      // List view keeps the sidebar collapsed, like the legacy app.
      meta: { section: 'workflow', hideSidebar: true },
    },
    {
      path: '/workflow/new',
      name: 'workflow.create',
      component: () => import('./views/Editor.vue'),
      meta: { section: 'workflow' },
    },
    {
      path: '/workflow/:workflowID/edit',
      name: 'workflow.edit',
      component: () => import('./views/Editor.vue'),
      meta: { section: 'workflow' },
    },
  ],
  sidebar: WorkflowSidebar,
}
