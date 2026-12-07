<template>
  <div class="flex flex-col min-h-0 flex-1">
    <!-- Message list -->
    <div class="flex-1 p-4 overflow-y-auto flex flex-col gap-4" ref="chatContainer">
      <template v-if="visibleMessages.length > 0">
        <template v-for="(msg, index) in visibleMessages" :key="index">
          <!-- A day line where the day changes -->
          <div
            v-if="dayLines[index]"
            class="self-center text-xs text-muted-color"
            data-test-id="chat-day"
          >
            {{ dayLines[index] }}
          </div>
          <div
            class="flex flex-col gap-1"
            :class="msg.role === 'user' ? 'items-end' : 'items-start'"
            :data-chat-entry="msg.role"
          >
            <!-- A run that was stopped: a quiet line -->
            <div
              v-if="msg.role === 'notice' && msg.code === 'stopped'"
              class="flex items-center gap-1.5 px-1 text-sm text-muted-color"
              data-test-id="chat-stopped"
            >
              <i class="pi pi-stop-circle text-xs" aria-hidden="true" />
              {{ runLabels.stopped }}
            </div>
            <!-- A run that failed: what happened, and what to do next -->
            <CNotice
              v-else-if="msg.role === 'notice'"
              tone="negative"
              icon="pi pi-exclamation-triangle"
              class="max-w-[92%]"
              data-test-id="chat-failure"
            >
              <div class="flex flex-col gap-2">
                <span>{{ failureLabels.say(msg.code || 'failed', msg.detail || {}) }}</span>
                <div v-if="failureActions(msg, index).length" class="flex flex-wrap gap-2">
                  <Button
                    v-for="action in failureActions(msg, index)"
                    :key="action.key"
                    :label="action.label"
                    :icon="action.icon"
                    :severity="action.key === 'fix' ? undefined : 'secondary'"
                    outlined
                    size="small"
                    :data-test-id="`chat-failure-${action.key}`"
                    @click="action.run($event)"
                  />
                </div>
                <details v-if="msg.content" class="text-xs text-muted-color">
                  <summary class="cursor-pointer select-none">{{ failureLabels.details }}</summary>
                  <div class="mt-1 whitespace-pre-wrap break-words font-mono">
                    {{ msg.content }}
                  </div>
                </details>
              </div>
            </CNotice>
            <div
              v-else
              :ref="el => assignMsgRef(el, msg)"
              :class="[
                'px-3.5 py-2.5 rounded-2xl text-base leading-normal transition-all duration-200',
                msg.role === 'user'
                  ? 'max-w-[85%] rounded-ee-sm bg-primary text-primary-contrast break-words [overflow-wrap:anywhere]'
                  : 'chat-reply max-w-[92%] rounded-es-sm bg-emphasis text-color',
                msg.traceIndex !== undefined ? 'cursor-pointer' : '',
                msg.traceIndex !== undefined && ['agent', 'assistant'].includes(msg.role)
                  ? 'hover:shadow-md'
                  : '',
                selectedTraceIndex === msg.traceIndex &&
                msg.traceIndex !== undefined &&
                selectedTraceType === (msg.role === 'user' ? 'prompt' : 'response')
                  ? 'ring-2 ring-primary ring-offset-1'
                  : '',
              ]"
              @click="onBubbleClick(msg)"
            >
              <template v-if="['agent', 'assistant'].includes(msg.role)">
                <!-- What the reply did on the way, folded -->
                <details
                  v-if="shownTrail(msg).length"
                  class="chat-activity mb-2 rounded-lg border border-surface px-2.5 py-1.5 text-xs text-muted-color"
                  data-test-id="chat-activity"
                >
                  <summary class="cursor-pointer select-none font-medium">
                    {{ activitySummary(msg) }}
                  </summary>
                  <CChatTrail
                    :entries="shownTrail(msg)"
                    :describe="stepText"
                    class="mt-1.5 max-h-80 overflow-y-auto"
                  />
                </details>
                <CChatViews v-if="!hideViews && msg.views?.length" :views="msg.views" />
                <div
                  v-if="msg.content"
                  class="rt-content chat-md"
                  v-html="
                    linksInNewTab(withLinks(citeMarkers(renderMarkdown(msg.content), msg.sources)))
                  "
                  @click="onContentClick($event, index)"
                />
                <CChatSources
                  v-if="msg.sources?.length"
                  :ref="el => assignSourcesRef(el, index)"
                  :sources="msg.sources"
                />
              </template>
              <template v-else>
                <div
                  v-if="msg.content"
                  class="rt-content chat-md chat-md-own"
                  data-test-id="chat-own-message"
                  v-html="linksInNewTab(renderMarkdown(msg.content, { html: false }))"
                />
                <!-- The files the question was sent with -->
                <ul
                  v-if="msg.files?.length"
                  class="m-0 flex list-none flex-wrap justify-end gap-1.5 p-0"
                  :class="{ 'mt-2': msg.content }"
                  data-test-id="chat-own-files"
                >
                  <li v-for="f in msg.files" :key="f.attachmentID" class="max-w-full">
                    <button
                      type="button"
                      class="flex max-w-full items-center gap-1.5 rounded-border bg-white/15 px-2 py-1 text-start text-sm text-primary-contrast hover:bg-white/25"
                      :title="fileLabels.open(f.name)"
                      :aria-label="fileLabels.open(f.name)"
                      data-test-id="chat-own-file"
                      @click.stop="emit('open-file', f)"
                    >
                      <i class="pi pi-file shrink-0" aria-hidden="true" />
                      <span class="whitespace-normal break-words [overflow-wrap:anywhere]">
                        {{ f.name }}
                      </span>
                    </button>
                  </li>
                </ul>
              </template>
            </div>
            <div
              v-if="msg.createdAt || isReply(msg)"
              class="flex items-center gap-1 px-1 text-xs text-muted-color"
            >
              <!-- When it was written; a reply adds how long it took -->
              <span v-if="msg.createdAt" :title="fullTime(msg.createdAt)" data-test-id="chat-time">
                {{ shortTime(msg.createdAt) }}
                <template v-if="msg.activity?.durationMs !== undefined">
                  · {{ formatDuration(msg.activity.durationMs) }}
                </template>
              </span>
              <!-- Copy, and asking again -->
              <Button
                v-if="isReply(msg) && msg.content"
                icon="pi pi-ellipsis-h"
                severity="secondary"
                variant="text"
                size="small"
                class="!w-6 !h-6"
                :aria-label="runLabels.moreActions"
                aria-haspopup="true"
                data-test-id="chat-reply-menu"
                @click="openReplyMenu($event, index)"
              />
              <span v-if="copiedIndex === index" role="status" data-test-id="chat-copied">
                {{ runLabels.copied }}
              </span>
            </div>
          </div>
        </template>
      </template>

      <!-- Empty state -->
      <div
        v-else-if="!run"
        class="flex h-full items-center justify-center text-muted-color p-4 text-center text-sm flex-1"
      >
        <slot name="empty" />
      </div>

      <!-- The run going on: its steps, reasoning and reply as they happen -->
      <div v-if="run" class="flex flex-col items-start" data-test-id="chat-live">
        <div
          class="chat-reply max-w-[92%] px-3.5 py-2.5 rounded-2xl rounded-es-sm bg-emphasis text-color text-base leading-normal flex flex-col gap-2"
        >
          <div
            v-if="!hideThinking || !hideToolUsage"
            class="chat-activity rounded-lg border border-surface px-2.5 py-1.5 flex flex-col gap-1.5 text-xs text-muted-color"
            data-test-id="chat-activity-live"
          >
            <!-- Folded to the step and the time until clicked -->
            <button
              type="button"
              class="flex items-center gap-2 font-medium text-start cursor-pointer"
              :aria-expanded="liveOpen"
              data-test-id="chat-activity-toggle"
              @click="liveOpen = !liveOpen"
            >
              <i class="pi pi-spin pi-spinner text-xs shrink-0" />
              <span class="whitespace-normal break-words">
                {{ hideToolUsage ? runLabels.reasoning : runLabels.working }} · {{ elapsed }}
                <template v-if="!liveOpen && !hideToolUsage && runningStep">
                  · {{ runningStep }}
                </template>
              </span>
              <i
                :class="[
                  'pi text-[10px] shrink-0',
                  liveOpen ? 'pi-chevron-down' : 'pi-chevron-right',
                ]"
              />
            </button>
            <CChatTrail
              v-if="liveOpen && liveTrail.length"
              :entries="liveTrail"
              :describe="stepText"
              live
              class="max-h-60 overflow-y-auto"
            />
          </div>
          <div v-else class="flex items-center gap-2 text-muted-color" data-test-id="chat-status">
            <i class="pi pi-spin pi-spinner text-xs" />
            <span class="whitespace-normal break-words">
              {{ runLabels.working }} · {{ elapsed }}
            </span>
          </div>
          <CChatViews v-if="!hideViews && liveViews.length" :views="liveViews" />
          <!-- What it told the person before each tool call, where it was written -->
          <div
            v-for="(said, i) in liveSaid"
            :key="i"
            class="rt-content chat-md"
            data-test-id="chat-live-said"
            v-html="linksInNewTab(renderMarkdown(said))"
          />
          <div
            v-if="run.text"
            class="rt-content chat-md"
            v-html="linksInNewTab(withLinks(renderMarkdown(run.text)))"
          />
        </div>
      </div>

      <!-- Thinking bubble, for a chat that does not stream its runs -->
      <div v-else-if="executing" class="flex items-start">
        <div
          class="chat-reply bg-emphasis text-color shadow-sm p-3 rounded-xl flex items-center gap-2 text-base"
        >
          <ProgressSpinner style="width: 16px; height: 16px" strokeWidth="4" />
          <span class="text-muted-color">{{ thinkingLabel }}</span>
        </div>
      </div>
    </div>

    <Menu ref="replyMenu" :model="replyMenuItems" popup data-test-id="chat-reply-actions" />

    <!-- Anything that needs answering before the next message: an approval
         prompt, typically. Above the composer because it is a decision to
         make, not a turn that happened. -->
    <slot name="beforeComposer" />

    <!-- Input row -->
    <CChatComposer
      v-if="!readonly"
      ref="composerRef"
      :draft-key="draftKey"
      :placeholder="placeholder"
      :disabled="disabled || executing"
      :loading="executing"
      :stoppable="stoppable"
      :stop-label="runLabels.stop"
      :attachable="attachable"
      :files="files"
      :files-ready="filesReady"
      :attach-label="fileLabels.attach"
      :remove-label="fileLabels.remove"
      @send="submit"
      @stop="emit('stop')"
      @attach="emit('attach', $event)"
      @remove="emit('remove', $event)"
    />
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  defineAsyncComponent,
  inject,
  nextTick,
  onBeforeUnmount,
  ref,
  watch,
  type PropType,
} from 'vue'
import { routerKey } from 'vue-router'
import { renderMarkdown } from '@planetcrust/human-js'
import { linksInNewTab } from './chatLinks'
import { useI18n } from 'vue-i18n'
import { useLinkPreviews } from '../../composables/useLinkPreviews'
import { decorateLinks, internalLinks, linkKindKey } from '../../utils/links'
import Menu from 'primevue/menu'
import CNotice from '../CNotice.vue'
import CChatComposer, { type ComposerFile } from './CChatComposer.vue'
import CChatTrail from './CChatTrail.vue'
import CChatSources from './CChatSources.vue'
import { citeMarkers, type ChatSource } from './chatSources'
import type { ChatToolView } from '../chat-views/toolResult'
import {
  formatDuration,
  stepLabel,
  trailOf,
  viewsOf,
  type ChatActivity,
  type ChatFile,
  type ChatRun,
  type ChatStep,
  type ChatTrailEntry,
} from './chatRun'

const CChatViews = defineAsyncComponent(() => import('../chat-views/CChatViews.vue'))

interface ChatMessage {
  role: 'user' | 'agent' | 'assistant' | string
  content: string
  // The files a question was sent with.
  files?: ChatFile[]
  traceIndex?: number
  // The model's reasoning summary.
  thinking?: string
  // Its thoughts and tool calls in order.
  trail?: ChatTrailEntry[]
  // ISO time it was written.
  createdAt?: string
  // The steps a reply took and how long it took.
  activity?: ChatActivity
  // A notice's kind ("timeout", "stopped", ...) and what its wording needs.
  code?: string
  detail?: Record<string, string>
  // The knowledge a reply cites, numbered as its [n] markers.
  sources?: ChatSource[]
  // Its tool results the chat draws.
  views?: ChatToolView[]
}

export interface ChatRunLabels {
  reasoning: string
  stop: string
  working?: string
  workedFor?: (duration: string) => string
  steps?: (count: number) => string
  loadingTools?: string
  stepFailed?: string
  stepWaiting?: string
  today?: string
  yesterday?: string
  copy?: string
  copyPlain?: string
  askAgain?: string
  copied?: string
  moreActions?: string
  stopped?: string
}

// What a run that did not finish says, by its notice code, and what it offers.
export interface ChatFailureLabels {
  say: (code: string, detail: Record<string, string>) => string
  fix: (code: string) => string
  tryAgain: string
  newChat: string
  details: string
}

const defaultFailureLabels: ChatFailureLabels = {
  say: () => 'Something went wrong and the agent stopped.',
  fix: () => '',
  tryAgain: 'Try again',
  newChat: 'New chat',
  details: 'Details',
}

const defaultLabels: Required<ChatRunLabels> = {
  reasoning: 'Thinking',
  stop: 'Stop',
  working: 'Working',
  workedFor: (d: string) => `Worked for ${d}`,
  steps: (n: number) => (n === 1 ? '1 step' : `${n} steps`),
  loadingTools: 'Finding the tools for this',
  stepFailed: 'did not work',
  stepWaiting: 'waiting for your approval',
  today: 'Today',
  yesterday: 'Yesterday',
  copy: 'Copy',
  copyPlain: 'Copy as plain text',
  askAgain: 'Ask again',
  copied: 'Copied',
  moreActions: 'More actions',
  stopped: 'Stopped before finishing.',
}

const props = defineProps({
  // The composer keeps what is typed and not sent under this key (CChatComposer).
  draftKey: {
    type: String,
    default: '',
  },
  // Which conversation is shown; a new key is a conversation opened.
  conversationKey: {
    type: String,
    default: '',
  },
  messages: {
    type: Array as () => ChatMessage[],
    default: () => [],
  },
  executing: {
    type: Boolean,
    default: false,
  },
  readonly: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  placeholder: {
    type: String,
    default: '',
  },
  thinkingLabel: {
    type: String,
    default: 'Thinking...',
  },
  selectedTraceIndex: {
    type: Number,
    default: null,
  },
  selectedTraceType: {
    type: String as () => 'prompt' | 'response' | null,
    default: null,
  },
  // Offers Stop while a run is in flight.
  stoppable: {
    type: Boolean,
    default: false,
  },
  labels: {
    type: Object as () => ChatRunLabels,
    default: () => ({}),
  },
  // The run going on in this conversation, shown as it happens.
  run: {
    type: Object as () => ChatRun | null,
    default: null,
  },
  // Leave out the model's thinking.
  hideThinking: {
    type: Boolean,
    default: false,
  },
  // Leave out the tools the agent calls, their names included.
  // The chat draws none of the agent's results as views.
  hideViews: {
    type: Boolean,
    default: false,
  },
  hideToolUsage: {
    type: Boolean,
    default: false,
  },
  // Offers Ask again on the last reply, sent as `retry` with its question.
  retryable: {
    type: Boolean,
    default: false,
  },
  failure: {
    type: Object as () => ChatFailureLabels,
    default: () => ({}),
  },
  // Where each kind of failure can be fixed, by notice code; only for people
  // allowed to fix it.
  fixLinks: {
    type: Object as () => Record<string, string>,
    default: () => ({}),
  },
  // Offers files with a message: the host uploads what `attach` hands it and
  // shows them back through `files` (CChatComposer).
  attachable: {
    type: Boolean,
    default: false,
  },
  files: {
    type: Array as PropType<ComposerFile[]>,
    default: () => [],
  },
  filesReady: {
    type: Boolean,
    default: true,
  },
  fileLabels: {
    type: Object as PropType<{ attach: string; remove: string; open: (_name: string) => string }>,
    default: () => ({ attach: 'Attach files', remove: 'Remove', open: (name: string) => name }),
  },
})

const runLabels = computed<Required<ChatRunLabels>>(() => ({ ...defaultLabels, ...props.labels }))

const emit = defineEmits<{
  (_e: 'send', _input: string): void
  (_e: 'stop'): void
  (_e: 'retry', _question: string): void
  (_e: 'new-chat'): void
  (_e: 'trace-select', _traceIndex: number, _type: 'prompt' | 'response'): void
  (_e: 'attach', _files: File[]): void
  (_e: 'remove', _key: string): void
  // a file a question was sent with, to download
  (_e: 'open-file', _file: ChatFile): void
}>()

// Optional: a chat outside a routed app keeps native link behaviour.
const router = inject(routerKey, undefined)

const chatContainer = ref<HTMLElement | null>(null)
const chatMsgRefs = ref<Record<number, HTMLElement>>({})
const chatPromptRefs = ref<Record<number, HTMLElement>>({})

const visibleMessages = computed(() =>
  props.messages.filter(
    m =>
      m.role === 'notice' ||
      (['user', 'agent', 'assistant'].includes(m.role) &&
        (m.content || m.thinking || m.files?.length || (!props.hideViews && m.views?.length))),
  ),
)

const failureLabels = computed<ChatFailureLabels>(() => ({
  ...defaultFailureLabels,
  ...props.failure,
}))

// A failure that asks for a new conversation rather than another try.
const NEEDS_NEW_CHAT = ['budget', 'too_long']
// A failure another try cannot get past.
const NO_RETRY = ['guard_blocked', 'no_provider', 'provider_not_chosen', 'model_unavailable']

// What a failure offers: its fix in settings, another try, or a new chat.
function failureActions(msg: ChatMessage, index: number) {
  const code = msg.code || 'failed'
  const actions: { key: string; label: string; icon?: string; run: (e: Event) => void }[] = []
  const fix = props.fixLinks[code] && failureLabels.value.fix(code)
  if (fix) {
    const href = props.fixLinks[code]
    actions.push({ key: 'fix', label: fix, run: e => openLink(e, href) })
  }
  const last = index === visibleMessages.value.length - 1
  const question = questionBefore(index)
  if (NEEDS_NEW_CHAT.includes(code)) {
    actions.push({
      key: 'new',
      label: failureLabels.value.newChat,
      icon: 'pi pi-plus',
      run: () => emit('new-chat'),
    })
  } else if (
    props.retryable &&
    last &&
    question &&
    !NO_RETRY.includes(code) &&
    !props.executing &&
    !props.run
  ) {
    actions.push({
      key: 'retry',
      label: failureLabels.value.tryAgain,
      icon: 'pi pi-refresh',
      run: () => emit('retry', question),
    })
  }
  return actions
}

// A settings screen of this app, in a new tab beside the chat.
function openLink(_event: Event, href: string) {
  window.open(router ? router.resolve(href).href : href, '_blank', 'noopener')
}

// The sources of each reply, by its place in the list, so a marker in its
// text opens the passage it names.
const sourcesRefs: Record<number, any> = {}

function assignSourcesRef(el: any, index: number) {
  if (el) sourcesRefs[index] = el
  else delete sourcesRefs[index]
}

// A citation marker in a reply opens the passage it names.
function onContentClick(event: MouseEvent, index: number) {
  const cite = (event.target as HTMLElement)?.closest?.('[data-cite]')
  if (cite) {
    event.stopPropagation()
    sourcesRefs[index]?.open(event, Number(cite.getAttribute('data-cite')))
    return
  }
}

function assignMsgRef(el: any, msg: ChatMessage) {
  if (msg.traceIndex === undefined) return
  if (msg.role === 'user') {
    chatPromptRefs.value[msg.traceIndex] = el
  } else {
    chatMsgRefs.value[msg.traceIndex] = el
  }
}

function onBubbleClick(msg: ChatMessage) {
  if (msg.traceIndex === undefined) return
  const type = msg.role === 'user' ? 'prompt' : 'response'
  emit('trace-select', msg.traceIndex, type)
}

function isReply(msg: ChatMessage): boolean {
  return msg.role === 'agent' || msg.role === 'assistant'
}

// The reply menu: one menu, filled for the reply it was opened on.
const replyMenu = ref<any>(null)
const menuIndex = ref(-1)
const copiedIndex = ref(-1)
let copiedTimer: ReturnType<typeof setTimeout> | null = null

function openReplyMenu(event: Event, index: number) {
  menuIndex.value = index
  replyMenu.value?.toggle(event)
}

// The question a reply answers: the last of yours before it.
function questionBefore(index: number): string {
  for (let i = index - 1; i >= 0; i--) {
    const m = visibleMessages.value[i]
    if (m.role === 'user') return m.content
  }
  return ''
}

const replyMenuItems = computed(() => {
  const index = menuIndex.value
  const msg = visibleMessages.value[index]
  if (!msg) return []
  const items: any[] = [
    { label: runLabels.value.copy, icon: 'pi pi-copy', command: () => copy(index, msg.content) },
    {
      label: runLabels.value.copyPlain,
      icon: 'pi pi-align-left',
      command: () => copy(index, plainText(msg.content)),
    },
  ]
  const question = questionBefore(index)
  const last = index === visibleMessages.value.length - 1
  if (props.retryable && last && question && !props.executing && !props.run) {
    items.push({
      label: runLabels.value.askAgain,
      icon: 'pi pi-refresh',
      command: () => emit('retry', question),
    })
  }
  return items
})

async function copy(index: number, text: string) {
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    return
  }
  copiedIndex.value = index
  if (copiedTimer) clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => (copiedIndex.value = -1), 2000)
}

// A reply's text without its Markdown: paragraphs and list items on lines of
// their own, list items marked with a bullet.
function plainText(markdown: string): string {
  const html = renderMarkdown(markdown)
    .replace(/<li[^>]*>/gi, '$&• ')
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/(p|li|h[1-6]|pre|blockquote|tr|div)>/gi, '$&\n')
  const el = document.createElement('div')
  el.innerHTML = html
  return (el.textContent || '').replace(/\n{3,}/g, '\n\n').trim()
}

function submit(input: string) {
  if (
    (!input.trim() && !(props.attachable && props.files.length)) ||
    props.executing ||
    props.disabled
  )
    return
  emit('send', input)
}

async function scrollToBottom() {
  await nextTick()
  if (chatContainer.value) {
    chatContainer.value.scrollTop = chatContainer.value.scrollHeight
  }
}

// The newest message, with the day line above it, at the top of the view;
// one shorter than the view ends at the bottom.
async function scrollToNewest() {
  await nextTick()
  const box = chatContainer.value
  if (!box) return
  const entries = box.querySelectorAll('[data-chat-entry]:not([data-chat-entry="notice"])')
  let el = entries[entries.length - 1] as HTMLElement | undefined
  if (!el) return scrollToBottom()
  const day = el.previousElementSibling as HTMLElement | null
  if (day?.matches('[data-test-id="chat-day"]')) el = day
  const pad = parseFloat(getComputedStyle(box).paddingTop) || 0
  box.scrollTop =
    el.getBoundingClientRect().top - box.getBoundingClientRect().top + box.scrollTop - pad
}

// A conversation opened shows its newest message from the start; what
// arrives in an open one, and a run going on, follow at the bottom.
let shown = { key: '', count: 0 }
watch(
  () => [props.conversationKey, visibleMessages.value.length] as const,
  ([key, count]) => {
    const live = props.executing || !!props.run
    const opened = key !== shown.key || (shown.count === 0 && !live)
    const grew = count !== shown.count
    shown = { key, count }
    if (!count) return
    if (opened && !live) scrollToNewest()
    else if (opened || grew) scrollToBottom()
  },
  { immediate: true },
)

// Keep the run in view when it starts.
watch(
  () => props.executing || !!props.run,
  on => {
    if (on) scrollToBottom()
  },
)

// Scroll to the relevant bubble when trace selection changes
watch(
  () => [props.selectedTraceIndex, props.selectedTraceType],
  ([idx, type]) => {
    if (idx === null || idx === undefined) return
    nextTick(() => {
      const refs = type === 'prompt' ? chatPromptRefs : chatMsgRefs
      const el = refs.value[idx as number]
      if (el) el.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
    })
  },
)

// A clock for the run's timer, ticking only while a run is shown.
const now = ref(Date.now())
let ticker: ReturnType<typeof setInterval> | null = null
watch(
  () => !!props.run,
  on => {
    if (ticker) clearInterval(ticker)
    ticker = null
    if (on) {
      now.value = Date.now()
      ticker = setInterval(() => (now.value = Date.now()), 1000)
    }
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  if (ticker) clearInterval(ticker)
  if (copiedTimer) clearTimeout(copiedTimer)
})

// How long the run has been going, as m:ss.
const elapsed = computed(() => {
  if (!props.run) return ''
  const s = Math.max(0, Math.floor((now.value - props.run.startedAt) / 1000))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
})

// The step the run is on, if any.
const runningStep = computed(() => {
  const open = [...(props.run?.steps || [])].reverse().find(s => s.status === 'running')
  return open ? stepText(open) : ''
})

// The live block's steps and reasoning, open once clicked; each run starts folded.
const liveOpen = ref(false)
watch(
  () => props.run,
  (run, before) => {
    if (run !== before) liveOpen.value = false
  },
)

function stepText(step: ChatStep): string {
  const name = stepLabel(step, runLabels.value.loadingTools)
  if (step.status === 'failed') return `${name} — ${runLabels.value.stepFailed}`
  if (step.status === 'waiting') return `${name} — ${runLabels.value.stepWaiting}`
  return name
}

// The entries of a trail the agent's settings let the chat show.
function shownOf(entries: ChatTrailEntry[]): ChatTrailEntry[] {
  return entries.filter(e =>
    e.kind === 'step' ? !props.hideToolUsage : !props.hideThinking && !!e.text.trim(),
  )
}

// What a finished reply did on the way, as far as it is shown.
function shownTrail(msg: ChatMessage): ChatTrailEntry[] {
  return shownOf(trailOf(msg))
}

// What the run going on has done so far, as far as it is shown; what it said
// stays in the bubble instead.
const liveTrail = computed(() =>
  shownOf((props.run?.trail || []).filter(e => e.kind !== 'thought' || !e.said)),
)

// Links into @Human in the replies, drawn as chips once the server has named
// them for this reader; they still open beside the chat.
const { t: tLink, te: teLink } = useI18n()
const { nameLinks, linkPreview } = useLinkPreviews()
const origin = typeof window === 'undefined' ? '' : window.location.origin

function kindWord(kind: string): string {
  const key = linkKindKey(kind)
  return teLink(key) ? tLink(key) : tLink('messaging.links.kinds.other')
}

function withLinks(html: string): string {
  return decorateLinks(html, origin, linkPreview, kindWord)
}

watch(
  () => props.messages.filter(m => ['agent', 'assistant'].includes(m.role)).map(m => m.content),
  replies => nameLinks(replies.flatMap(text => internalLinks(renderMarkdown(text || ''), origin))),
  { immediate: true },
)

// What the run going on has drawn so far.
const liveViews = computed(() => viewsOf(props.run?.steps || []))

// What the run going on said before its tool calls, as far as it is shown.
const liveSaid = computed(() =>
  props.hideThinking
    ? []
    : (props.run?.trail || []).flatMap(e => (e.kind === 'thought' && e.said ? [e.text] : [])),
)

// "Worked for 38s · 3 steps", or what of it is known.
function activitySummary(msg: ChatMessage): string {
  const parts: string[] = []
  const ms = msg.activity?.durationMs
  parts.push(
    ms !== undefined ? runLabels.value.workedFor(formatDuration(ms)) : runLabels.value.reasoning,
  )
  const n = props.hideToolUsage ? 0 : msg.activity?.steps?.length || 0
  if (n) parts.push(runLabels.value.steps(n))
  return parts.join(' · ')
}

function shortTime(iso: string): string {
  return new Date(iso).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })
}

function fullTime(iso: string): string {
  return new Date(iso).toLocaleString()
}

function dayOf(iso: string): string {
  return new Date(iso).toDateString()
}

// A day line before the first message with a time, and wherever the day
// changes after it; by message index.
const dayLines = computed(() => {
  const out: Record<number, string> = {}
  let last = ''
  visibleMessages.value.forEach((m, i) => {
    if (!m.createdAt) return
    const day = dayOf(m.createdAt)
    if (day !== last) out[i] = dayLabel(m.createdAt)
    last = day
  })
  return out
})

function dayLabel(iso: string): string {
  const day = new Date(iso)
  const today = new Date()
  const yesterday = new Date(today.getTime() - 86400000)
  if (day.toDateString() === today.toDateString()) return runLabels.value.today
  if (day.toDateString() === yesterday.toDateString()) return runLabels.value.yesterday
  return day.toLocaleDateString([], {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    ...(day.getFullYear() !== today.getFullYear() ? { year: 'numeric' } : {}),
  })
}

// Follow a run as it writes, unless the person has scrolled up to read.
watch(
  () =>
    props.run
      ? `${props.run.text.length}:${props.run.reasoning.length}:${props.run.steps.length}`
      : '',
  key => {
    const el = chatContainer.value
    if (key && el && el.scrollHeight - el.scrollTop - el.clientHeight < 120) scrollToBottom()
  },
)

const composerRef = ref<InstanceType<typeof CChatComposer> | null>(null)
const focus = () => composerRef.value?.focus()

defineExpose({ scrollToBottom, focus })
</script>

<style scoped>
/* Markdown at chat size: the shared rich-text styles are made for documents. */
.chat-md {
  line-height: 1.55;
  overflow-wrap: anywhere;
}
.chat-md :deep(p) {
  margin: 0 0 0.5rem !important;
}
.chat-md :deep(> :last-child) {
  margin-bottom: 0 !important;
}
.chat-md :deep(h1),
.chat-md :deep(h2),
.chat-md :deep(h3),
.chat-md :deep(h4),
.chat-md :deep(h5),
.chat-md :deep(h6) {
  font-size: 1rem;
  font-weight: 600;
  line-height: 1.3;
  margin: 0.875rem 0 0.375rem;
}
.chat-md :deep(ul),
.chat-md :deep(ol) {
  margin: 0 0 0.5rem !important;
  padding-inline-start: 1.25rem;
}
.chat-md :deep(li) {
  margin: 0.125rem 0;
}
.chat-md :deep(table) {
  margin: 0.25rem 0 0.625rem;
  font-size: 0.8125rem;
}
.chat-md :deep(table th),
.chat-md :deep(table td) {
  border: 0;
  border-bottom: 1px solid var(--p-content-border-color);
  padding: 0.375rem 0.5rem;
}
.chat-md :deep(table th) {
  background: none;
  font-weight: 600;
}
.chat-md :deep(code) {
  font-family: ui-monospace, Menlo, monospace;
  font-size: 0.8125rem;
  padding: 0.0625rem 0.3125rem;
  border-radius: 0.25rem;
}
.chat-md :deep(pre) {
  margin: 0 0 0.5rem;
  padding: 0.5rem 0.75rem;
  font-size: 0.8125rem;
}
.chat-md :deep(blockquote) {
  margin: 0 0 0.5rem;
  padding: 0.5rem 0.625rem;
  border-inline-start: 0;
  border-radius: 0.5rem;
  background: color-mix(in srgb, var(--p-primary-color) 10%, transparent);
  font-size: 0.8125rem;
  font-style: normal;
}
.chat-md :deep(a) {
  text-underline-offset: 2px;
}
/* A reply's mark on the passage it cites. */
.chat-md :deep(.chat-cite) {
  margin-inline-start: 2px;
  padding: 0 0.3rem;
  border-radius: 0.25rem;
  background: var(--p-content-hover-background);
  color: var(--p-primary-color);
  font-size: 0.6875rem;
  font-weight: 600;
  line-height: 1.2;
  vertical-align: super;
  cursor: pointer;
}
/* Markdown on the primary colour of one's own message. */
.chat-md-own :deep(a),
.chat-md-own :deep(a:hover),
.chat-md-own :deep(code),
.chat-md-own :deep(pre) {
  color: inherit;
}
.chat-md-own :deep(code),
.chat-md-own :deep(pre),
.chat-md-own :deep(blockquote) {
  background: color-mix(in srgb, currentColor 15%, transparent);
}
</style>
