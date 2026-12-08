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
      :class="{ 'right-sidebar-joined': listJoined }"
      :style="{ width: `${drawerWidth}px` }"
    >
      <CResizeHandle @mousedown="startDrawerResize" />
      <div class="flex-1 flex flex-col min-w-0">
        <CAgentChat
          :translations="translations"
          :context-provider="contextProvider"
          list-placement="beside"
          @beside-list="listJoined = $event"
        >
          <template #actions>
            <!-- The conversation on the Assistant page, the drawer closed -->
            <Button
              v-if="router"
              icon="pi pi-external-link"
              severity="secondary"
              variant="text"
              size="small"
              class="!w-8 !h-8 shrink-0"
              :aria-label="t('agent.sidebar.openPage')"
              v-tooltip.bottom="{ value: t('agent.sidebar.openPage'), showDelay: 500 }"
              data-testid="agent-open-page"
              @click="openPage"
            />
            <Button
              class="!w-8 !h-8"
              icon="pi pi-times"
              severity="secondary"
              variant="text"
              size="small"
              :aria-label="t('general.label.close')"
              data-testid="agent-sidebar-close"
              @click="isVisible = false"
            />
          </template>
        </CAgentChat>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { routerKey } from 'vue-router'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { useRightSidebarResize } from '../../composables/useRightSidebarResize'
import CAgentChat from './CAgentChat.vue'
import { makeAgentChatTranslations } from './translations'
import CResizeHandle from '../CResizeHandle.vue'

defineProps({
  // Optional callable returning an object that gets passed as `context` to
  // agentExec on every send. Each webapp's App.vue supplies its own — at
  // minimum the current route's params; richer providers can also resolve
  // those IDs into named entities via app-local stores.
  contextProvider: {
    type: Function as unknown as () => () => Record<string, any> | undefined,
    default: null,
  },
})

const { t } = useI18n()
const translations = computed(() => makeAgentChatTranslations(t, 'agent.sidebar.'))

const agentStore = useAgentChatStore()
const rightSidebarStore = useRightSidebarStore()
// The conversation list's width, given up by the drawer while it is open.
const LIST_WIDTH = 280
const { drawerWidth, startDrawerResize } = useRightSidebarResize(440, {
  shared: true,
  beside: () => (listJoined.value ? LIST_WIDTH : 0),
})
// The conversation list is open against the drawer's start edge.
const listJoined = ref(false)

const isVisible = computed({
  get: () => rightSidebarStore.isOpen('agent'),
  set: value => (value ? rightSidebarStore.open('agent') : rightSidebarStore.close('agent')),
})

const router = inject(routerKey, null)

// The page shows the conversation the drawer had open, or a new chat.
function openPage() {
  isVisible.value = false
  router?.push({ path: '/assistant', state: { resume: false } })
}
</script>
