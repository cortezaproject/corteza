// Home section — the `/` landing: setup, the assistant, recent conversations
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
      // The conversation that used to open in the page lives on the
      // Assistant's own page.
      beforeEnter: to => {
        if (to.query.chat !== '1') return true
        const { chat: _chat, ...query } = to.query
        return { path: '/assistant', query }
      },
    },
  ],
  sidebar: null,
  topbar: {
    // The home button would open this page, and the page is the assistant.
    // The app selector stays: its menu picks a home application and orders
    // the list.
    hideHomeButton: true,
    hideAgentSidebar: true,
  },
}
