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
        :aria-haspopup="agents.length > 1"
        data-testid="agent-list-new"
        @click="onNew"
      />
      <Button
        v-if="collapseIcon"
        :icon="collapseIcon"
        severity="secondary"
        variant="text"
        rounded
        size="small"
        class="shrink-0"
        :aria-label="labels.close"
        v-tooltip.bottom="{ value: labels.close, showDelay: 500 }"
        data-testid="agent-list-collapse"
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
          class="group relative mx-1.5 flex items-start gap-2 rounded-border px-2 py-1.5 cursor-pointer"
          :class="item.active ? 'bg-highlight' : 'hover:bg-emphasis'"
          :title="
            !singleLine && item.question && item.question !== item.label ? item.question : undefined
          "
          v-tooltip.right="singleLine ? { value: item.label, showDelay: 500 } : undefined"
          data-testid="agent-list-item"
          role="button"
          tabindex="0"
          @click="emit('select', item)"
          @keydown.enter.prevent="emit('select', item)"
        >
          <!-- Working, failed, a reply nobody has seen, or an empty ring; one
               slot, so every name starts in the same place -->
          <span class="mt-0.5 grid h-4 w-3 shrink-0 place-items-center">
            <i
              v-if="item.running"
              class="pi pi-spin pi-spinner text-xs text-primary"
              :aria-label="labels.working"
              data-testid="agent-list-running"
            />
            <i
              v-else-if="item.failed"
              class="pi pi-exclamation-triangle text-xs text-red-600"
              :aria-label="labels.failed"
              data-testid="agent-list-failed"
            />
            <span
              v-else-if="item.unseen"
              class="w-2 h-2 rounded-full bg-primary"
              :aria-label="labels.newReply"
              data-testid="agent-list-unseen"
            />
            <span
              v-else
              class="w-2 h-2 rounded-full border border-surface-400 dark:border-surface-500"
              aria-hidden="true"
              data-testid="agent-list-seen"
            />
          </span>
          <div class="flex-1 min-w-0">
            <div
              class="text-sm"
              :class="
                singleLine
                  ? 'conversation-fade overflow-hidden whitespace-nowrap'
                  : 'whitespace-normal break-words'
              "
            >
              {{ item.label }}
            </div>
          </div>
          <Button
            v-if="item.conversationID"
            icon="pi pi-ellipsis-h"
            severity="secondary"
            variant="text"
            rounded
            size="small"
            class="!w-6 !h-6 shrink-0 opacity-0 group-hover:opacity-100 focus-visible:opacity-100"
            :class="[
              menuItem?.key === item.key ? '!opacity-100' : '',
              singleLine ? '!absolute end-1.5 top-1 !bg-[var(--p-content-background)]' : '',
            ]"
            :aria-label="labels.moreActions"
            aria-haspopup="true"
            data-testid="agent-list-actions"
            @click.stop="openRowMenu($event, item)"
          />
        </div>
      </template>
    </div>

    <Menu
      ref="rowMenu"
      :model="rowMenuItems"
      popup
      data-testid="agent-list-row-menu"
      @hide="menuItem = null"
    />
    <Menu ref="agentMenu" :model="agentMenuItems" popup data-testid="agent-list-agent-menu">
      <template #item="{ item, props: itemProps }">
        <a v-bind="itemProps.action" class="flex items-center gap-3">
          <span class="flex-1 whitespace-normal break-words">{{ item.label }}</span>
          <span
            v-if="item.isDefault"
            class="text-xs text-muted-color"
            data-testid="agent-list-agent-default"
          >
            {{ labels.defaultAgent }}
          </span>
        </a>
      </template>
    </Menu>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import Menu from 'primevue/menu'
import CLoadingState from '../CLoadingState.vue'
import { useConfirmDelete } from '../../composables/useConfirmDelete'

// One of the person's conversations, as the list shows it.
export interface ConversationListItem {
  key: string
  // Its title, or its first question until it has one.
  label: string
  // Its whole first question, shown on hover when the label is a title.
  question?: string
  // The agent it is with.
  agentID?: string
  // ISO time it last changed; it decides the day it is listed under.
  time?: string
  conversationID?: string
  active?: boolean
  running?: boolean
  // Its last turn failed.
  failed?: boolean
  unseen?: boolean
}

export interface ConversationListLabels {
  newChat: string
  close: string
  empty: string
  today: string
  yesterday: string
  earlier: string
  // Marks the agent a new chat starts with in the agent menu.
  defaultAgent?: string
  working: string
  newReply: string
  failed: string
  delete: string
  deleteConfirm: string
  moreActions: string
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
  // The agents a new chat may be with; with several, New chat asks which.
  agents: {
    type: Array as () => { id: string; label: string; isDefault?: boolean }[],
    default: () => [],
  },
  // Each row on one line, fading out at its end, the whole name in a tooltip
  // (the Assistant page's sidebar); otherwise names wrap.
  singleLine: {
    type: Boolean,
    default: false,
  },
  // The icon that folds the list away, pointing where it goes; none for a
  // list that stays.
  collapseIcon: {
    type: String,
    default: 'pi pi-chevron-right',
  },
})

const emit = defineEmits<{
  (_e: 'select', _item: ConversationListItem): void
  (_e: 'delete', _item: ConversationListItem): void
  (_e: 'new', _agentID?: string): void
  (_e: 'close'): void
}>()

const { confirmDelete } = useConfirmDelete()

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

// A row's menu: one menu, filled for the row it was opened on.
const rowMenu = ref<any>(null)
const menuItem = ref<ConversationListItem | null>(null)

function openRowMenu(event: Event, item: ConversationListItem) {
  menuItem.value = item
  rowMenu.value?.toggle(event)
}

const rowMenuItems = computed(() => {
  const item = menuItem.value
  if (!item) return []
  return [
    {
      label: props.labels.delete,
      icon: 'pi pi-trash',
      class: 'text-red-600',
      command: () =>
        confirmDelete({
          message: props.labels.deleteConfirm,
          onConfirm: () => emit('delete', item),
        }),
    },
  ]
})

// New chat: straight away with one agent, after choosing with several.
const agentMenu = ref<any>(null)
const agentMenuItems = computed(() =>
  props.agents.map(a => ({
    label: a.label,
    isDefault: a.isDefault,
    command: () => emit('new', a.id),
  })),
)

function onNew(event: Event) {
  if (props.agents.length > 1) agentMenu.value?.toggle(event)
  else emit('new', props.agents[0]?.id)
}
</script>

<style scoped>
/* A name longer than its row fades out instead of being cut with an ellipsis. */
.conversation-fade {
  mask-image: linear-gradient(to right, #000 calc(100% - 2rem), transparent);
}
</style>
