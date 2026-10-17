<template>
  <div class="flex flex-col min-h-0 flex-1">
    <!-- Header -->
    <div class="flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0">
      <i class="pi pi-sparkles text-primary text-sm shrink-0" />
      <div class="flex-1 min-w-0">
        <!-- One agent needs no picker: its name is the header. -->
        <span
          v-if="visibleAgents.length === 1"
          class="font-semibold text-base text-color whitespace-normal break-words block"
        >
          {{ visibleAgents[0].meta?.short || visibleAgents[0].handle }}
        </span>
        <Select
          v-else-if="visibleAgents.length > 1"
          v-model="agentStore.activeAgentID"
          :options="visibleAgents"
          optionLabel="meta.short"
          optionValue="agentID"
          size="small"
          class="!border-0 !shadow-none !bg-transparent"
          label-class="!whitespace-normal break-words"
        >
          <template #value="slotProps">
            <span v-if="slotProps.value" class="font-semibold text-base text-color">
              {{
                visibleAgents.find(a => a.agentID === slotProps.value)?.meta?.short ||
                visibleAgents.find(a => a.agentID === slotProps.value)?.handle
              }}
            </span>
          </template>
          <template #option="slotProps">
            <span>{{ slotProps.option.meta?.short || slotProps.option.handle }}</span>
          </template>
        </Select>
        <span v-else class="font-semibold text-base text-color whitespace-normal break-words block">
          {{ translations.noAgents }}
        </span>
      </div>
      <slot name="actions" />
    </div>

    <!-- Conversation tabs + actions. The tab row is visible whenever an agent
         is selected so the user can switch / browse history before sending
         their first message. Empty tabs render as "New chat"; tabs with
         messages use a truncation of the first user message. -->
    <CConversationTabs
      v-if="agentStore.activeAgentID && visibleAgents.length > 0"
      :tabs="conversationTabs"
      :active-index="activeConversationIndex"
      @update:active-index="
        idx => agentStore.setActiveConversationIndex(agentStore.activeAgentID, idx)
      "
      @close="idx => agentStore.closeConversation(agentStore.activeAgentID, idx)"
    >
      <template #actions>
        <Button
          icon="pi pi-plus"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!w-7 !h-7"
          v-tooltip.bottom="{ value: translations.newChat, showDelay: 500 }"
          @click="agentStore.startNewConversation(agentStore.activeAgentID)"
        />
        <Divider layout="vertical" class="!mx-1 !my-0 !h-5" />
        <Button
          icon="pi pi-history"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!w-7 !h-7"
          v-tooltip.bottom="{ value: translations.history.button, showDelay: 500 }"
          @click="openHistory"
        />
      </template>
    </CConversationTabs>

    <!-- History popover -->
    <Popover ref="historyPopover" :pt="{ content: { class: 'max-h-96 overflow-y-auto' } }">
      <div class="w-72 flex flex-col gap-2">
        <div
          v-if="historyLoading"
          class="flex items-center justify-center gap-2 p-4 text-sm text-muted-color"
        >
          <ProgressSpinner style="width: 14px; height: 14px" strokeWidth="4" />
          <span>{{ translations.history.loading }}</span>
        </div>
        <div
          v-else-if="historyEntries.length === 0"
          class="p-4 text-sm text-muted-color text-center"
        >
          {{ translations.history.empty }}
        </div>
        <button
          v-for="conv in historyEntries"
          v-else
          :key="conv.aiConversationID"
          class="group w-full flex items-start gap-2 pl-3 pr-2 py-2 text-left border border-surface rounded-border hover:bg-emphasis transition-colors"
          @click="onPickHistory(conv)"
        >
          <div class="flex-1 min-w-0">
            <div class="text-sm text-color truncate">{{ historyLabel(conv) }}</div>
            <div class="text-xs text-muted-color">{{ formatHistoryDate(conv) }}</div>
          </div>
          <i
            class="pi pi-trash text-sm opacity-0 group-hover:opacity-100 p-1 hover:text-red-500 rounded-full transition-all shrink-0"
            @click.stop="onDeleteHistory(conv)"
          />
        </button>
      </div>
    </Popover>

    <!-- No agents state -->
    <div
      v-if="visibleAgents.length === 0"
      class="flex-1 flex flex-col items-center justify-center gap-2 p-6 text-center"
    >
      <i class="pi pi-sparkles text-3xl text-muted-color" />
      <span class="text-sm text-muted-color">{{ translations.noAgents }}</span>
    </div>

    <!-- Chat -->
    <CChatMessages
      v-else
      ref="chatMessagesRef"
      :messages="filteredMessages"
      :executing="executing"
      :disabled="!agentStore.activeAgentID"
      :placeholder="translations.placeholder"
      :thinking-label="translations.thinking"
      :labels="translations.run"
      stoppable
      @send="onSend"
      @stop="turn.stop()"
    >
      <template #empty>{{ translations.empty }}</template>

      <!-- What the agent stopped to ask about. It sits above the composer
           rather than in the message list: it is a decision to make, not a
           turn that happened. -->
      <template v-if="pending" #beforeComposer>
        <div
          class="mx-4 mb-2 rounded-border border border-surface bg-emphasis p-3 flex flex-col gap-2"
          data-testid="agent-approval"
        >
          <div class="flex items-start gap-2">
            <i
              class="pi pi-shield text-sm mt-0.5 shrink-0"
              :class="pending.risk === 'destructive' ? 'text-red-500' : 'text-primary'"
            />
            <div class="min-w-0">
              <div class="text-sm text-color font-semibold">{{ translations.approval.title }}</div>
              <div class="text-sm text-muted-color">
                {{ translations.approval.body(pending.label) }}
              </div>
              <div v-if="pending.risk === 'destructive'" class="text-sm text-red-500 mt-1">
                {{ translations.approval.destructive }}
              </div>
            </div>
          </div>
          <div class="flex gap-2 justify-end">
            <Button
              :label="translations.approval.deny"
              size="small"
              severity="secondary"
              text
              @click="onDeny"
            />
            <Button
              :label="translations.approval.allow"
              size="small"
              severity="secondary"
              outlined
              @click="onApprove(false)"
            />
            <Button
              :label="translations.approval.allowChat"
              size="small"
              @click="onApprove(true)"
            />
          </div>
        </div>
      </template>
    </CChatMessages>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { postEventStream } from '@planetcrust/human-js'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useAgentTurn, type ToolEvent } from '../../composables/useAgentTurn'
import CChatMessages from './CChatMessages.vue'
import { sidebarAgents } from './sidebarAgents'
import CConversationTabs from './CConversationTabs.vue'
import type { AgentChatTranslations } from './translations'

const props = defineProps({
  translations: {
    type: Object as () => AgentChatTranslations,
    required: true,
  },
  // Restrict the agent dropdown to this subset of agent IDs (string match).
  // Empty/undefined = no restriction (show whatever the store has).
  allowedAgentIDs: {
    type: Array as () => string[],
    default: () => [],
  },
  // Preferred default agent on first mount (overrides the store's auto-pick if
  // present in visibleAgents). Ignored if the user already has an active agent.
  defaultAgentID: {
    type: String,
    default: '',
  },
  // When true, on first mount lazily load and hydrate the most recent past
  // conversation for the active agent into the (single) tab.
  autoResume: {
    type: Boolean,
    default: false,
  },
  // Optional callable returning an object that gets passed as `context` to
  // agentExec on every send. Lets callers (e.g. the page block) attach
  // record/page identifiers without changing the chat UI.
  contextProvider: {
    type: Function as unknown as () => () => Record<string, any> | undefined,
    default: null,
  },
})

const $SystemAPI = inject<any>('$SystemAPI')
const $Auth = inject<any>('$Auth')
const agentStore = useAgentChatStore()

// When the caller (e.g. the page block) passes an explicit allowlist, we
// resolve agents directly via the API and bypass sidebarRoles entirely — the
// editor's choice in the configurator is authoritative. The shared store is
// reserved for sidebar mode (no allowlist), so it isn't polluted by
// block-only agents.
const localAgents = ref<any[]>([])

const usingAllowlist = computed(
  () => Array.isArray(props.allowedAgentIDs) && props.allowedAgentIDs.length > 0,
)

const visibleAgents = computed(() => {
  if (!usingAllowlist.value) {
    return agentStore.availableAgents
  }
  const set = new Set(props.allowedAgentIDs.map(String))
  return localAgents.value.filter((a: any) => set.has(String(a.agentID)))
})

async function fetchAvailableAgents() {
  try {
    if (usingAllowlist.value) {
      // Block mode — the allowlist decides, each agent read by its ID: listing
      // every agent takes a search permission an end-user who may use these
      // ones does not hold.
      const read = await Promise.allSettled(
        props.allowedAgentIDs.map((agentID: string) => $SystemAPI.agentRead({ agentID })),
      )
      localAgents.value = read.flatMap(r => (r.status === 'fulfilled' && r.value ? [r.value] : []))
      return
    }

    const res = await $SystemAPI.agentList({ limit: 0 })
    const allAgents = res.set || []

    agentStore.setAvailableAgents(sidebarAgents(allAgents, $Auth?.user?.roles || []))
  } catch {
    // silent
  }
}

onMounted(async () => {
  // Allowlist callers always fetch their own list; sidebar callers reuse the
  // store across the session.
  if (usingAllowlist.value) {
    if (localAgents.value.length === 0) await fetchAvailableAgents()
  } else if (agentStore.availableAgents.length === 0) {
    await fetchAvailableAgents()
  }

  // Reconcile activeAgentID against what the caller allows.
  if (visibleAgents.value.length > 0) {
    const currentOK =
      agentStore.activeAgentID &&
      visibleAgents.value.find(a => String(a.agentID) === String(agentStore.activeAgentID))

    if (!currentOK) {
      const preferred =
        (props.defaultAgentID &&
          visibleAgents.value.find(a => String(a.agentID) === String(props.defaultAgentID))) ||
        visibleAgents.value[0]
      if (preferred) agentStore.setActiveAgentID(preferred.agentID)
    }
  }

  if (props.autoResume && agentStore.activeAgentID) {
    await maybeResumeLatest(agentStore.activeAgentID)
  }
})

const activeConversation = computed(() => {
  if (!agentStore.activeAgentID) return null
  return agentStore.getConversation(agentStore.activeAgentID)
})

const conversations = computed(() => {
  if (!agentStore.activeAgentID) return []
  return agentStore.getAllConversations(agentStore.activeAgentID) || []
})

const activeConversationIndex = computed(() => {
  if (!agentStore.activeAgentID) return 0
  return agentStore.activeConversationIndex[agentStore.activeAgentID] || 0
})

const filteredMessages = computed(() => {
  if (!activeConversation.value) return []
  // A reply in progress shows as soon as it has anything: its reasoning or a
  // tool call can come long before its first word.
  return (activeConversation.value as any).messages.filter(
    (m: any) => m.content || m.thinking || m.tools?.length || m.streaming,
  )
})

function tabLabel(conv: any): string {
  const firstUser = (conv?.messages || []).find((m: any) => m.role === 'user' && m.content)
  if (!firstUser) return props.translations.newChat
  const text = String(firstUser.content).replace(/\s+/g, ' ').trim()
  if (text.length <= 24) return text
  return text.slice(0, 21) + '…'
}

const conversationTabs = computed(() =>
  conversations.value.map((conv: any) => ({
    label: tabLabel(conv),
  })),
)

// The conversation a run belongs to, fixed when the run starts: the person may
// switch tab or agent while it streams, and its reply still lands where it was
// asked.
let runConversation: any = null

function startRun() {
  runConversation = activeConversation.value
}

// The reply being streamed in, built up as the run reports it. It is the
// message object in the conversation, so the list shows each change as it
// lands.
let live: any = null

function liveMessage() {
  if (!live && runConversation) {
    runConversation.messages.push({
      role: 'agent',
      content: '',
      thinking: '',
      tools: [],
      streaming: true,
    })
    live = runConversation.messages[runConversation.messages.length - 1]
  }
  return live
}

function finishLive() {
  if (live) live.streaming = false
  live = null
}

function toolStatus(e: ToolEvent): string {
  if (e.waiting) return 'waiting'
  return e.error ? 'failed' : 'done'
}

function onToolEvent(e: ToolEvent) {
  const msg = liveMessage()
  if (!msg) return
  if (e.phase === 'start') {
    msg.tools.push({ tool: e.tool, title: e.title, status: 'running' })
    return
  }
  const running = [...msg.tools]
    .reverse()
    .find((t: any) => t.tool === e.tool && t.status === 'running')
  if (running) running.status = toolStatus(e)
  else msg.tools.push({ tool: e.tool, title: e.title, status: toolStatus(e) })
}

// addToRun puts a whole reply into the run's conversation.
function addToRun(agentID: string, msg: any) {
  if (runConversation) runConversation.messages.push(msg)
  else agentStore.addMessage(agentID, msg)
}

// streamRun runs a turn through the streaming route: text as the model writes
// it, tool calls as they run, then the same response exec returns.
function streamRun(req: any, h: any, signal: AbortSignal) {
  let done: any
  let failed: string | null = null
  const { agentID, ...body } = req
  return postEventStream(
    $SystemAPI,
    $SystemAPI.agentExecStreamEndpoint({ agentID }),
    body,
    e => {
      if (e.event === 'delta') h.onDelta(e.data?.kind, e.data?.text || '')
      else if (e.event === 'tool') h.onTool(e.data)
      else if (e.event === 'conversation' && runConversation && e.data?.conversationID)
        runConversation.conversationID = e.data.conversationID
      else if (e.event === 'done') done = e.data
      else if (e.event === 'error') failed = e.data?.message || 'The run failed'
    },
    signal,
  ).then(() => {
    if (failed) throw new Error(failed)
    if (!done) throw new Error('The run ended without an answer')
    return done
  })
}

const turn = useAgentTurn({
  agentID: () => agentStore.activeAgentID,
  conversationID: () => (activeConversation.value as any)?.conversationID,
  exec: (req: any) => $SystemAPI.agentExec(req),
  // A client without the streaming route runs whole turns.
  stream: typeof $SystemAPI?.agentExecStreamEndpoint === 'function' ? streamRun : undefined,

  onDelta: (kind: string, text: string) => {
    const msg = liveMessage()
    if (!msg) return
    if (kind === 'reasoning') msg.thinking += text
    else msg.content += text
  },
  onTool: onToolEvent,

  onReply: (content: string, res: any, agentID: string) => {
    if (live) {
      // The final text is the server's: a reply it blocked differs from what
      // streamed.
      live.content = content
      if (res?.thinking) live.thinking = res.thinking
      return
    }
    addToRun(agentID, { role: 'agent', content, thinking: res?.thinking || '' })
  },

  onResponse: (res: any, agentID: string) => {
    if (!res?.conversationID) return
    if (runConversation) runConversation.conversationID = res.conversationID
    else agentStore.setConversationID(agentID, res.conversationID)
  },

  onSettled: () => {
    finishLive()
    runConversation = null
  },

  onStopped: () => {
    const msg = liveMessage()
    if (!msg) return
    const note = '_' + props.translations.run.stopped + '_'
    msg.content = msg.content ? msg.content + '\n\n' + note : note
  },

  onError: (err: any, agentID: string) => {
    if (live) {
      live.content = (live.content ? live.content + '\n\n' : '') + 'Error: ' + err.message
      return
    }
    addToRun(agentID, { role: 'agent', content: 'Error: ' + err.message })
  },

  context: () => (props.contextProvider ? props.contextProvider() : undefined),
  deniedMessage: () => props.translations.approval.denied,
})

const executing = turn.executing
const chatMessagesRef = ref<InstanceType<typeof CChatMessages> | null>(null)
const historyPopover = ref<any>(null)

const historyEntries = computed(() => {
  if (!agentStore.activeAgentID) return []
  return agentStore.getHistory(agentStore.activeAgentID)
})

const historyLoading = computed(() => {
  if (!agentStore.activeAgentID) return false
  return agentStore.isHistoryLoading(agentStore.activeAgentID)
})

watch(activeConversationIndex, () => {
  nextTick(() => chatMessagesRef.value?.scrollToBottom())
})

async function openHistory(event: MouseEvent) {
  historyPopover.value?.toggle(event)
  if (agentStore.activeAgentID) {
    // Refresh on each open — cheap and avoids stale views.
    await agentStore.loadHistory(agentStore.activeAgentID)
  }
}

function onPickHistory(conv: any) {
  if (!agentStore.activeAgentID) return
  agentStore.openConversationFromHistory(agentStore.activeAgentID, conv)
  historyPopover.value?.hide()
}

async function onDeleteHistory(conv: any) {
  if (!agentStore.activeAgentID || !conv) return
  await agentStore.deleteConversation(agentStore.activeAgentID, String(conv.aiConversationID))
}

function historyLabel(conv: any): string {
  const firstUser = (conv.messages || []).find((m: any) => m.role === 'user' && m.content)
  if (!firstUser) return props.translations.history.untitled
  const text = String(firstUser.content).replace(/\s+/g, ' ').trim()
  if (text.length <= 60) return text
  return text.slice(0, 57) + '…'
}

function formatHistoryDate(conv: any): string {
  const raw = conv.updatedAt || conv.createdAt
  if (!raw) return ''
  try {
    const d = new Date(raw)
    return d.toLocaleString()
  } catch {
    return ''
  }
}

async function maybeResumeLatest(agentID: string) {
  await agentStore.loadHistory(agentID)
  const list = agentStore.getHistory(agentID)
  if (list.length === 0) return
  agentStore.openConversationFromHistory(agentID, list[0])
}

watch(
  () => agentStore.activeAgentID,
  async (id, prev) => {
    if (!id || id === prev) return
    if (props.autoResume) await maybeResumeLatest(id)
  },
)

// The turn itself is shared with the agent editor's chat; what this one does
// with it — conversations kept in the store, a context provider from the page
// around it — is its own.
const { pending, deny: onDeny } = turn

async function onApprove(forChat: boolean) {
  startRun()
  await turn.approve(forChat)
}

async function onSend(input: string) {
  if (!agentStore.activeAgentID) return

  agentStore.addMessage(agentStore.activeAgentID, { role: 'user', content: input })
  startRun()
  await turn.send(input)
}

defineExpose({
  reloadAvailableAgents: fetchAvailableAgents,
  refreshActiveConversation: async () => {
    // A run in flight is writing into the conversation; replacing its
    // messages now would cut the reply off. It refreshes itself on settling.
    if (!agentStore.activeAgentID || executing.value) return
    const conv = activeConversation.value as any
    if (!conv?.conversationID) return
    try {
      const fresh = await $SystemAPI.aiConversationRead({ aiConversationID: conv.conversationID })
      conv.messages = (fresh.messages || []).map((m: any) => ({
        role: m.role === 'assistant' ? 'agent' : m.role,
        content: m.content || '',
        thinking: m.thinking || '',
      }))
    } catch {
      // silent
    }
  },
  reloadHistory: async () => {
    if (!agentStore.activeAgentID) return
    await agentStore.loadHistory(agentStore.activeAgentID)
  },
})
</script>
