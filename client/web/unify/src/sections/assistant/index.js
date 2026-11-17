// Assistant section — the person's conversations with the assistant at
// /assistant: the list in the sidebar, the chat beside it. The same
// conversations as the drawer's.
import { resourceKind } from '@planetcrust/human-vue'
import AssistantSidebar from './sidebar/AssistantSidebar.vue'

export default {
  id: 'assistant',
  // Registry application gating entry; it also decides whether the drawer and
  // Home's Ask exist (access.js). See sections.intent.md.
  app: 'assistant/',
  hue: resourceKind('system:ai-conversation').hue,
  routes: [
    {
      path: '/assistant',
      name: 'assistant',
      component: () => import('./views/Assistant.vue'),
      meta: { section: 'assistant' },
    },
  ],
  sidebar: AssistantSidebar,
  // The conversation list is the sidebar: open on a first visit.
  sidebarExpandedByDefault: true,
  topbar: {
    // The page is the assistant; a drawer over it would be a second copy.
    hideAgentSidebar: true,
  },
}
