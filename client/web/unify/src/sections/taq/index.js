// TAQ section — mounted under /taq. Paths mirror the legacy app 1:1 (prefixed);
// the generic legacy names (list/builder/builder-edit) are namespaced under
// `taq.*` to avoid collisions with other sections.
import TaqSidebar from './sidebar/TaqSidebar.vue'
import { CONCERN_HUES } from '@planetcrust/human-vue'

export default {
  id: 'taq',
  // Registry application gating entry to this section: the user must hold
  // `access` on it. See sections.intent.md.
  app: 'taq/',
  // The colour key's hue for automation: its drawer's rows and its screens' header tiles.
  hue: CONCERN_HUES.automation,
  routes: [
    {
      path: '/taq',
      name: 'taq',
      component: () => import('./views/List.vue'),
      // List view keeps the sidebar collapsed, like the legacy app.
      meta: { section: 'taq', hideSidebar: true },
    },
    {
      path: '/taq/builder',
      name: 'taq.builder',
      component: () => import('./views/Builder.vue'),
      meta: { section: 'taq' },
    },
    {
      path: '/taq/builder/:id',
      name: 'taq.builder-edit',
      component: () => import('./views/Builder.vue'),
      meta: { section: 'taq' },
    },
  ],
  sidebar: TaqSidebar,
}
