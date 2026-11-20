<template>
  <ul
    :id="id"
    role="listbox"
    :aria-label="label"
    class="absolute bottom-full start-0 z-10 mb-1.5 flex w-72 max-w-full list-none flex-col gap-0.5 rounded-border border border-surface bg-[var(--p-content-background)] p-1 shadow-md"
    data-testid="chat-emoji-list"
  >
    <li
      v-for="(item, i) in items"
      :id="`${id}-${i}`"
      :key="`${item.emoji}:${item.shortcode}`"
      role="option"
      :aria-selected="i === active"
      class="flex cursor-pointer items-center gap-2 rounded-border px-2 py-1.5 text-sm"
      :class="i === active ? 'bg-highlight' : 'hover:bg-emphasis'"
      data-testid="chat-emoji-option"
      :data-emoji="item.emoji"
      @mousedown.prevent="emit('pick', item)"
      @mousemove="emit('hover', i)"
    >
      <span class="w-6 shrink-0 text-center text-lg leading-none" aria-hidden="true">
        {{ item.emoji }}
      </span>
      <span class="min-w-0 flex-1 whitespace-normal break-words">:{{ item.shortcode }}:</span>
    </li>
  </ul>
</template>

<script setup lang="ts">
import { type PropType } from 'vue'
import type { EmojiPick } from '../../utils/emoji'

// The ":" list over a plain-text box: the emoji a typed ":word" may stand
// for, each with the shortcode it matched, the active one highlighted. A click
// picks without taking focus from the box.
defineOptions({ name: 'CEmojiShortcodeList' })

defineProps({
  id: { type: String, required: true },
  items: { type: Array as PropType<EmojiPick[]>, default: () => [] },
  active: { type: Number, default: 0 },
  label: { type: String, default: '' },
})

const emit = defineEmits<{
  (_e: 'pick', _item: EmojiPick): void
  (_e: 'hover', _index: number): void
}>()
</script>
