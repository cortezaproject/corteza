import { defineComponent, h, provide } from 'vue'
import { createMemoryHistory, createRouter, routeLocationKey, routerKey } from 'vue-router'
import type { GalleryEntry } from '../gallery'
import CNewTabLink from './CNewTabLink.vue'

const Blank = { render: () => null }
const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/:any(.*)*', component: Blank }],
})

// The gallery mounts with no router; this frame gives the links one.
const WithRouter = defineComponent({
  setup(_, { slots }) {
    provide(routerKey, router)
    provide(routeLocationKey, router.currentRoute.value)
    return () => slots.default?.()
  },
})

export default {
  name: 'CNewTabLink',
  family: 'navigation',
  summary: 'A link to another view that opens in a new tab and ends with the small arrow out.',
  variants: [
    {
      name: 'In a line of text',
      render: () =>
        h(WithRouter, null, () =>
          h('p', { class: 'm-0 text-sm text-muted-color' }, [
            "Who may use it is the Assistant application's access. ",
            h(
              CNewTabLink,
              { to: '/admin/system/applications/1', class: 'text-primary' },
              () => 'Open the Assistant application',
            ),
          ]),
        ),
    },
  ],
} satisfies GalleryEntry
