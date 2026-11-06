import HomeSidebar from './sidebar/HomeSidebar.vue'

// Home section — the `/` landing: the apps by group in the left sidebar, the
// assistant in the middle, setup and what needs the user beside it.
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
  sidebar: HomeSidebar,
  sidebarExpandedByDefault: true,
  topbar: {
    // The home button would open this page, and the page is the assistant.
    // The app selector stays: its menu picks a home application and orders
    // the list.
    hideHomeButton: true,
    hideAgentSidebar: true,
  },
}
