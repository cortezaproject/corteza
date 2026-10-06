// Acting as another user: a confirm, then a new tab holding that user's
// token, opened on `route`. Shared by every place that offers it.
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useConfirm } from 'primevue/useconfirm'

export function useImpersonate() {
  const $Auth = inject('$Auth')
  const $SystemAPI = inject('$SystemAPI')
  const $toast = inject('$toast', null)
  const { t } = useI18n()
  const router = useRouter()
  const confirm = useConfirm()

  // A session that is itself impersonating cannot start another.
  const available = () => !$Auth?.impersonation

  // Runs from the confirm's accept click, so the new tab still counts as
  // opened by the user.
  async function start(userID, route) {
    try {
      await $Auth.openImpersonation(
        () =>
          $SystemAPI
            .authImpersonate({ userID })
            .then(({ jwt, expiresIn, impersonatorID, user }) => ({
              jwt,
              expiresIn,
              impersonatorID,
              user,
            })),
        new URL(router.resolve(route).href, window.location.origin).href,
      )
    } catch (e) {
      console.error('Failed to impersonate user:', e)
      $toast?.toastErrorHandler(t('notification.user.impersonate.error'))(e)
    }
  }

  function confirmStart(event, { userID, label, route = '/' }) {
    confirm.require({
      target: event?.currentTarget,
      message: t('system.users.editor.info.impersonateConfirm', { user: label }),
      header: t('system.users.editor.info.impersonate'),
      icon: 'pi pi-user',
      rejectProps: {
        label: t('general.label.cancel'),
        severity: 'secondary',
        text: true,
        size: 'small',
      },
      acceptProps: {
        label: t('system.users.editor.info.impersonate'),
        severity: 'help',
        size: 'small',
      },
      accept: () => start(userID, route),
    })
  }

  return { available, confirmStart }
}
