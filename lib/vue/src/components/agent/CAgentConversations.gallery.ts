import { defineComponent, h, provide } from 'vue'
// @ts-expect-error exported by the module, missing from its types
import { PrimeVueConfirmSymbol } from 'primevue/useconfirm'
import type { GalleryEntry } from '../gallery'
import CAgentConversations from './CAgentConversations.vue'
import { makeAgentChatTranslations } from './translations'

// The row menu's Delete asks through PrimeVue's confirm service, which the
// app installs; here it never opens.
const WithConfirm = defineComponent({
  setup(_, { slots }) {
    provide(PrimeVueConfirmSymbol, { require: () => {}, close: () => {} })
    return () => slots.default?.()
  },
})

const translations = makeAgentChatTranslations((k: string) => k.split('.').pop() || k, '')

export default {
  name: 'CAgentConversations',
  family: 'agent',
  summary:
    "The person's conversations with the assistant, always open, for a page that shows its own chat beside them (the Assistant's sidebar).",
  variants: [
    {
      name: 'No conversations yet',
      render: () =>
        h('div', { class: 'h-80 w-72 border border-surface' }, [
          h(WithConfirm, () => h(CAgentConversations, { translations })),
        ]),
    },
  ],
} satisfies GalleryEntry
