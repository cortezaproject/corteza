// App section — a custom application's own HTML at `/app/:applicationID`,
// shown in a sandbox that hands it data over a message bridge. See
// app.intent.md.
import { useApplicationsStore } from '@planetcrust/human-vue'
import { appHidesTopbar } from './fullscreen'

export default {
  id: 'app',
  // No registry application of its own: `perApp` sends the gate to the
  // application named in the route instead. See sections.intent.md.
  app: null,
  perApp: true,
  routes: [
    {
      path: '/app/:applicationID',
      name: 'app',
      component: () => import('./views/AppView.vue'),
      meta: { section: 'app' },
    },
  ],
  sidebar: null,
  // An application whose page declares full screen opens without the topbar.
  topbarHidden: route => appHidesTopbar(route, useApplicationsStore().appForPath),
}
