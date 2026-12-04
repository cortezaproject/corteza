import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'

// Updating a library connector to its latest catalogue definition, after the
// Update dialog (ConnectorUpdateDialog, mounted by the view) lists what
// changes. `pending` is the connector the dialog asks about, `updating` the
// one being updated; `done` runs once the update is stored.
export function useConnectorUpdate(done = () => {}) {
  const { t } = useI18n()
  const $toast = inject('$toast')
  const $SystemAPI = inject('$SystemAPI')

  const pending = ref(null)
  const updating = ref(null)

  const confirmUpdate = c => {
    pending.value = c
  }

  const cancel = () => {
    pending.value = null
  }

  const accept = async () => {
    const c = pending.value
    if (!c) return
    updating.value = c.connectionID
    try {
      await $SystemAPI.api().post(`/connections/${c.connectionID}/resync`)
      $toast.toastSuccess(t('system.connections.update.success'))
      pending.value = null
      await done(c)
    } catch (e) {
      const detail = e?.response?.data?.error?.message || e?.message
      const prefix = t('system.connections.update.error')
      $toast.toastDanger(detail ? `${prefix}: ${detail}` : prefix)
    } finally {
      updating.value = null
    }
  }

  return { pending, updating, confirmUpdate, accept, cancel }
}
