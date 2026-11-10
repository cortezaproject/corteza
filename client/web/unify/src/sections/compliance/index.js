// Compliance — what one project owes its regulators: its Comply records under
// every regime the viewer reads, at /compliance.
export default {
  id: 'compliance',
  // Registry application gating entry, opened like Projects and the Service
  // Desk to whoever works on some project. See sections.intent.md.
  app: 'compliance/',
  routes: [
    {
      // The `project` in the query; `section` is the overview, a regime or an
      // insight (project/config/compliance.js).
      path: '/compliance/:section?',
      name: 'compliance',
      component: () => import('./views/ComplianceShell.vue'),
      meta: { section: 'compliance' },
    },
  ],
  sidebar: null,
}
