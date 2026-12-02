<template>
  <Transition
    enter-active-class="transition-transform duration-300 ease-in-out"
    enter-from-class="translate-x-full rtl:-translate-x-full"
    enter-to-class="translate-x-0"
    leave-active-class="transition-transform duration-300 ease-in-out"
    leave-from-class="translate-x-0"
    leave-to-class="translate-x-full rtl:-translate-x-full"
  >
    <div
      v-if="isVisible"
      class="right-sidebar flex flex-row"
      :style="{ width: `${drawerWidth}px` }"
    >
      <CResizeHandle @mousedown="startDrawerResize" />
      <div class="flex-1 flex flex-col min-w-0">
        <ReminderManager class="min-h-0 flex-1">
          <template #actions>
            <Button
              class="!w-8 !h-8"
              icon="pi pi-times"
              severity="secondary"
              variant="text"
              size="small"
              :aria-label="$t('general.label.close')"
              data-test-id="reminder-close"
              @click="isVisible = false"
            />
          </template>
        </ReminderManager>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { computed, watch } from 'vue'
import { useReminderStore } from '@/reminders/store'
import ReminderManager from './ReminderManager.vue'
import { components, useRightSidebarResize, useRightSidebarStore } from '@planetcrust/human-vue'

const { CResizeHandle } = components

const store = useReminderStore()
const rightSidebarStore = useRightSidebarStore()
const { drawerWidth, startDrawerResize } = useRightSidebarResize(440, { shared: true })

const isVisible = computed({
  get: () => rightSidebarStore.isOpen('reminders'),
  set: value =>
    value ? rightSidebarStore.open('reminders') : rightSidebarStore.close('reminders'),
})

watch(isVisible, async visible => {
  if (visible) {
    await store.fetchReminders()
  } else {
    store.clearEdit()
  }
})
</script>
