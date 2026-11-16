<template>
  <div class="relative flex min-h-0 flex-1 flex-col" data-testid="messaging-thread">
    <!-- Header: the conversation and who is in it; in the element `headerTo`
         names (the shell's topbar title) when given -->
    <Teleport :to="headerTo || 'body'" :disabled="!headerTo" defer>
      <div
        :class="
          headerTo
            ? 'flex items-center gap-3 min-w-0'
            : 'flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0'
        "
      >
        <!-- Brings the folded list back -->
        <Button
          v-if="showListToggle"
          icon="pi pi-bars"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!w-8 !h-8 shrink-0"
          :aria-label="t('messaging.list.show')"
          :aria-expanded="false"
          v-tooltip.bottom="{ value: t('messaging.list.show'), showDelay: 500 }"
          data-testid="messaging-list-toggle"
          @click="emit('toggle-list')"
        />
        <CIconTile
          v-bind="RESOURCE_KINDS['system:chat-room']"
          :icon="room && !direct ? 'pi pi-hashtag' : RESOURCE_KINDS['system:chat-room'].icon"
          tile="soft"
          :size="headerTo ? 'md' : 'sm'"
        />
        <div class="flex-1 min-w-0" data-testid="messaging-thread-title">
          <span
            :class="
              headerTo
                ? 'block max-w-2xl whitespace-normal break-words text-lg font-semibold leading-tight text-color'
                : 'text-item-title block'
            "
          >
            {{ room ? title : t('messaging.title') }}
          </span>
          <span v-if="room" class="text-caption block">
            {{ t('messaging.thread.people', { count: room.members?.length || 0 }) }}
          </span>
        </div>
        <Button
          v-if="room && !toolsTo"
          icon="pi pi-info-circle"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!w-8 !h-8 shrink-0"
          :aria-label="t('messaging.details.open')"
          v-tooltip.bottom="{ value: t('messaging.details.open'), showDelay: 500 }"
          data-testid="messaging-details"
          @click="detailsOpen = true"
        />
        <slot name="actions" />
      </div>
    </Teleport>

    <!-- The way to the conversation's details, among the host's tools -->
    <Teleport v-if="toolsTo && room" :to="toolsTo" defer>
      <Button
        :label="t(direct ? 'messaging.details.directInfo' : 'messaging.details.roomInfo')"
        icon="pi pi-info-circle"
        severity="secondary"
        outlined
        size="small"
        data-testid="messaging-details"
        @click="detailsOpen = true"
      />
    </Teleport>

    <!-- Nothing picked, or the pick is not one of the person's conversations -->
    <div v-if="!room" class="flex flex-1 flex-col items-center justify-center p-6">
      <CLoadingState v-if="roomID && !chat.loaded" size="sm" />
      <CEmptyState v-else bare>
        {{ t('messaging.thread.none') }}
        <template #action>
          <Button
            :label="t('messaging.new.action')"
            icon="pi pi-plus"
            severity="secondary"
            outlined
            size="small"
            data-testid="messaging-thread-new"
            @click="newOpen = true"
          />
        </template>
      </CEmptyState>
    </div>

    <template v-else>
      <div
        ref="scroller"
        class="flex-1 min-h-0 overflow-y-auto px-3 py-2"
        data-testid="messaging-messages"
        @scroll.passive="onScroll"
      >
        <CLoadingState v-if="!th?.loaded && !th?.failed" size="sm" />
        <CErrorState v-else-if="!th?.loaded" bare retry @retry="load" />
        <template v-else>
          <div v-if="th.cursor" class="flex h-6 items-center justify-center">
            <i v-if="th.loading" class="pi pi-spin pi-spinner text-xs text-muted-color" />
          </div>
          <div v-else class="py-2 text-center text-caption">
            {{ t(rows.length ? 'messaging.thread.start' : 'messaging.thread.empty') }}
          </div>

          <template v-for="row in rows" :key="row.key">
            <div v-if="row.day" class="py-2 text-center text-caption">
              {{ row.day }}
            </div>
            <!-- A run of one person's messages names them once; the ones
                 after it show their time at the end of the row on hover -->
            <div
              class="group flex items-start gap-2.5 rounded-border px-1.5 hover:bg-emphasis"
              :class="[
                row.grouped ? 'py-0.5' : 'pt-1.5 pb-0.5 mt-1.5',
                row.pending ? 'opacity-60' : '',
              ]"
              :data-grouped="row.grouped || undefined"
              data-testid="messaging-message"
            >
              <span v-if="row.grouped" class="w-[34px] shrink-0" aria-hidden="true" />
              <CUserAvatar v-else :userID="row.createdBy" size="md" tooltip="" :lift="false" />
              <div class="min-w-0 flex-1">
                <div v-if="!row.grouped" class="flex flex-wrap items-baseline gap-x-2">
                  <span class="text-sm font-semibold" :class="row.mine ? 'text-primary' : ''">
                    {{ row.author }}
                  </span>
                  <time class="text-caption" :datetime="row.createdAt">
                    {{ row.time }}
                  </time>
                </div>
                <!-- Rich text the server has made safe; sanitised here again -->
                <div
                  class="message-body rt-content text-sm break-words [overflow-wrap:anywhere]"
                  v-html="row.html"
                />
                <div
                  v-if="row.failed"
                  class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-red-600"
                  role="alert"
                  data-testid="messaging-message-failed"
                >
                  <span>{{ t('messaging.thread.notSent') }}</span>
                  <Button
                    :label="t('general.tryAgain')"
                    severity="secondary"
                    variant="text"
                    size="small"
                    @click="retry(row)"
                  />
                  <Button
                    :label="t('messaging.thread.discard')"
                    severity="secondary"
                    variant="text"
                    size="small"
                    @click="chat.discard(roomID, row.key)"
                  />
                </div>
              </div>
              <time
                v-if="row.grouped"
                class="shrink-0 self-center text-caption opacity-0 group-hover:opacity-100"
                :datetime="row.createdAt"
              >
                {{ row.time }}
              </time>
            </div>
          </template>
        </template>
      </div>

      <CChatComposer
        inline
        :placeholder="t('messaging.thread.placeholder', { name: title })"
        :disabled="!th?.loaded"
        @send="send"
      />
    </template>

    <CMessagingRoomDialog v-model:visible="detailsOpen" :roomID="roomID" />
    <CMessagingNewDialog v-if="newOpen" v-model:visible="newOpen" />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { sanitizeHtml } from '@planetcrust/human-js'
import { useChatStore } from '../../stores/useChatStore'
import { useUserStore } from '../../stores/useUserStore'
import { userDisplayName } from '../../utils/avatars'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import CChatComposer from '../agent/CChatComposer.vue'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import CIconTile from '../card/CIconTile.vue'
import CEmptyState from '../CEmptyState.vue'
import CErrorState from '../CErrorState.vue'
import CLoadingState from '../CLoadingState.vue'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import CMessagingRoomDialog from './CMessagingRoomDialog.vue'
import { dayKey, dayOf, isDirect, roomTitle, textToHTML } from './rooms'

// One conversation: its header, its messages oldest first as flat rows, and
// the box to write in. It opens at the newest message, fetches older ones as
// the reader scrolls up, and counts what is on screen as read.
defineOptions({ name: 'CMessagingThread' })

const props = defineProps({
  roomID: {
    type: String,
    default: '',
  },
  // A selector the header is drawn in instead of above the messages.
  headerTo: {
    type: String,
    default: '',
  },
  // A selector the details button is drawn in, labelled, instead of in the
  // header (the shell's topbar tools).
  toolsTo: {
    type: String,
    default: '',
  },
  // Offers ☰ in the header, for a host whose list is folded away.
  showListToggle: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits<{ (_e: 'toggle-list'): void }>()

const { t, locale } = useI18n()
const chat = useChatStore()
const users = useUserStore()
const $Auth = inject<any>('$Auth', null)
const me = computed(() => String($Auth?.user?.userID || ''))

const room = computed(() => (props.roomID ? chat.findRoom(props.roomID) : undefined))
const direct = computed(() => isDirect(room.value))
const th = computed(() => (props.roomID ? chat.threads[props.roomID] : undefined))
const title = computed(
  () =>
    roomTitle(room.value, me.value, users.findByID, t('messaging.list.onlyYou')) ||
    t('messaging.list.unnamed'),
)

const detailsOpen = ref(false)
const newOpen = ref(false)

// --- Rows ---

const timeFormat = computed(
  () => new Intl.DateTimeFormat(locale.value, { hour: '2-digit', minute: '2-digit' }),
)
const dayFormat = computed(
  () => new Intl.DateTimeFormat(locale.value, { weekday: 'long', day: 'numeric', month: 'long' }),
)

function dayLabel(iso: string): string {
  const day = dayOf(iso)
  if (day === 'today') return t('messaging.thread.today')
  if (day === 'yesterday') return t('messaging.thread.yesterday')
  return dayFormat.value.format(new Date(iso))
}

// Messages one person writes this soon after each other read as one run.
const RUN_MS = 5 * 60000

const rows = computed(() => {
  let lastDay = ''
  let before: any = null
  return (th.value?.messages || []).map((m: any) => {
    const day = dayKey(m.createdAt)
    const newDay = day !== lastDay
    lastDay = day
    const mine = String(m.createdBy) === me.value
    const grouped =
      !newDay &&
      !!before &&
      String(before.createdBy) === String(m.createdBy) &&
      Math.abs(new Date(m.createdAt).getTime() - new Date(before.createdAt).getTime()) < RUN_MS
    before = m
    return {
      grouped,
      key: String(m.messageID),
      day: newDay && m.createdAt ? dayLabel(m.createdAt) : '',
      createdBy: String(m.createdBy),
      createdAt: m.createdAt,
      mine,
      author: mine
        ? t('messaging.you')
        : userDisplayName(users.findByID(String(m.createdBy))) || t('messaging.details.unknown'),
      time: m.createdAt ? timeFormat.value.format(new Date(m.createdAt)) : '',
      body: m.body,
      html: sanitizeHtml(String(m.body || '')),
      pending: !!m.pending,
      failed: !!m.failed,
    }
  })
})

// The people who wrote here, fetched when the shell has not cached them.
watch(
  () => [...new Set((th.value?.messages || []).map((m: any) => String(m.createdBy)))].join(),
  ids => {
    if (!ids) return
    Promise.resolve()
      .then(() => users.resolveUsers(ids.split(',')))
      .catch(() => {})
  },
  { immediate: true },
)

// --- Scrolling ---

const scroller = ref<HTMLElement | null>(null)

// Within this many pixels of the end, a new message keeps the reader there.
const NEAR_END = 120
// This close to the top, the page before is fetched.
const NEAR_START = 160

let atEnd = true

function toEnd() {
  nextTick(() => {
    const el = scroller.value
    if (el) el.scrollTop = el.scrollHeight
    atEnd = true
  })
}

async function older() {
  const el = scroller.value
  const state = th.value
  if (!el || !state?.cursor || state.loading) return
  const fromEnd = el.scrollHeight - el.scrollTop
  try {
    await chat.loadOlder(props.roomID)
  } catch {
    return
  }
  // The reader stays on the message they were looking at.
  await nextTick()
  if (scroller.value) scroller.value.scrollTop = scroller.value.scrollHeight - fromEnd
}

function onScroll() {
  const el = scroller.value
  if (!el) return
  atEnd = el.scrollHeight - el.scrollTop - el.clientHeight < NEAR_END
  if (el.scrollTop < NEAR_START) older()
}

// A message landing at the end is followed when the reader is already there,
// or wrote it.
watch(
  () => th.value?.messages.at(-1)?.messageID,
  (id, before) => {
    if (!id || id === before) return
    const last = th.value?.messages.at(-1)
    if (atEnd || String(last?.createdBy) === me.value) toEnd()
  },
)

// --- The room on screen ---

let release: (() => void) | null = null

async function load() {
  const roomID = props.roomID
  try {
    await chat.loadLatest(roomID)
  } catch {
    return
  }
  if (roomID === props.roomID) toEnd()
}

watch(
  () => (room.value ? props.roomID : ''),
  roomID => {
    release?.()
    release = null
    detailsOpen.value = false
    if (!roomID) return
    const state = chat.thread(roomID)
    release = chat.watch(roomID)
    if (state.loaded) toEnd()
    else load()
  },
  { immediate: true },
)

// Coming back to the tab reads what arrived meanwhile.
function onVisible() {
  if (document.visibilityState === 'visible' && room.value) chat.markRead(props.roomID)
}

onMounted(() => document.addEventListener('visibilitychange', onVisible))
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisible)
  release?.()
})

// --- Writing ---

function post(body: string) {
  // A message that fails stays on screen, marked, with Try again.
  chat.post(props.roomID, body).catch(() => {})
  toEnd()
}

const send = (text: string) => post(textToHTML(text))

function retry(row: { key: string; body: string }) {
  chat.discard(props.roomID, row.key)
  post(row.body)
}
</script>

<style scoped>
/* A message is a line of chat, not a document: its paragraphs sit close. */
.message-body :deep(p) {
  margin: 0;
}
.message-body :deep(p + p) {
  margin-top: 0.25rem;
}
</style>
