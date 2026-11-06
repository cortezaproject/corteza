// Home section — the `/` landing: a greeting, the Ask bar, the apps by group
// and what needs the user. No left sidebar.
export default {
  id: 'home',
  // No gate: home is where a user with no applications lands, so it stays
  // reachable whatever they hold. Every other section names its registry
  // application, and one naming none is denied (sections.intent.md).
  app: null,
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('./views/Home.vue'),
      meta: { section: 'home' },
    },
  ],
  sidebar: null,
  topbar: {
    // Home lists the apps itself, and the home button would open this page.
    hideAppSelector: true,
    hideHomeButton: true,
  },
}
