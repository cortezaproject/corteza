import { defineComponent, h, ref, resolveComponent } from 'vue'
import type { GalleryEntry } from '../gallery'
import CMessagingRoomDialog from './CMessagingRoomDialog.vue'
import { WithConversations } from './galleryFixture'

// Closed until its button is pressed, as in the product.
const Opener = defineComponent(() => {
  const visible = ref(false)
  return () =>
    h(WithConversations, () => [
      h(resolveComponent('Button'), {
        label: 'Room details',
        size: 'small',
        severity: 'secondary',
        onClick: () => (visible.value = true),
      }),
      h(CMessagingRoomDialog, {
        visible: visible.value,
        'onUpdate:visible': (v: boolean) => (visible.value = v),
        roomID: '10',
      }),
    ])
})

export default {
  name: 'CMessagingRoomDialog',
  family: 'messaging',
  summary:
    'The details of a conversation: its name, the people in it, adding and removing them as an owner, and leaving.',
  variants: [{ name: 'Behind a button', render: () => h(Opener) }],
} satisfies GalleryEntry
