// Dev section — developer tools at `/dev`, registered only in a dev build
// (sections/index.js), so production never routes or bundles it. `/dev/blocks`
// is the gallery of lib/vue's building blocks, read from their *.gallery.ts.
export default {
  id: 'dev',
  // Gated on the Admin application, which a developer holds on their own
  // server; home stays the one section reachable without a permission.
  app: 'admin/',
  routes: [
    {
      path: '/dev/blocks',
      name: 'dev.blocks',
      component: () => import('./views/Blocks.vue'),
      meta: { section: 'dev' },
    },
  ],
  sidebar: null,
  topbar: {},
}
