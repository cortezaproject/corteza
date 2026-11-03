import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CLabelFilter from './CLabelFilter.vue'

const Live = defineComponent({
  setup() {
    const keys = ref<string[]>([])
    return () =>
      h('div', { class: 'w-64' }, [
        h(CLabelFilter, {
          modelValue: keys.value,
          'onUpdate:modelValue': (v: string[]) => (keys.value = v),
        }),
      ])
  },
})

export default {
  name: 'CLabelFilter',
  family: 'label',
  summary:
    "The Labels picker of a list's Filter popover; rows must carry every label picked. Reads the catalogue through $SystemAPI, so it is empty here.",
  variants: [{ name: 'In a filter popover', render: () => h(Live) }],
} satisfies GalleryEntry
