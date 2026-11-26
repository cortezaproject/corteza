import { system } from '@planetcrust/human-js'
import { useI18n } from 'vue-i18n'
import { useNotificationsStore } from '../stores/useNotificationsStore'
import { useRightSidebarStore } from '../stores/useRightSidebarStore'
import { useToastStackStore } from '../stores/useToastStackStore'
import { useOpenNotification } from './useOpenNotification'
import { sourceLook } from '../components/notifications/notificationSource'

export const NOTIFICATION_TOAST_LIFE = 7000

// Shows an arriving notification as a card in the toast stack, in its source's
// icon and hue, while this tab has focus and notifications are not muted; the OS shows it otherwise. Open
// marks it read and opens its record or link; one with neither opens the
// notifications panel, where it is still unread.
export function useNotificationToast() {
  const store = useNotificationsStore()
  const stack = useToastStackStore()
  const rightSidebar = useRightSidebarStore()
  const openNotification = useOpenNotification()
  const { t } = useI18n()

  function show(raw: Partial<system.Notification>) {
    if (store.muted || !document.hasFocus()) return

    const notification = new system.Notification(raw as any)
    const { title = '', description = '' } = (notification.config || {}) as any
    const id = String(notification.notificationID)

    const look = sourceLook(notification.source)

    stack.push({
      id: `notification:${id}`,
      kind: 'notification',
      icon: look.icon,
      hue: look.hue,
      title: title || description || t('notifications.newNotification'),
      detail: title ? description : '',
      life: NOTIFICATION_TOAST_LIFE,
      action: {
        label: t('notifications.open'),
        run: async () => {
          if (notification.kind !== 'record' && !(notification.config as any)?.link) {
            rightSidebar.open('notifications')
            return
          }
          const current = store.notifications.find(n => String(n.notificationID) === id)
          if (current && !current.readAt) {
            store.markAsRead(id).catch(err => console.warn('notification not marked as read:', err))
          }
          await openNotification(notification)
        },
      },
    })
  }

  return { show }
}
