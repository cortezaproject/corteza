import { defineComponent, h, ref, resolveComponent } from 'vue'
import type { GalleryEntry } from '../gallery'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import { WithConversations } from './galleryFixture'

// Closed until its button is pressed, as in the product.
const Opener = defineComponent(() => {
  const visible = ref(false)
  return () =>
    h(WithConversations, () => [
      h(resolveComponent('Button'), {
        label: 'New conversation',
        size: 'small',
        severity: 'secondary',
        onClick: () => (visible.value = true),
      }),
      h(CMessagingNewDialog, {
        visible: visible.value,
        'onUpdate:visible': (v: boolean) => (visible.value = v),
      }),
    ])
})

export default {
  name: 'CMessagingNewDialog',
  family: 'messaging',
  summary:
    'Starts a private conversation with the people picked, or a named room they are added to.',
  variants: [{ name: 'Behind a button', render: () => h(Opener) }],
} satisfies GalleryEntry
