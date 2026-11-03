import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { system } from '@planetcrust/human-js'

// The click handler of a `CManualScriptButtons` slot with no single resource
// as its subject: the script runs as a system event bound to the trigger's
// resource type, with `args()` as its arguments. A failing script says so in
// a toast.
export function useScriptButton(args = () => ({})) {
  const $ScriptBus = inject('$ScriptBus', null)
  const $toast = inject('$toast', null)
  const { t } = useI18n()

  return async button => {
    if (!$ScriptBus) return

    try {
      await $ScriptBus.Dispatch(
        { ...system.SystemEvent(), resourceType: button.resourceType, args: args() },
        button.script,
      )
    } catch (e) {
      console.error('Automation script failed:', e)
      $toast?.toastErrorHandler?.(t('notification.automation.scriptFailed'))(e)
    }
  }
}
