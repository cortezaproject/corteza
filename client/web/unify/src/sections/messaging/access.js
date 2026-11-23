import { useApplicationsStore, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'

// The registry application that is messaging: its page, the drawer and its
// topbar button all exist only while it opens.
export const MESSAGING_APP_URL = 'messaging/'

// The permission that lets a person read messages; without it Messaging is
// closed to them.
export const MESSAGES_READ = 'messaging-messages.read'

const bare = url =>
  String(url || '')
    .trim()
    .toLowerCase()
    .replace(/^\/+|\/+$/g, '')

// Whether Messaging opens for this person: not switched off for the instance,
// its application provisioned, switched on, and admitted by the section gate
// (`reachable`, the app menu's own rule), and their access includes reading
// messages (`mayRead`). Listing is the menu's business only.
export function messagingOpen(apps, reachable, disabled, mayRead = true) {
  if (disabled || !mayRead) return false
  const app = (apps || []).find(a => bare(a?.unify?.url) === bare(MESSAGING_APP_URL))
  return !!app && !app.deletedAt && !!app.enabled && !!reachable(app)
}

export function useMessagingOpen(reachable) {
  const applications = useApplicationsStore()
  const rbac = useRBACStore()
  const $Settings = inject('$Settings')
  return computed(
    () =>
      !applications.loading &&
      rbac.loaded &&
      messagingOpen(
        applications.apps,
        reachable,
        $Settings.get('messaging.disabled', false),
        rbac.can('system/', MESSAGES_READ),
      ),
  )
}

// Signing out forgets the person's conversations and lets go of the files
// held for them; returns the call that stops listening.
export function forgetOnSignOut(auth, chat) {
  return auth?.onLogout?.(() => chat.reset()) || (() => {})
}
