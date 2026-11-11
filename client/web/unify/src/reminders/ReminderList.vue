<template>
  <div class="h-full overflow-auto p-3">
    <ul v-if="reminders.length" class="m-0 flex list-none flex-col gap-2 p-0">
      <li
        v-for="reminder in reminders"
        :key="reminder.reminderID"
        class="group relative flex items-start gap-3 rounded-border border p-3 transition-colors"
        :class="
          when(reminder).due
            ? 'border-amber-300 bg-amber-50 dark:border-amber-700/60 dark:bg-amber-950/30'
            : 'surface-border bg-surface'
        "
        data-test-id="reminder-item"
        :data-reminder-due="when(reminder).due || undefined"
      >
        <button
          type="button"
          class="mt-0.5 grid h-[1.375rem] w-[1.375rem] shrink-0 place-items-center rounded-full border-[1.5px] transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
          :class="
            reminder.dismissedAt
              ? 'border-green-600 bg-green-600 text-white'
              : 'border-surface-400 text-transparent hover:border-green-600 hover:bg-green-50 hover:text-green-600 dark:hover:bg-green-950/40'
          "
          :aria-label="$t(reminder.dismissedAt ? 'reminder.reopen' : 'reminder.markDone')"
          :aria-pressed="!!reminder.dismissedAt"
          v-tooltip.bottom="$t(reminder.dismissedAt ? 'reminder.reopen' : 'reminder.markDone')"
          data-test-id="reminder-done"
          @click="$emit('done', { reminder, value: !reminder.dismissedAt })"
        >
          <i class="pi pi-check !text-[0.7rem]" aria-hidden="true" />
        </button>

        <div class="flex min-w-0 flex-1 flex-col gap-1">
          <div
            class="whitespace-normal break-words pr-6 font-semibold text-color"
            :class="{ 'text-muted-color line-through': reminder.dismissedAt }"
            data-test-id="reminder-title"
          >
            {{ titleOf(reminder) || $t('reminder.untitled') }}
          </div>

          <MarkdownText
            v-if="reminder.payload?.notes"
            :source="reminder.payload.notes"
            :html="false"
            class="text-sm text-muted-color"
            data-test-id="reminder-notes"
          />

          <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
            <span
              class="text-xs"
              :class="
                when(reminder).due
                  ? 'font-medium text-amber-700 dark:text-amber-400'
                  : 'text-muted-color'
              "
              data-test-id="reminder-time"
            >
              {{ when(reminder).text }}
            </span>
            <CEntityTag
              v-if="contextOf(reminder)"
              v-bind="contextOf(reminder)"
              tile="soft"
              data-test-id="reminder-context"
            />
          </div>
        </div>

        <Button
          icon="pi pi-ellipsis-v"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!absolute right-1 top-1 opacity-0 transition-opacity focus-visible:opacity-100 group-hover:opacity-100"
          :aria-label="$t('reminder.actions')"
          data-test-id="reminder-menu"
          @click="openMenu($event, reminder)"
        />
      </li>
    </ul>

    <CEmptyState v-else data-test-id="reminder-empty">
      {{ $t(done ? 'reminder.empty.done' : 'reminder.empty.upcoming') }}
      <template v-if="!done" #detail>{{ $t('reminder.empty.detail') }}</template>
      <template v-if="!done" #action>
        <Button
          size="small"
          icon="pi pi-plus"
          :label="$t('reminder.new')"
          data-test-id="reminder-empty-new"
          @click="$emit('create')"
        />
      </template>
    </CEmptyState>

    <Menu ref="menu" :model="menuItems" popup data-test-id="reminder-menu-popup">
      <template #item="{ item, props }">
        <a v-bind="props.action" :data-test-id="item.testId">
          <span v-if="item.icon" v-bind="props.icon" />
          <span v-bind="props.label">{{ item.label }}</span>
        </a>
      </template>
    </Menu>
  </div>
</template>

<script setup>
import MarkdownText from '@/components/MarkdownText.vue'
import { components, resourceKind, useNamespaceStore } from '@planetcrust/human-vue'
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { recordRoute, titleOf } from './reminderLinks'
import { SNOOZE_TIMES, reminderTime } from './reminderTime'

const { CEmptyState, CEntityTag } = components

// One tab's reminders as cards: a round check to mark one done (or not done),
// its title, notes, when it fires and what it belongs to; edit, open, snooze
// (while it is open) and delete sit in its menu.
defineProps({
  reminders: { type: Array, default: () => [] },
  done: { type: Boolean, default: false },
})

const emit = defineEmits(['create', 'edit', 'done', 'delete', 'open', 'snooze'])

const { t } = useI18n()
const namespaceStore = useNamespaceStore()

const now = ref(new Date())
const tick = window.setInterval(() => (now.value = new Date()), 30_000)
onBeforeUnmount(() => window.clearInterval(tick))

const when = reminder => reminderTime(reminder, t, now.value)

const NAMESPACE = /^(?:compose:)?namespace:(\d+)$/

// What a reminder belongs to: the record its link names, else its namespace.
// A personal reminder belongs to nothing shown.
function contextOf(reminder) {
  const link = reminder.payload?.link
  if (link?.label && link?.params) {
    return { name: link.label, ...pick(resourceKind('compose:record')) }
  }
  const id = NAMESPACE.exec(reminder.resource || '')?.[1]
  const namespace = id && namespaceStore.getByID(id)
  return namespace ? { name: namespace.name, ...pick(resourceKind('compose:namespace')) } : null
}

const pick = kind => ({ icon: kind?.icon || '', hue: kind?.hue || 'gray' })

const menu = ref()
const active = ref(null)

const menuItems = computed(() => {
  const reminder = active.value
  if (!reminder) return []
  return [
    {
      label: t('general.label.edit'),
      icon: 'pi pi-pencil',
      testId: 'reminder-menu-edit',
      command: () => emit('edit', reminder),
    },
    ...(recordRoute(reminder)
      ? [
          {
            label: t('reminder.recordPageLink'),
            icon: 'pi pi-external-link',
            testId: 'reminder-menu-open',
            command: () => emit('open', reminder),
          },
        ]
      : []),
    ...(reminder.dismissedAt
      ? []
      : [
          {
            label: t('reminder.snooze.label'),
            items: SNOOZE_TIMES.map(({ key, ms }) => ({
              label: t(`reminder.snooze.${key}`),
              icon: 'pi pi-clock',
              testId: `reminder-menu-snooze-${key}`,
              command: () => emit('snooze', { reminder, duration: ms }),
            })),
          },
        ]),
    { separator: true },
    {
      label: t('reminder.delete'),
      icon: 'pi pi-trash',
      testId: 'reminder-menu-delete',
      command: () => emit('delete', reminder),
    },
  ]
})

function openMenu(event, reminder) {
  active.value = reminder
  menu.value?.show(event, event.currentTarget)
}
</script>
