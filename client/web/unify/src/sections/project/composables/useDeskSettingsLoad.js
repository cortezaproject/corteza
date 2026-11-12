import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConsoleStore } from '../stores/console'

// Failures already reported: overlapping callers share one request, so they
// share its error.
const reported = new WeakSet()

// A loader for the Service Desk settings (service levels, queues, approval
// targets). It skips settings already loaded unless `fresh`, and a failed
// load says so once, however many screens asked for it.
export function useDeskSettingsLoad() {
  const store = useConsoleStore()
  const { t } = useI18n()
  const $toast = inject('$toast', null)

  return ({ fresh = false } = {}) => {
    if (!fresh && store.deskSettingsLoaded) return Promise.resolve()
    return store.loadDeskSettings().then(
      () => {},
      err => {
        if (err && typeof err === 'object') {
          if (reported.has(err)) return
          reported.add(err)
        }
        $toast?.toastErrorHandler(t('project.console.desk.settingsLoadFailed'))(err)
      },
    )
  }
}
