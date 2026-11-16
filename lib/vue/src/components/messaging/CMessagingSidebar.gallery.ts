import { defineComponent, h, resolveComponent } from 'vue'
import type { GalleryEntry } from '../gallery'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import CMessagingSidebar from './CMessagingSidebar.vue'
import { WithConversations } from './galleryFixture'

// The drawer covers the right edge of the screen, so it waits for its button.
const Opener = defineComponent(() => {
  const rightSidebar = useRightSidebarStore()
  return () =>
    h(WithConversations, () => [
      h(resolveComponent('Button'), {
        label: 'Open or close the drawer',
        size: 'small',
        severity: 'secondary',
        onClick: () => rightSidebar.toggle('messaging'),
      }),
      h(CMessagingSidebar),
    ])
})

export default {
  name: 'CMessagingSidebar',
  family: 'messaging',
  summary:
    'The messaging drawer: one conversation in the right sidebar, its list of rooms and private conversations folding out beside it.',
  variants: [{ name: 'Behind a button', render: () => h(Opener) }],
} satisfies GalleryEntry
