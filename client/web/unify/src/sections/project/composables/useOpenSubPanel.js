import { computed } from 'vue'
import { useOpenPanel } from './useOpenPanel'

// One of several registers on a page: its open panel is the shared `panel`
// query value when it carries this register's prefix ("kb-12", "pd-new").
export function useOpenSubPanel(prefix) {
  const panel = useOpenPanel()
  const own = id => (id && id.startsWith(prefix) ? id.slice(prefix.length) : null)
  return {
    openId: computed(() => own(panel.openId.value)),
    open: id => panel.open(prefix + id),
    replace: id => panel.replace(prefix + id),
    close: panel.close,
  }
}

// Which register's panel the page shows, by prefix, or null for the lists.
export function openSubPanelPrefix(openId, prefixes) {
  return prefixes.find(p => openId && openId.startsWith(p)) || null
}
