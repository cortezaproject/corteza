<template>
  <div class="flex h-full min-h-0 flex-col">
    <ReminderEdit
      v-if="store.editing"
      :reminder="store.editing"
      :processing="store.processing"
      class="flex-1"
      @back="store.clearEdit()"
      @save="store.saveReminder($event)"
    />

    <template v-else>
      <div class="flex shrink-0 items-center gap-2 border-b border-surface px-3 h-[48px]">
        <CIconTile v-bind="resourceKind('system:reminder')" tile="soft" size="sm" />
        <span class="flex-1 text-base font-semibold text-color">
          {{ $t('reminder.listLabel') }}
        </span>
        <Button
          class="!w-8 !h-8"
          icon="pi pi-plus"
          variant="text"
          size="small"
          :aria-label="$t('reminder.new')"
          v-tooltip.bottom="$t('reminder.new')"
          data-test-id="button-add-reminder"
          @click="startCreate()"
        />
        <slot name="actions" />
      </div>

      <Tabs v-model:value="tab" class="flex min-h-0 flex-1 flex-col">
        <TabList>
          <Tab value="upcoming" data-test-id="reminder-tab-upcoming">
            <span class="flex items-center gap-1.5">
              {{ $t('reminder.tabs.upcoming') }}
              <Badge
                v-if="store.activeCount > 0"
                :value="store.activeBadge"
                severity="danger"
                size="small"
              />
            </span>
          </Tab>
          <Tab value="done" data-test-id="reminder-tab-done">{{ $t('reminder.tabs.done') }}</Tab>
        </TabList>
        <TabPanels class="min-h-0 flex-1 !p-0" :pt="{ root: { class: 'h-full' } }">
          <TabPanel value="upcoming" class="h-full !p-0">
            <ReminderList
              :reminders="upcoming"
              @create="startCreate()"
              @edit="store.startEdit($event)"
              @done="store.setDismissed($event.reminder, $event.value)"
              @delete="store.deleteReminder($event)"
              @open="open"
              @snooze="snooze($event.reminder, $event.duration)"
            />
          </TabPanel>
          <TabPanel value="done" class="h-full !p-0">
            <ReminderList
              :reminders="done"
              done
              @edit="store.startEdit($event)"
              @done="store.setDismissed($event.reminder, $event.value)"
              @delete="store.deleteReminder($event)"
              @open="open"
            />
          </TabPanel>
        </TabPanels>
      </Tabs>
    </template>
  </div>
</template>

<script setup>
import { components, resourceKind, useNamespaceStore } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useReminderStore } from './store'
import { recordRoute } from './reminderLinks'
import ReminderEdit from './ReminderEdit.vue'
import ReminderList from './ReminderList.vue'
import { useSnooze } from './useSnooze'

const { CIconTile } = components

// The panel's content and the one place its list and form meet the store:
// Upcoming and Done tabs, or the form while one is being written. A new
// reminder belongs to the namespace on screen, else to the person.
const route = useRoute()
const router = useRouter()
const namespaceStore = useNamespaceStore()
const store = useReminderStore()
const $Auth = inject('$Auth', {})

const snooze = useSnooze()

const tab = ref('upcoming')

const upcoming = computed(() => store.reminders.filter(r => !r.dismissedAt))
const done = computed(() => store.reminders.filter(r => r.dismissedAt))

const currentNamespace = computed(() => {
  const slug = route.params.slug?.toString()
  return slug ? namespaceStore.getByUrlPart(slug) || null : null
})

function startCreate(seed = {}) {
  store.startCreate({
    assignedTo: $Auth?.user?.userID,
    resource:
      seed.resource ||
      (currentNamespace.value
        ? `namespace:${currentNamespace.value.namespaceID}`
        : `system:user:${$Auth?.user?.userID || '0'}`),
    payload: seed.payload || {},
    remindAt: seed.remindAt,
  })
}

function open(reminder) {
  const to = recordRoute(reminder)
  if (to) router.push(to)
}
</script>
