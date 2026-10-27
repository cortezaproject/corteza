import { useConfirm } from 'primevue/useconfirm'
import { useI18n } from 'vue-i18n'

// The one dialog that asks before unsaved changes are left behind: Keep
// editing, the safe choice and focused, or Discard changes. `ask()` resolves
// true when the user discards.
export function useLeaveConfirm(messageKey = 'general.editor.leave.message') {
  const confirm = useConfirm()
  const { t } = useI18n()

  const ask = () =>
    new Promise<boolean>(resolve =>
      confirm.require({
        header: t('general.editor.leave.title'),
        message: t(messageKey),
        icon: 'pi pi-exclamation-triangle',
        // Discard is PrimeVue's reject, outlined on the left; Keep editing is
        // the primary button on the right.
        rejectProps: {
          label: t('general.editor.leave.discard'),
          severity: 'danger',
          variant: 'outlined',
          size: 'small',
          'data-test-id': 'leave-discard',
        },
        acceptProps: {
          label: t('general.editor.leave.keep'),
          size: 'small',
          'data-test-id': 'leave-keep',
        },
        defaultFocus: 'accept',
        accept: () => resolve(false),
        reject: () => resolve(true),
        onHide: () => resolve(false),
      }),
    )

  return { ask }
}
