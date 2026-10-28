<template>
  <div class="flex flex-col min-h-0 flex-1">
    <!-- Message list -->
    <div class="flex-1 p-4 overflow-y-auto flex flex-col gap-4" ref="chatContainer">
      <template v-if="visibleMessages.length > 0">
        <div
          v-for="(msg, index) in visibleMessages"
          :key="index"
          class="flex flex-col gap-1"
          :class="msg.role === 'user' ? 'items-end' : 'items-start'"
        >
          <div
            :ref="el => assignMsgRef(el, msg)"
            :class="[
              'px-3.5 py-2.5 rounded-2xl text-sm leading-normal transition-all duration-200',
              msg.role === 'user'
                ? 'max-w-[85%] rounded-br-sm bg-primary text-primary-contrast break-words [overflow-wrap:anywhere]'
                : 'max-w-[92%] rounded-bl-sm bg-emphasis text-color',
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
              <details v-if="msg.thinking" class="mb-2 text-xs text-muted-color">
                <summary class="cursor-pointer select-none">{{ labels.reasoning }}</summary>
                <div class="mt-1 whitespace-pre-wrap break-words">{{ msg.thinking }}</div>
              </details>
              <div
                v-if="msg.content"
                class="rt-content chat-md"
                v-html="renderMarkdown(msg.content)"
                @click="onContentClick"
              />
            </template>
            <div
              v-else
              class="rt-content chat-md chat-md-own"
              data-test-id="chat-own-message"
              v-html="renderMarkdown(msg.content, { html: false })"
              @click="onContentClick"
            />
          </div>
        </div>
      </template>

      <!-- Empty state -->
      <div
        v-else
        class="flex h-full items-center justify-center text-muted-color p-4 text-center text-sm flex-1"
      >
        <slot name="empty" />
      </div>

      <!-- Thinking bubble, while a run is in flight -->
      <div v-if="executing" class="flex items-start">
        <div
          class="bg-emphasis text-color shadow-sm p-3 rounded-xl flex items-center gap-2 text-sm"
        >
          <ProgressSpinner style="width: 16px; height: 16px" strokeWidth="4" />
          <span class="text-muted-color">{{ thinkingLabel }}</span>
        </div>
      </div>
    </div>

    <!-- Anything that needs answering before the next message: an approval
         prompt, typically. Above the composer because it is a decision to
         make, not a turn that happened. -->
    <slot name="beforeComposer" />

    <!-- Input row -->
    <CChatComposer
      v-if="!readonly"
      :placeholder="placeholder"
      :disabled="disabled || executing"
      :loading="executing"
      :stoppable="stoppable"
      :stop-label="labels.stop"
      @send="submit"
      @stop="emit('stop')"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, ref, watch } from 'vue'
import { routerKey } from 'vue-router'
import { renderMarkdown } from '@planetcrust/human-js'
import CChatComposer from './CChatComposer.vue'
import { handleInternalAnchorClick } from '../../utils/internalNav'

interface ChatMessage {
  role: 'user' | 'agent' | 'assistant' | string
  content: string
  traceIndex?: number
  // The model's reasoning summary.
  thinking?: string
}

export interface ChatRunLabels {
  reasoning: string
  stop: string
}

const props = defineProps({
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
    default: () => ({
      reasoning: 'Thinking',
      stop: 'Stop',
    }),
  },
})

const emit = defineEmits<{
  (_e: 'send', _input: string): void
  (_e: 'stop'): void
  (_e: 'trace-select', _traceIndex: number, _type: 'prompt' | 'response'): void
}>()

// Optional: a chat outside a routed app keeps native link behaviour.
const router = inject(routerKey, undefined)

const chatContainer = ref<HTMLElement | null>(null)
const chatMsgRefs = ref<Record<number, HTMLElement>>({})
const chatPromptRefs = ref<Record<number, HTMLElement>>({})

const visibleMessages = computed(() =>
  props.messages.filter(
    m => ['user', 'agent', 'assistant'].includes(m.role) && (m.content || m.thinking),
  ),
)

// A link to a screen of this app opens it in place; anything else keeps the
// browser's own behaviour.
function onContentClick(event: MouseEvent) {
  const anchor = (event.target as HTMLElement)?.closest?.('a')
  const href = anchor?.getAttribute('href')
  if (href) handleInternalAnchorClick(router, event, href)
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

function submit(input: string) {
  if (!input.trim() || props.executing || props.disabled) return
  emit('send', input)
}

async function scrollToBottom() {
  await nextTick()
  if (chatContainer.value) {
    chatContainer.value.scrollTop = chatContainer.value.scrollHeight
  }
}

// Scroll when new messages arrive
watch(
  () => props.messages.length,
  () => scrollToBottom(),
)

// Keep the thinking bubble in view when a run starts.
watch(
  () => props.executing,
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

defineExpose({ scrollToBottom })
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
  font-size: 0.875rem;
  font-weight: 600;
  line-height: 1.3;
  margin: 0.875rem 0 0.375rem;
}
.chat-md :deep(ul),
.chat-md :deep(ol) {
  margin: 0 0 0.5rem !important;
  padding-left: 1.25rem;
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
  border-left: 0;
  border-radius: 0.5rem;
  background: color-mix(in srgb, var(--p-primary-color) 10%, transparent);
  font-size: 0.8125rem;
  font-style: normal;
}
.chat-md :deep(a) {
  text-underline-offset: 2px;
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
