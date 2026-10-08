import { useConfirm } from 'primevue/useconfirm'
import { onBeforeUnmount, onMounted } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { leavesItem } from '../config/sectionBodies'

// Asks before a navigation takes away an item open in the pane while `dirty`
// holds: back, another section, another item. Closing or reloading the tab
// gets the browser's own prompt.
export function useUnsavedGuard(dirty) {
  const confirm = useConfirm()
  const { t } = useI18n()

  const ask = () =>
    new Promise(resolve =>
      confirm.require({
        header: t('project.console.record.discardHeader'),
        message: t('project.console.record.discardMessage'),
        icon: 'pi pi-exclamation-triangle',
        rejectProps: {
          label: t('project.console.record.keepEditing'),
          severity: 'secondary',
          variant: 'text',
        },
        acceptProps: {
          label: t('project.console.record.discard'),
          severity: 'danger',
          'data-test-id': 'record-discard-confirm',
        },
        accept: () => resolve(true),
        reject: () => resolve(false),
        onHide: () => resolve(false),
      }),
    )

  const guard = (to, from) => (dirty.value && leavesItem(to, from) ? ask() : true)
  onBeforeRouteUpdate(guard)
  onBeforeRouteLeave(guard)

  const unload = event => {
    if (!dirty.value) return
    event.preventDefault()
    event.returnValue = ''
  }
  onMounted(() => window.addEventListener('beforeunload', unload))
  onBeforeUnmount(() => window.removeEventListener('beforeunload', unload))
}
