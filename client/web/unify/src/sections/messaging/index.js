// Messaging section — the person's rooms and private conversations at
// /messaging: the list in the sidebar, the conversation beside it. The same
// conversations as the drawer's.
import { RESOURCE_KINDS } from '@planetcrust/human-vue'
import MessagingSidebar from './sidebar/MessagingSidebar.vue'

export default {
  id: 'messaging',
  // Registry application gating entry; it also decides whether the drawer and
  // its topbar button exist (access.js). See sections.intent.md.
  app: 'messaging/',
  hue: RESOURCE_KINDS['system:chat-room'].hue,
  routes: [
    {
      path: '/messaging/:roomID?',
      name: 'messaging',
      component: () => import('./views/Messaging.vue'),
      meta: { section: 'messaging' },
    },
  ],
  sidebar: MessagingSidebar,
  // The list of conversations is the sidebar: open on a first visit.
  sidebarExpandedByDefault: true,
  topbar: {
    // The page is messaging; a drawer over it would be a second copy.
    hideMessagingSidebar: true,
  },
}
