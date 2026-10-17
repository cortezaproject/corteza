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
              'p-3 xl:p-4 rounded-xl max-w-[85%] text-sm md:text-base transition-all duration-200',
              msg.role === 'user'
                ? 'bg-primary text-primary-contrast shadow-sm whitespace-pre-wrap'
                : 'bg-emphasis text-color shadow-sm',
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
              <details
                v-if="msg.thinking"
                class="mb-2 text-sm text-muted-color"
                :open="msg.streaming && !msg.content"
              >
                <summary class="cursor-pointer select-none">{{ labels.reasoning }}</summary>
                <div class="mt-1 whitespace-pre-wrap break-words">{{ msg.thinking }}</div>
              </details>
              <ul
                v-if="msg.tools?.length"
                class="mb-2 flex flex-col gap-1 text-sm text-muted-color"
              >
                <li v-for="(tool, i) in msg.tools" :key="i" class="flex items-start gap-2">
                  <ProgressSpinner
                    v-if="tool.status === 'running'"
                    style="width: 14px; height: 14px"
                    strokeWidth="5"
                    class="mt-1 shrink-0"
                  />
                  <i v-else :class="['pi mt-1 shrink-0', toolIcon(tool.status)]" />
                  <span class="whitespace-normal break-words">
                    {{ toolLabel(tool) }}
                    <template v-if="tool.status === 'failed'">— {{ labels.toolFailed }}</template>
                    <template v-if="tool.status === 'waiting'">— {{ labels.toolWaiting }}</template>
                  </span>
                </li>
              </ul>
              <div
                v-if="msg.content"
                class="rt-content"
                v-html="renderMarkdown(msg.content)"
                @click="onContentClick"
              />
            </template>
            <template v-else>{{ msg.content }}</template>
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

      <!-- Thinking bubble, until the reply itself starts to show -->
      <div v-if="executing && !replyShowing" class="flex items-start">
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

// A tool call shown under a reply: running, done, failed, or waiting for the
// person to approve it.
interface ChatTool {
  tool: string
  title?: string
  status: 'running' | 'done' | 'failed' | 'waiting'
}

interface ChatMessage {
  role: 'user' | 'agent' | 'assistant' | string
  content: string
  traceIndex?: number
  // The model's reasoning summary, its tool calls, and whether the reply is
  // still arriving.
  thinking?: string
  tools?: ChatTool[]
  streaming?: boolean
}

export interface ChatRunLabels {
  reasoning: string
  loadingTools: string
  toolFailed: string
  toolWaiting: string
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
      loadingTools: 'Finding the tools for this',
      toolFailed: 'did not work',
      toolWaiting: 'waiting for your approval',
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
    m =>
      ['user', 'agent', 'assistant'].includes(m.role) &&
      (m.content || m.thinking || m.tools?.length || m.streaming),
  ),
)

// The reply in progress is on screen, so the waiting bubble is not needed.
const replyShowing = computed(
  () => !!visibleMessages.value[visibleMessages.value.length - 1]?.streaming,
)

function toolLabel(tool: ChatTool): string {
  if (tool.tool === 'load_tools') return props.labels.loadingTools
  return tool.title || tool.tool.replace(/_/g, ' ')
}

function toolIcon(status: ChatTool['status']): string {
  switch (status) {
    case 'failed':
      return 'pi-times-circle text-red-500'
    case 'waiting':
      return 'pi-pause-circle'
    default:
      return 'pi-check-circle text-green-600'
  }
}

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

// Follow a reply as it streams in, unless the person has scrolled up to read.
watch(
  () => {
    const m = props.messages[props.messages.length - 1]
    return m ? `${m.content?.length || 0}:${m.thinking?.length || 0}:${m.tools?.length || 0}` : ''
  },
  () => {
    const el = chatContainer.value
    if (el && el.scrollHeight - el.scrollTop - el.clientHeight < 120) scrollToBottom()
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
.rt-content :deep(p) {
  margin-top: 0.25rem;
  margin-bottom: 0.25rem;
}
.rt-content :deep(p:first-child) {
  margin-top: 0;
}
.rt-content :deep(p:last-child) {
  margin-bottom: 0;
}
</style>
