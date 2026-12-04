<template>
  <div data-testid="messaging-assistant-card" :data-status="reply.status">
    <!-- Named like any message in the thread -->
    <div class="flex flex-wrap items-baseline gap-x-2" data-testid="messaging-assistant-header">
      <span class="text-base font-semibold whitespace-normal break-words">{{ reply.name }}</span>
      <span class="text-caption">
        <time v-if="time" :datetime="createdAt">{{ time }}</time>
        <template v-if="askedBy">
          · {{ t('messaging.assistant.askedBy', { name: askedBy }) }}
        </template>
      </span>
    </div>

    <div
      class="assistant-box mt-1 flex flex-col gap-1.5 rounded-border px-3 py-2 text-base"
      data-testid="messaging-assistant-box"
    >
      <!-- Working: the step it is on, in one line that opens them all -->
      <template v-if="working">
        <button
          v-if="entries.length"
          type="button"
          class="assistant-summary flex items-center gap-1.5 self-start rounded-border border border-surface px-2 py-0.5 text-start text-xs text-muted-color"
          :aria-expanded="open"
          data-testid="messaging-assistant-working"
          @click="open = !open"
        >
          <i class="pi pi-spin pi-spinner shrink-0 text-xs" aria-hidden="true" />
          <span class="whitespace-normal break-words" role="status">
            <span class="font-medium text-color" data-testid="messaging-assistant-current">
              {{ current }}
            </span>
            · {{ t('messaging.assistant.steps', { count: entries.length }, entries.length) }} ·
            {{ elapsed }}
          </span>
          <i
            :class="['pi shrink-0 text-[10px]', open ? 'pi-chevron-down' : 'pi-chevron-right']"
            aria-hidden="true"
          />
        </button>
        <div
          v-else
          class="flex items-center gap-1.5 text-caption"
          role="status"
          data-testid="messaging-assistant-working"
        >
          <i class="pi pi-spin pi-spinner text-xs" aria-hidden="true" />
          {{ t('messaging.assistant.working', { time: elapsed }) }}
        </div>
        <div
          v-if="open && entries.length"
          ref="list"
          class="assistant-steps rounded-border border border-surface px-2.5 py-2 text-xs"
          data-testid="messaging-assistant-steps"
        >
          <CChatTrail :entries="entries" live :describe="stepText" />
        </div>
        <CChatViews v-if="views.length" :views="views" />
      </template>

      <template v-else>
        <!-- "Worked for 9s · 4 steps", which opens the steps -->
        <button
          v-if="entries.length"
          type="button"
          class="assistant-summary flex items-center gap-1.5 self-start rounded-border border border-surface px-2 py-0.5 text-start text-xs text-muted-color"
          :aria-expanded="open"
          data-testid="messaging-assistant-summary"
          @click="open = !open"
        >
          {{ summary }}
          <i
            :class="['pi shrink-0 text-[10px]', open ? 'pi-chevron-down' : 'pi-chevron-right']"
            aria-hidden="true"
          />
        </button>
        <span v-else-if="!failed && reply.durationMs" class="text-caption">{{ summary }}</span>
        <div
          v-if="open && entries.length"
          class="assistant-steps rounded-border border border-surface px-2.5 py-2 text-xs"
          data-testid="messaging-assistant-steps"
        >
          <CChatTrail :entries="entries" :describe="stepText" />
        </div>

        <CChatViews v-if="!failed && views.length" :views="views" />
        <p
          v-if="failed"
          class="m-0 flex items-start gap-1.5 text-muted-color"
          role="status"
          data-testid="messaging-assistant-failed"
        >
          <i class="pi pi-exclamation-circle mt-0.5 text-xs" aria-hidden="true" />
          <span class="whitespace-normal break-words">{{ failedText }}</span>
        </p>
        <!-- Markdown, rendered here with no HTML, picture or class of its own -->
        <div
          v-else-if="answer || !views.length"
          class="assistant-answer rt-content break-words"
          data-testid="messaging-assistant-answer"
          v-html="answer"
          @click="emit('link', $event)"
        />
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { renderMarkdown } from '@planetcrust/human-js'
import CChatTrail from '../agent/CChatTrail.vue'
import { formatDuration, stepLabel, type ChatStep, type ChatTrailEntry } from '../agent/chatRun'
import { htmlToText } from './rooms'
import { CHAT_VIEWS } from '../chat-views/chatViews'
import type { ChatToolView } from '../chat-views/toolResult'

const CChatViews = defineAsyncComponent(() => import('../chat-views/CChatViews.vue'))

// An assistant's answer in a conversation: who answered and who asked, the
// step it is on while it works, then the answer; either way its steps are
// folded behind one line that opens them all, and the results it drew as
// views sit above the answer. A run that failed says why instead.
defineOptions({ name: 'CMessagingAssistantCard' })

const props = defineProps<{
  // The message's `meta.assistant`, as the server sent it.
  reply: {
    name: string
    status: string
    reason?: string
    steps?: { tool: string; title?: string; status: string }[]
    // The results it drew, in the order their calls ended.
    views?: { resource: string; data?: unknown; result: string }[]
    durationMs?: number
  }
  // The answer as the message holds it: Markdown kept as text.
  body?: string
  // Who called on it, as the reader may see them.
  askedBy?: string
  createdAt?: string
  time?: string
}>()

const emit = defineEmits<{ (_e: 'link', _event: MouseEvent): void }>()

const { t } = useI18n()

const working = computed(() => props.reply.status === 'working')
const failed = computed(() => props.reply.status === 'failed')
const open = ref(false)

const entries = computed<ChatTrailEntry[]>(() =>
  (props.reply.steps || []).map(s => ({
    kind: 'step',
    step: { tool: s.tool, title: s.title, status: s.status } as ChatStep,
  })),
)

// Its views the chat knows how to draw.
const views = computed<ChatToolView[]>(() =>
  (props.reply.views || []).filter(v => CHAT_VIEWS.has(v.resource) && v.result),
)

function stepText(step: ChatStep): string {
  const name = stepLabel(step, t('messaging.assistant.loadingTools'))
  return step.status === 'failed' ? `${name} — ${t('messaging.assistant.stepFailed')}` : name
}

// The step it is on: the one running, else the last it took.
const current = computed(() => {
  const steps = entries.value.flatMap(e => (e.kind === 'step' ? [e.step] : []))
  const step = steps.findLast(s => s.status === 'running') || steps[steps.length - 1]
  return step ? stepText(step) : ''
})

// The open list keeps its newest step in view while it grows.
const list = ref<HTMLElement | null>(null)
watch(
  () => [entries.value.length, open.value],
  () => nextTick(() => list.value?.scrollTo?.({ top: list.value.scrollHeight })),
)

const summary = computed(() => {
  const parts = [
    t('messaging.assistant.workedFor', { time: formatDuration(props.reply.durationMs || 0) }),
  ]
  const n = entries.value.length
  if (n) parts.push(t('messaging.assistant.steps', { count: n }, n))
  return parts.join(' · ')
})

const REASONS = ['failed', 'denied', 'unavailable', 'interrupted', 'busy', 'refused']
const failedText = computed(() =>
  t(
    `messaging.assistant.reasons.${REASONS.includes(props.reply.reason || '') ? props.reply.reason : 'failed'}`,
  ),
)

// The answer's Markdown as HTML: HTML written in it shows as text, no
// picture is fetched and no class restyles the page; a link opens in a new
// tab with no opener and no referrer, marked nofollow.
function answerHTML(body: string): string {
  const html = renderMarkdown(htmlToText(body), { html: false })
  if (!html) return ''
  const tpl = document.createElement('template')
  tpl.innerHTML = html
  tpl.content.querySelectorAll('img').forEach(el => el.remove())
  tpl.content.querySelectorAll('[class]').forEach(el => el.removeAttribute('class'))
  tpl.content.querySelectorAll('a').forEach(a => {
    a.setAttribute('target', '_blank')
    a.setAttribute('rel', 'noopener noreferrer nofollow')
  })
  return tpl.innerHTML
}

const answer = computed(() => answerHTML(props.body || ''))

// How long it has been working, counted while it does.
const now = ref(Date.now())
let ticker: ReturnType<typeof setInterval> | undefined
watch(
  working,
  on => {
    if (ticker) clearInterval(ticker)
    ticker = undefined
    if (on) {
      now.value = Date.now()
      ticker = setInterval(() => (now.value = Date.now()), 1000)
    }
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  if (ticker) clearInterval(ticker)
})
const elapsed = computed(() =>
  formatDuration(Math.max(0, now.value - new Date(props.createdAt || now.value).getTime())),
)
</script>

<style scoped>
/* The assistant's own tint: violet, the agent concern's hue. As wide as
   what it holds, between 16rem and 48rem, never wider than the row. */
.assistant-box {
  width: fit-content;
  min-width: min(16rem, 100%);
  max-width: min(48rem, 100%);
  border: 1px solid color-mix(in srgb, var(--p-violet-500, #8b5cf6) 45%, transparent);
  background: color-mix(in srgb, var(--p-violet-500, #8b5cf6) 9%, transparent);
}
.assistant-steps,
.assistant-summary {
  background: var(--p-content-background);
}
/* A long run's steps scroll inside the card. */
.assistant-steps {
  align-self: stretch;
  max-height: 13rem;
  overflow-y: auto;
}
.assistant-summary {
  transition: color 180ms cubic-bezier(0.2, 0, 0, 1);
}
@media (prefers-reduced-motion: reduce) {
  .assistant-summary {
    transition: none;
  }
}
.assistant-summary:hover {
  color: var(--p-text-color);
}
.assistant-summary:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 1px;
}
.assistant-answer :deep(> :first-child) {
  margin-top: 0;
}
.assistant-answer :deep(> :last-child) {
  margin-bottom: 0;
}
</style>
