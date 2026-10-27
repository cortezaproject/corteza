// Service Desk section — the live requests of every project the viewer may
// see, at /desk. Its sidebar and request list are Manage's (project
// section), over the live versions instead of one draft.
export default {
  id: 'desk',
  // Registry application gating entry, opened like Projects to whoever works
  // on some project. See sections.intent.md.
  app: 'desk/',
  routes: [
    {
      // `section` is a Manage section key; `project` and `version` in the
      // query filter the list, `sub` names a queue and `panel` an open ticket.
      path: '/desk/:section?',
      name: 'desk',
      component: () => import('./views/DeskShell.vue'),
      meta: { section: 'desk' },
    },
  ],
  sidebar: null,
}
