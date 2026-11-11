<template>
  <span hidden />
</template>

<script setup>
import { useToastStackStore } from '@planetcrust/human-vue'
import { onBeforeUnmount, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useReminderStore } from '@/reminders/store'
import ReminderToastBody from './ReminderToastBody.vue'
import { useSnooze } from './useSnooze'

// Each due reminder as a card in the app's toast deck, kept until it is
// dismissed, snoozed or closed; closing hides it without dismissing.
const router = useRouter()
const store = useReminderStore()
const stack = useToastStackStore()
const snooze = useSnooze()

const PREFIX = 'reminder:'
const stackID = reminder => `${PREFIX}${reminder.reminderID}`

// The title each reminder card was pushed with, by stack id.
const pushed = new Map()

const titleOf = reminder =>
  reminder.payload?.title || reminder.payload?.link?.label || reminder.resource || ''

function recordRoute(reminder) {
  const link = reminder?.payload?.link
  return link?.params ? { name: link.name || 'page.record', params: link.params } : null
}

const current = reminderID => store.toasts.find(r => r.reminderID === reminderID)

function push(reminder) {
  const { reminderID } = reminder
  const id = stackID(reminder)
  pushed.set(id, titleOf(reminder))
  stack.push({
    id,
    kind: 'reminder',
    title: titleOf(reminder),
    component: ReminderToastBody,
    bind: () => {
      const live = current(reminderID) || reminder
      return { reminder: live, hasRecord: !!recordRoute(live) }
    },
    on: {
      open: () => {
        const route = recordRoute(current(reminderID) || reminder)
        if (route) router.push(route)
      },
      dismiss: () => store.setDismissed(current(reminderID) || reminder, true),
      snooze: duration => snooze(current(reminderID) || reminder, duration),
    },
    onClose: () => {
      pushed.delete(id)
      store.hideToast(reminderID)
    },
  })
}

function drop(id) {
  pushed.delete(id)
  stack.remove(id, { silent: true })
}

watch(
  () => store.toasts.map(r => [stackID(r), titleOf(r)]),
  () => {
    const live = new Map(store.toasts.map(r => [stackID(r), r]))
    ;[...pushed.keys()].forEach(id => {
      if (!live.has(id)) drop(id)
    })
    // Oldest first, so the newest reminder lands in front of the deck.
    ;[...store.toasts].reverse().forEach(reminder => {
      const id = stackID(reminder)
      if (pushed.get(id) === titleOf(reminder) && stack.items.some(it => it.id === id)) return
      if (pushed.has(id)) drop(id)
      push(reminder)
    })
  },
  { immediate: true },
)

onBeforeUnmount(() => [...pushed.keys()].forEach(drop))
</script>
