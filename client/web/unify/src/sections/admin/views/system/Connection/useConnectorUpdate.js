import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'

// Updating a library connector to its latest catalogue definition, after a
// confirmation naming it. `updating` holds the connector being updated;
// `done` runs once the update is stored.
export function useConnectorUpdate(done = () => {}) {
  const { t } = useI18n()
  const confirm = useConfirm()
  const $toast = inject('$toast')
  const $SystemAPI = inject('$SystemAPI')

  const updating = ref(null)

  const run = async c => {
    updating.value = c.connectionID
    try {
      await $SystemAPI.api().post(`/connections/${c.connectionID}/resync`)
      $toast.toastSuccess(t('notification.connection.update.success'))
      await done(c)
    } catch (e) {
      const detail = e?.response?.data?.error?.message || e?.message
      const prefix = t('notification.connection.update.error')
      $toast.toastDanger(detail ? `${prefix}: ${detail}` : prefix)
    } finally {
      updating.value = null
    }
  }

  const confirmUpdate = c => {
    const name = c.meta?.short || c.handle
    confirm.require({
      header: t('system.connections.update.confirmTitle', { name }),
      message: t('system.connections.update.confirm', { name }),
      icon: 'pi pi-refresh',
      rejectProps: {
        label: t('general.label.cancel'),
        severity: 'secondary',
        text: true,
        size: 'small',
      },
      acceptProps: { label: t('system.connections.list.update'), severity: 'warn', size: 'small' },
      accept: () => run(c),
    })
  }

  return { updating, confirmUpdate }
}
