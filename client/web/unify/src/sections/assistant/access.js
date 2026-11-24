import { useApplicationsStore } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'

// The registry application that is the assistant: its page, the drawer and
// its topbar button, and Home's Ask all exist only while it opens.
export const ASSISTANT_APP_URL = 'assistant/'

const bare = url =>
  String(url || '')
    .trim()
    .toLowerCase()
    .replace(/^\/+|\/+$/g, '')

// Whether the Assistant opens for this person: not switched off for the
// instance (`assistant.disabled`), provisioned, switched on, and admitted by
// the section gate (`reachable`, the app menu's own rule). Listing is the
// menu's business only.
export function assistantOpen(apps, reachable, disabled = false) {
  if (disabled) return false
  const app = (apps || []).find(a => bare(a?.unify?.url) === bare(ASSISTANT_APP_URL))
  return !!app && !app.deletedAt && !!app.enabled && !!reachable(app)
}

export function useAssistantOpen(reachable) {
  const applications = useApplicationsStore()
  const $Settings = inject('$Settings', null)
  return computed(
    () =>
      !applications.loading &&
      assistantOpen(applications.apps, reachable, !!$Settings?.get('assistant.disabled', false)),
  )
}
