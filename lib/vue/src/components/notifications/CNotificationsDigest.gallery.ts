import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CNotificationsDigest from './CNotificationsDigest.vue'

const at = '2026-11-06T09:30:00Z'

export default {
  name: 'CNotificationsDigest',
  family: 'notifications',
  summary:
    'The newest unread notifications as a short list with a See all link, for a page that has other things on it.',
  variants: [
    {
      name: 'Unread notifications',
      render: () =>
        h(CNotificationsDigest, {
          notifications: [
            {
              notificationID: '1',
              createdAt: at,
              config: {
                title: 'INC-0001 · Portal returns 502',
                description: 'In progress → Waiting on customer',
              },
            },
            {
              notificationID: '2',
              createdAt: at,
              config: { title: 'Approval: publish Supplier Onboarding v2' },
            },
            { notificationID: '3', createdAt: at, readAt: at, config: { title: 'Read already' } },
          ],
        }),
    },
    {
      name: 'Nothing unread',
      render: () => h(CNotificationsDigest, { notifications: [] }),
    },
  ],
} satisfies GalleryEntry
