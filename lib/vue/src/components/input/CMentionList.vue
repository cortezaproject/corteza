<template>
  <ul
    :id="id"
    role="listbox"
    :aria-label="label"
    class="absolute bottom-full start-0 z-10 mb-1.5 flex w-72 max-w-full list-none flex-col gap-0.5 rounded-border border border-surface bg-[var(--p-content-background)] p-1 shadow-md"
    data-testid="chat-mention-list"
  >
    <li
      v-for="(item, i) in items"
      :id="`${id}-${i}`"
      :key="`${item.userID}:${item.label}`"
      role="option"
      :aria-selected="i === active"
      class="flex cursor-pointer items-center gap-2 rounded-border px-2 py-1.5 text-sm"
      :class="i === active ? 'bg-highlight' : 'hover:bg-emphasis'"
      data-testid="chat-mention-option"
      :data-user-id="item.userID"
      @mousedown.prevent="emit('pick', item)"
      @mousemove="emit('hover', i)"
    >
      <CMessagingRoomTile
        v-if="item.userID === EVERYONE && item.room"
        :room="item.room"
        :class="isDirect(item.room) ? 'shrink-0' : '!h-6 !w-6 !text-[0.6rem]'"
      />
      <span
        v-else-if="item.userID === EVERYONE"
        class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-emphasis text-xs font-semibold"
        aria-hidden="true"
      >
        @
      </span>
      <CAgentFace
        v-else-if="item.userID === ASSISTANT"
        round
        v-bind="item.face || {}"
        size="xs"
        class="!h-6 !w-6"
      />
      <CUserAvatar v-else :userID="item.userID" size="sm" tooltip="" :lift="false" />
      <span
        class="min-w-0 flex-1 whitespace-normal break-words"
        :class="item.hint ? 'min-w-fit' : ''"
      >
        {{
          item.userID === EVERYONE || item.userID === ASSISTANT
            ? mentionText(item.label)
            : item.label
        }}
      </span>
      <span v-if="item.hint" class="min-w-0 text-end text-caption">{{ item.hint }}</span>
    </li>
  </ul>
</template>

<script setup lang="ts">
import { type PropType } from 'vue'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import CAgentFace from '../agent/CAgentFace.vue'
import CMessagingRoomTile from '../messaging/CMessagingRoomTile.vue'
import { isDirect } from '../messaging/rooms'
import type { Mentionable } from '../../composables/useMentionPicker'
import { ASSISTANT, EVERYONE, mentionText } from '../../utils/mentions'

// The @ list over a plain-text box: who can be mentioned, the active one
// highlighted. A click picks without taking focus from the box.
defineOptions({ name: 'CMentionList' })

defineProps({
  id: {
    type: String,
    required: true,
  },
  items: {
    type: Array as PropType<Mentionable[]>,
    default: () => [],
  },
  active: {
    type: Number,
    default: 0,
  },
  label: {
    type: String,
    default: 'Mention someone',
  },
})

const emit = defineEmits<{
  (_e: 'pick', _item: Mentionable): void
  (_e: 'hover', _index: number): void
}>()
</script>
