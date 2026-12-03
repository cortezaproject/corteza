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
      ref="host"
      class="right-sidebar flex flex-row"
      :style="{ width: `${drawerWidth}px` }"
      data-testid="messaging-sidebar"
    >
      <CResizeHandle @mousedown="startDrawerResize" />
      <div class="flex-1 flex flex-col min-w-0">
        <CMessagingThread
          :roomID="chat.activeRoomID"
          :show-list-toggle="!listShown"
          details-swap
          @toggle-list="toggleList"
        >
          <template #actions>
            <!-- The conversation on the Messaging page, the drawer closed -->
            <Button
              v-if="chat.activeRoomID && router"
              icon="pi pi-external-link"
              severity="secondary"
              variant="text"
              size="small"
              class="!w-8 !h-8 shrink-0"
              :aria-label="t('messaging.drawer.openPage')"
              v-tooltip.bottom="{ value: t('messaging.drawer.openPage'), showDelay: 500 }"
              data-testid="messaging-open-page"
              @click="openPage"
            />
            <Button
              class="!w-8 !h-8"
              icon="pi pi-times"
              severity="secondary"
              variant="text"
              size="small"
              :aria-label="t('general.label.close')"
              data-testid="messaging-sidebar-close"
              @click="isVisible = false"
            />
          </template>
        </CMessagingThread>
      </div>

      <!-- The person's conversations, beside the drawer and over the page -->
      <Teleport to="body">
        <Transition
          enter-active-class="transition duration-150 ease-out"
          enter-from-class="opacity-0 translate-x-2 rtl:-translate-x-2"
          leave-active-class="transition duration-100 ease-in"
          leave-to-class="opacity-0 translate-x-2 rtl:-translate-x-2"
        >
          <div
            v-if="listShown"
            class="messaging-list-panel fixed z-50 border border-surface rounded-xl overflow-hidden"
            :style="besideStyle"
            data-testid="messaging-list-panel"
          >
            <CMessagingRooms
              collapse-icon="pi pi-chevron-right"
              @select="onPick"
              @close="listOpen = false"
            />
          </div>
        </Transition>
      </Teleport>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { routerKey } from 'vue-router'
import { useChatStore } from '../../stores/useChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { useRightSidebarResize } from '../../composables/useRightSidebarResize'
import { usePageDirection } from '../../plugins/page-direction'
import { afterSlide } from '../../utils/slideEnd'
import CResizeHandle from '../CResizeHandle.vue'
import CMessagingRooms from './CMessagingRooms.vue'
import CMessagingThread from './CMessagingThread.vue'

// The messaging drawer: one conversation in the right sidebar, with the list
// of rooms and private conversations folding out beside it.
defineOptions({ name: 'CMessagingSidebar' })

const { t } = useI18n()
const chat = useChatStore()
const rightSidebarStore = useRightSidebarStore()
const { drawerWidth, startDrawerResize } = useRightSidebarResize(440, { shared: true })

const router = inject(routerKey, null)

function openPage() {
  const roomID = chat.activeRoomID
  isVisible.value = false
  router?.push({ path: `/messaging/${roomID}` })
}

const isVisible = computed({
  get: () => rightSidebarStore.isOpen('messaging'),
  set: value =>
    value ? rightSidebarStore.open('messaging') : rightSidebarStore.close('messaging'),
})

// --- The list beside the drawer ---

const host = ref<HTMLElement | null>(null)

// Beside the drawer the list needs this much window; with less it opens over
// the page and folds once a conversation is picked.
const ROOM_BESIDE = 1100
const LIST_WIDTH = 280
const LIST_GAP = 8
const roomBeside = () => typeof window !== 'undefined' && window.innerWidth >= ROOM_BESIDE

const listOpen = ref(false)
// The drawer slides in; the list waits for it to settle before measuring.
const besideReady = ref(false)
const listShown = computed(() => isVisible.value && listOpen.value && besideReady.value)

// The list sits on the drawer's start side: its left left to right, its
// right right to left.
const direction = usePageDirection()
const besideRect = ref({ top: 0, left: 0, right: 0, height: 0 })
const besideStyle = computed(() => {
  const r = besideRect.value
  const left =
    direction.value === 'rtl'
      ? Math.min(r.right + LIST_GAP, window.innerWidth - LIST_WIDTH - 8)
      : Math.max(8, r.left - LIST_WIDTH - LIST_GAP)
  return {
    top: `${r.top}px`,
    left: `${left}px`,
    height: `${r.height}px`,
    width: `${LIST_WIDTH}px`,
  }
})

function measure() {
  const r = host.value?.getBoundingClientRect()
  if (r) besideRect.value = { top: r.top, left: r.left, right: r.right, height: r.height }
}

function toggleList() {
  if (!listOpen.value) measure()
  listOpen.value = !listOpen.value
}

function onPick() {
  if (!roomBeside()) listOpen.value = false
}

function onResize() {
  if (!isVisible.value) return
  if (listOpen.value && !roomBeside() && chat.activeRoomID) listOpen.value = false
  measure()
}

let hostObserver: ResizeObserver | null = null
// Each opening's own count, so a slide that ends after the drawer closed or
// opened again places nothing.
let opening = 0

function settle() {
  hostObserver?.disconnect()
  hostObserver = null
  opening++
}

// Opened with nothing shown, the drawer starts on the conversation the store
// names; before the rooms have landed it waits for them.
const startPending = ref(false)

watch(
  () => chat.loaded,
  loaded => {
    if (!loaded || !startPending.value) return
    startPending.value = false
    if (!isVisible.value) return
    chat.openStart()
    if (chat.activeRoomID && !roomBeside()) listOpen.value = false
  },
)

// Opening shows the list when there is room for it, or nothing is picked yet.
watch(
  isVisible,
  async open => {
    settle()
    besideReady.value = false
    startPending.value = false
    if (!open) return
    if (!chat.loaded && !chat.loading) chat.loadRooms().catch(() => {})
    if (chat.loaded) chat.openStart()
    else if (!chat.activeRoomID) startPending.value = true
    listOpen.value = roomBeside() || !chat.activeRoomID
    await nextTick()
    if (typeof ResizeObserver !== 'undefined' && host.value) {
      hostObserver = new ResizeObserver(() => measure())
      hostObserver.observe(host.value)
    }
    const current = opening
    await afterSlide(host.value)
    if (current !== opening) return
    measure()
    besideReady.value = true
  },
  { immediate: true },
)

onMounted(() => window.addEventListener('resize', onResize))
onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  settle()
})
</script>

<style scoped>
/* The list beside the drawer, in the drawer's own surface and shadow. */
.messaging-list-panel {
  background-color: var(--p-content-background);
  box-shadow: var(--p-overlay-popover-shadow);
}
</style>
