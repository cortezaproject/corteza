<template>
  <div class="flex flex-col min-h-0 h-full" data-testid="agent-conversation-list">
    <div class="flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0">
      <Button
        :label="labels.newChat"
        icon="pi pi-plus"
        severity="secondary"
        outlined
        size="small"
        class="flex-1"
        data-testid="agent-list-new"
        @click="emit('new')"
      />
      <Button
        icon="pi pi-times"
        severity="secondary"
        variant="text"
        rounded
        size="small"
        :aria-label="labels.close"
        @click="emit('close')"
      />
    </div>

    <div class="flex-1 min-h-0 overflow-y-auto py-1">
      <CLoadingState v-if="loading && items.length === 0" size="sm" />
      <div v-else-if="items.length === 0" class="p-4 text-sm text-muted-color text-center">
        {{ labels.empty }}
      </div>

      <template v-for="group in groups" :key="group.label">
        <div class="px-3 pt-3 pb-1 text-xs font-semibold uppercase text-muted-color">
          {{ group.label }}
        </div>
        <div
          v-for="item in group.items"
          :key="item.key"
          class="group mx-1.5 flex items-start gap-2 rounded-border px-2 py-1.5 cursor-pointer"
          :class="item.active ? 'bg-highlight' : 'hover:bg-emphasis'"
          data-testid="agent-list-item"
          role="button"
          tabindex="0"
          @click="emit('select', item)"
          @keydown.enter.prevent="emit('select', item)"
        >
          <!-- Working, or a reply nobody has seen -->
          <i
            v-if="item.running"
            class="pi pi-spin pi-spinner text-xs mt-1 shrink-0 text-primary"
            :aria-label="labels.working"
            data-testid="agent-list-running"
          />
          <span
            v-else-if="item.unseen"
            class="mt-1.5 w-2 h-2 rounded-full bg-primary shrink-0"
            :aria-label="labels.newReply"
            data-testid="agent-list-unseen"
          />
          <div class="flex-1 min-w-0">
            <div class="text-sm whitespace-normal break-words">{{ item.label }}</div>
            <div v-if="item.time || item.running" class="text-xs text-muted-color">
              {{ item.time ? shortTime(item.time) : '' }}
              <template v-if="item.running">
                {{ item.time ? ' · ' : '' }}{{ labels.working }}
              </template>
            </div>
          </div>
          <CInputDelete
            v-if="item.conversationID"
            :message="labels.deleteConfirm"
            @confirm="emit('delete', item)"
          >
            <template #default="{ trigger }">
              <Button
                icon="pi pi-trash"
                severity="secondary"
                variant="text"
                rounded
                size="small"
                class="!w-7 !h-7 shrink-0 opacity-60 group-hover:opacity-100 focus-visible:opacity-100"
                :aria-label="labels.delete"
                data-testid="agent-list-delete"
                @click.stop="trigger"
              />
            </template>
          </CInputDelete>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CLoadingState from '../CLoadingState.vue'
import CInputDelete from '../input/CInputDelete.vue'

// One of the person's conversations with an agent, as the list shows it.
export interface ConversationListItem {
  key: string
  // Its whole first question, or the new-chat name.
  label: string
  // ISO time it last changed.
  time?: string
  conversationID?: string
  active?: boolean
  running?: boolean
  unseen?: boolean
}

export interface ConversationListLabels {
  newChat: string
  close: string
  empty: string
  today: string
  yesterday: string
  earlier: string
  working: string
  newReply: string
  delete: string
  deleteConfirm: string
}

const props = defineProps({
  items: {
    type: Array as () => ConversationListItem[],
    default: () => [],
  },
  labels: {
    type: Object as () => ConversationListLabels,
    required: true,
  },
  loading: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits<{
  (_e: 'select', _item: ConversationListItem): void
  (_e: 'delete', _item: ConversationListItem): void
  (_e: 'new'): void
  (_e: 'close'): void
}>()

function dayOf(iso?: string): 'today' | 'yesterday' | 'earlier' {
  if (!iso) return 'today'
  const day = new Date(iso).toDateString()
  const now = new Date()
  if (day === now.toDateString()) return 'today'
  if (day === new Date(now.getTime() - 86400000).toDateString()) return 'yesterday'
  return 'earlier'
}

// Today, Yesterday, Earlier, newest first in each; a conversation without a
// time yet (one just started) counts as today.
const groups = computed(() => {
  const at = (i: ConversationListItem) =>
    i.time ? new Date(i.time).getTime() : Number.MAX_SAFE_INTEGER
  const sorted = [...props.items].sort((a, b) => at(b) - at(a))
  return (['today', 'yesterday', 'earlier'] as const)
    .map(day => ({
      label: props.labels[day],
      items: sorted.filter(i => dayOf(i.time) === day),
    }))
    .filter(g => g.items.length > 0)
})

function shortTime(iso: string): string {
  const d = new Date(iso)
  if (dayOf(iso) === 'earlier') return d.toLocaleDateString([], { day: 'numeric', month: 'short' })
  return d.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })
}
</script>
