import { useToastStackStore } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { titleOf } from './reminderLinks'
import { exactTime } from './reminderTime'
import { useReminderStore } from './store'

// Snoozes a reminder and says in the toast deck when it comes back.
export function useSnooze() {
  const store = useReminderStore()
  const stack = useToastStackStore()
  const { t, locale } = useI18n()

  return async function snooze(reminder, duration) {
    const remindAt = await store.snoozeReminder(reminder, duration)
    if (!remindAt) return
    stack.push({
      kind: 'success',
      title: t('reminder.snooze.until', { when: exactTime(remindAt, new Date(), locale.value) }),
      detail: titleOf(reminder) || undefined,
      life: 5000,
    })
  }
}
