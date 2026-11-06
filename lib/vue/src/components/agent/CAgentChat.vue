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
        <CLoadingState v-if="historyLoading" size="sm" :label="translations.history.loading" />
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
      :run="activeRun"
      :hide-reasoning="hideReasoning"
      :disabled="!agentStore.activeAgentID || !!setupNotice"
      :placeholder="setupNotice ? translations.setup.waiting : translations.placeholder"
      :thinking-label="translations.thinking"
      :labels="translations.run"
      stoppable
      @send="onSend"
      @stop="onStop"
    >
      <template #empty>
        <!-- An agent that cannot run yet says what it lacks before anything is sent. -->
        <div
          v-if="setupNotice"
          class="rt-content chat-md text-color"
          data-testid="agent-setup"
          v-html="renderMarkdown(setupNotice)"
          @click="onNoticeClick"
        />
        <template v-else>{{ translations.empty }}</template>
      </template>

      <!-- What the agent stopped to ask about. It sits above the composer
           rather than in the message list: it is a decision to make, not a
           turn that happened. -->
      <template v-if="pending" #beforeComposer>
        <div
          class="mx-4 mb-3 rounded-xl border border-surface px-3.5 py-3 flex flex-col gap-2.5"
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
import CLoadingState from '../CLoadingState.vue'
import { postEventStream, renderMarkdown } from '@planetcrust/human-js'
import { routerKey } from 'vue-router'
import { handleInternalAnchorClick } from '../../utils/internalNav'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useAgentTurn } from '../../composables/useAgentTurn'
import CChatMessages from './CChatMessages.vue'
import { sidebarAgents } from './sidebarAgents'
import CConversationTabs from './CConversationTabs.vue'
import type { AgentChatTranslations } from './translations'
import { applyRunEvent, newRun, toChatMessages } from './chatRun'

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

  mounted.value = true
  if (!usingAllowlist.value) await agentStore.syncRunning()
})

// A question queued elsewhere starts its own conversation here, once the chat
// is mounted and has an agent. Allowlist (block) chats never take one.
const mounted = ref(false)
// A run of the person's going on elsewhere (another tab, another device, or
// this one before a reload) opens here and is followed. Allowlist (block)
// chats show only their own.
watch(
  () => [mounted.value, agentStore.activeAgentID, Object.keys(agentStore.running).join()],
  () => {
    if (usingAllowlist.value || !mounted.value || !agentStore.activeAgentID) return
    agentStore.attachRunning(agentStore.activeAgentID)
  },
)

watch(
  () => [mounted.value, agentStore.queuedPrompt, agentStore.activeAgentID],
  () => {
    if (usingAllowlist.value || !mounted.value || !agentStore.activeAgentID) return
    if (!agentStore.queuedPrompt || executing.value) return
    const text = agentStore.takeQueuedPrompt()
    const current = activeConversation.value as any
    if (current?.messages?.length) agentStore.startNewConversation(agentStore.activeAgentID)
    onSend(text)
  },
)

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
  return (activeConversation.value as any).messages.filter((m: any) => m.content || m.thinking)
})

// The run going on in the open conversation, if any.
const activeRun = computed(() => (activeConversation.value as any)?.run || null)

// The active agent's chat shows only the current step, not the reasoning.
const hideReasoning = computed(
  () =>
    !!visibleAgents.value.find((a: any) => String(a.agentID) === String(agentStore.activeAgentID))
      ?.meta?.hideReasoning,
)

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
// asked. The run itself lives on the conversation, in the store, so the
// drawer closing does not lose it.
let runConversation: any = null

// What the chat adds after the stored conversation when a run did not finish.
let runNote = ''

function startRun() {
  runConversation = activeConversation.value
  runNote = ''
  if (runConversation) runConversation.run = newRun()
}

// setupMessage is what a run that found no AI provider says instead of its
// error; '' for any other failure.
function setupMessage(err: any, agentID: string): string {
  const s = props.translations.setup
  switch (err?.code) {
    case 'no_provider':
      return err.canFix ? s.noProviderAdmin : s.noProvider
    case 'provider_not_chosen':
      return err.canFix ? s.chooseProviderAdmin(`/agentic/${agentID}/edit`) : s.chooseProvider
  }
  return ''
}

// setupNotice is what the active agent lacks before it can run, as the server
// reports it on the agent; '' when it can run.
const setupNotice = computed(() => {
  const agent = visibleAgents.value.find(
    (a: any) => String(a.agentID) === String(agentStore.activeAgentID),
  )
  return agent?.setup ? setupMessage(agent.setup, agent.agentID) : ''
})

const router = inject(routerKey, undefined)

function onNoticeClick(event: MouseEvent) {
  const href = (event.target as HTMLElement)?.closest?.('a')?.getAttribute('href')
  if (href) handleInternalAnchorClick(router, event, href)
}

// addToRun puts a whole reply into the run's conversation.
function addToRun(agentID: string, msg: any) {
  if (runConversation) runConversation.messages.push(msg)
  else agentStore.addMessage(agentID, msg)
}

// streamRun runs a turn through the streaming route, which carries the
// conversation's ID as soon as it exists and stops the run when the person
// stops it; the reply is the same response exec returns.
function streamRun(req: any, signal: AbortSignal) {
  let done: any
  let failed: any = null
  let stopped = false
  const conv = runConversation
  const { agentID, ...body } = req
  return postEventStream(
    $SystemAPI,
    $SystemAPI.agentExecStreamEndpoint({ agentID }),
    body,
    e => {
      if (e.event === 'conversation' && conv && e.data?.conversationID) {
        conv.conversationID = e.data.conversationID
        if (conv.run?.stopAsked) agentStore.stopRun(conv)
      } else if (e.event === 'done') done = e.data
      else if (e.event === 'error') failed = e.data || {}
      else if (e.event === 'stopped') stopped = true
      else if (conv?.run) applyRunEvent(conv.run, e.event, e.data)
    },
    signal,
  ).then(() => {
    if (stopped) throw Object.assign(new Error('stopped'), { stopped: true })
    if (failed) {
      throw Object.assign(new Error(failed.message || 'The run failed'), {
        code: failed.code,
        canFix: !!failed.canFix,
      })
    }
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

  onReply: (content: string, res: any, agentID: string) => {
    addToRun(agentID, { role: 'agent', content, thinking: res?.thinking || '' })
  },

  onResponse: (res: any, agentID: string) => {
    if (!res?.conversationID) return
    if (runConversation) runConversation.conversationID = res.conversationID
    else agentStore.setConversationID(agentID, res.conversationID)
  },

  // The stored conversation replaces what the run showed: every message with
  // its time, and each reply with its steps.
  onSettled: async () => {
    const conv = runConversation
    const note = runNote
    runConversation = null
    if (!conv) return
    conv.run = undefined
    if (await agentStore.refreshConversation(conv)) {
      if (note) conv.messages.push({ role: 'agent', content: note })
    }
  },

  onStopped: (agentID: string) => {
    runNote = '_' + props.translations.run.stopped + '_'
    addToRun(agentID, { role: 'agent', content: runNote })
  },

  onError: (err: any, agentID: string) => {
    runNote = setupMessage(err, agentID) || 'Error: ' + err.message
    addToRun(agentID, { role: 'agent', content: runNote })
  },

  context: () => (props.contextProvider ? props.contextProvider() : undefined),
  deniedMessage: () => props.translations.approval.denied,
})

// A run is going in the open conversation: this tab's, or one followed from
// elsewhere.
const executing = computed(() => !!activeRun.value)

// Stop goes to the server, which owns the run; the stream then ends.
function onStop() {
  const conv = activeConversation.value as any
  if (conv?.run) agentStore.stopRun(conv)
  else turn.stop()
}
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

  agentStore.addMessage(agentStore.activeAgentID, {
    role: 'user',
    content: input,
    createdAt: new Date().toISOString(),
  })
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
      conv.messages = toChatMessages(fresh.messages || [])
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
