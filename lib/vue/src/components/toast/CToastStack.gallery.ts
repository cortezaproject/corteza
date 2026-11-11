import { defineComponent, h } from 'vue'
import type { GalleryEntry } from '../gallery'
import { useToastStackStore, type ToastInput } from '../../stores/useToastStackStore'
import CToastStack from './CToastStack.vue'

const seeded = (toasts: ToastInput[]) =>
  defineComponent({
    setup() {
      const stack = useToastStackStore()
      stack.clear()
      toasts.forEach(t => stack.push(t))
      return () => h(CToastStack)
    },
  })

export default {
  name: 'CToastStack',
  family: 'toast',
  summary: 'The app’s toasts as a deck of cards over the top bar; hover fans it out.',
  variants: [
    {
      name: 'Deck of three, one repeated',
      render: () =>
        h(
          seeded([
            {
              kind: 'info',
              title: 'Export started',
              detail: 'You will be notified when it is ready.',
            },
            {
              kind: 'error',
              title: 'Could not save the record',
              detail: 'Field "Email" is required.',
            },
            { kind: 'success', title: 'Record saved' },
            { kind: 'success', title: 'Record saved' },
          ]),
        ),
    },
    {
      name: 'Arriving notification',
      render: () =>
        h(
          seeded([
            {
              kind: 'notification',
              title: 'Maja assigned you INC-0001',
              detail: 'Live Beta is waiting on your review.',
              action: { label: 'Open', run: () => {} },
            },
          ]),
        ),
    },
    {
      name: 'Due reminder',
      render: () =>
        h(
          seeded([
            {
              kind: 'reminder',
              title: 'Call back Acme about the renewal',
              detail: 'Ask whether they want the 3-year term.',
            },
          ]),
        ),
    },
  ],
} satisfies GalleryEntry
