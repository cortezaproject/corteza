<template>
  <div ref="rootEl" class="relative flex flex-col min-h-0 flex-1">
    <!-- Header: the open conversation, and the agent it is with -->
    <div class="flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0">
      <CIconTile v-bind="RESOURCE_KINDS['system:agent']" tile="soft" size="sm" />
      <div class="flex-1 min-w-0" data-testid="agent-chat-title">
        <span
          v-if="visibleAgents.length === 0"
          class="font-semibold text-base text-color whitespace-normal break-words block"
        >
          {{ translations.noAgents }}
        </span>
        <template v-else>
          <span class="text-item-title block">
            {{ chatTitle }}
          </span>
          <span class="text-caption block" data-testid="agent-chat-agent">
            {{ activeAgentLabel }}
          </span>
        </template>
      </div>
      <!-- Brings the folded conversation list back -->
      <Button
        v-if="agentStore.activeAgentID && visibleAgents.length > 0 && !listShown"
        icon="pi pi-bars"
        severity="secondary"
        variant="text"
        rounded
        size="small"
        class="!w-8 !h-8 shrink-0"
        :aria-label="translations.list.show"
        :aria-expanded="false"
        v-tooltip.bottom="{ value: translations.list.show, showDelay: 500 }"
        data-testid="agent-list-toggle"
        @click="toggleList"
      />
      <slot name="actions" />
    </div>

    <!-- The person's conversations. In the drawer the list stays beside it,
         over the page; in a page block it slides over the chat. -->
    <Teleport to="body" :disabled="listPlacement !== 'beside'">
      <Transition
        enter-active-class="transition duration-150 ease-out"
        :enter-from-class="
          listPlacement === 'beside' ? 'opacity-0 translate-x-2' : 'opacity-0 -translate-x-2'
        "
        leave-active-class="transition duration-100 ease-in"
        :leave-to-class="
          listPlacement === 'beside' ? 'opacity-0 translate-x-2' : 'opacity-0 -translate-x-2'
        "
      >
        <div
          v-if="listShown"
          ref="listPanel"
          :class="
            listPlacement === 'beside'
              ? 'fixed z-50 bg-[var(--p-content-background)] border border-surface rounded-xl shadow-[var(--p-overlay-popover-shadow)] overflow-hidden'
              : 'absolute inset-y-0 left-0 z-20 w-[min(280px,90%)] bg-[var(--p-content-background)] border-r border-surface shadow-lg'
          "
          :style="listPlacement === 'beside' ? besideStyle : undefined"
          data-testid="agent-list-panel"
        >
          <CConversationList
            :items="listItems"
            :labels="listLabels"
            :loading="historyLoading"
            :agents="agentChoices"
            :collapse-icon="
              listPlacement === 'beside' ? 'pi pi-chevron-right' : 'pi pi-chevron-left'
            "
            @select="onPickItem"
            @new="onNewChat"
            @delete="onDeleteItem"
            @close="listOpen = false"
          />
        </div>
      </Transition>
    </Teleport>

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
      :failure="translations.failure"
      :fix-links="fixLinks"
      retryable
      stoppable
      @send="onSend"
      @retry="onSend"
      @new-chat="onNewChat()"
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
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { postEventStream, renderMarkdown } from '@planetcrust/human-js'
import { routerKey } from 'vue-router'
import { handleInternalAnchorClick } from '../../utils/internalNav'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useAgentTurn } from '../../composables/useAgentTurn'
import CChatMessages from './CChatMessages.vue'
import CIconTile from '../card/CIconTile.vue'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import { sidebarAgents } from './sidebarAgents'
import CConversationList from './CConversationList.vue'
import type { AgentChatTranslations } from './translations'
import { applyRunEvent, endsInFailure, newRun, noticeMessage, toChatMessages } from './chatRun'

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
  // Where the conversation list opens: 'beside' the chat's drawer, over the
  // page, or 'over' the chat itself (a page block).
  listPlacement: {
    type: String as () => 'beside' | 'over',
    default: 'over',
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
  return (activeConversation.value as any).messages.filter(
    (m: any) => m.role === 'notice' || m.content || m.thinking,
  )
})

// The run going on in the open conversation, if any.
const activeRun = computed(() => (activeConversation.value as any)?.run || null)

// The active agent's chat shows only the current step, not the reasoning.
const hideReasoning = computed(
  () =>
    !!visibleAgents.value.find((a: any) => String(a.agentID) === String(agentStore.activeAgentID))
      ?.meta?.hideReasoning,
)

// A conversation's name: its first question, whole.
function firstQuestion(messages: any[]): string {
  const firstUser = (messages || []).find((m: any) => m.role === 'user' && m.content)
  return firstUser ? String(firstUser.content).replace(/\s+/g, ' ').trim() : ''
}

// The conversation a run belongs to, fixed when the run starts: the person may
// switch tab or agent while it streams, and its reply still lands where it was
// asked. The run itself lives on the conversation, in the store, so the
// drawer closing does not lose it.
let runConversation: any = null

// What the chat adds after the stored conversation when a run did not finish
// and the server stored no notice of it.
let runNote: any = null

function startRun() {
  runConversation = activeConversation.value
  runNote = null
  if (runConversation) runConversation.run = newRun()
}

// setupMessage is what an agent lacking an AI provider says before anything
// is sent; '' for anything else.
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

// Where a failure can be fixed, for someone who may edit the active agent.
const fixLinks = computed<Record<string, string>>(() => {
  const agent = visibleAgents.value.find(
    (a: any) => String(a.agentID) === String(agentStore.activeAgentID),
  )
  if (!agent?.canUpdateAgent) return {}
  const settings = `/agentic/${agent.agentID}/edit`
  return {
    timeout: settings,
    budget: settings,
    model_unavailable: settings,
    provider_not_chosen: settings,
    provider_key: '/admin/system/llm-providers',
    no_provider: '/admin/system/llm-providers/new',
  }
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
        detail: failed.detail,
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
      const last = conv.messages[conv.messages.length - 1]
      if (note && last?.role !== 'notice') conv.messages.push(note)
    }
  },

  onStopped: (agentID: string) => {
    runNote = noticeMessage('stopped', {}, '', new Date().toISOString())
    addToRun(agentID, runNote)
  },

  onError: (err: any, agentID: string) => {
    runNote = noticeMessage(err?.code, err?.detail, err?.message, new Date().toISOString())
    addToRun(agentID, runNote)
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

// Every offered agent's stored conversations, each with its agent.
const agentIDs = computed(() => visibleAgents.value.map((a: any) => String(a.agentID)))

const historyEntries = computed(() =>
  agentIDs.value.flatMap(agentID =>
    (agentStore.getHistory(agentID) || []).map((conv: any) => ({ agentID, conv })),
  ),
)

const historyLoading = computed(() => agentIDs.value.some(id => agentStore.isHistoryLoading(id)))

function loadAllHistory() {
  return Promise.all(agentIDs.value.map(id => agentStore.loadHistory(id)))
}

watch(activeConversationIndex, () => {
  nextTick(() => chatMessagesRef.value?.scrollToBottom())
})

function agentLabel(agentID: string): string {
  const agent = visibleAgents.value.find((a: any) => String(a.agentID) === String(agentID))
  return agent?.meta?.short || agent?.handle || ''
}

const activeAgentLabel = computed(() => agentLabel(agentStore.activeAgentID))

// The agents a new chat may be with.
const agentChoices = computed(() =>
  visibleAgents.value.map((a: any) => ({ id: String(a.agentID), label: agentLabel(a.agentID) })),
)

// A conversation's name: its title, else its first question, whole.
function conversationName(conv: any): string {
  return conv?.title || firstQuestion(conv?.messages)
}

const chatTitle = computed(
  () => conversationName(activeConversation.value) || props.translations.newChat,
)

// --- The conversation list ---

const rootEl = ref<HTMLElement | null>(null)
const listPanel = ref<HTMLElement | null>(null)

// Beside the drawer the list needs this much window; with less it starts
// folded and opens over the page.
const ROOM_BESIDE = 1100

function roomBeside(): boolean {
  return typeof window !== 'undefined' && window.innerWidth >= ROOM_BESIDE
}

// Open with the drawer when there is room beside it; a page block's starts folded.
const listOpen = ref(props.listPlacement === 'beside' && roomBeside())

// The drawer slides in; the list waits for it to settle before measuring.
const besideReady = ref(props.listPlacement !== 'beside')
const listShown = computed(() => listOpen.value && besideReady.value)

// Where the list sits beside the drawer: against its left edge, as tall as it.
const besideRect = ref({ top: 0, left: 0, height: 0 })
const LIST_WIDTH = 280
const LIST_GAP = 8

const besideStyle = computed(() => ({
  top: `${besideRect.value.top}px`,
  left: `${Math.max(8, besideRect.value.left - LIST_WIDTH - LIST_GAP)}px`,
  height: `${besideRect.value.height}px`,
  width: `${LIST_WIDTH}px`,
}))

function besideHost(): HTMLElement | null {
  return (rootEl.value?.closest('.right-sidebar') as HTMLElement) || rootEl.value
}

function measureBeside() {
  const r = besideHost()?.getBoundingClientRect()
  if (r) besideRect.value = { top: r.top, left: r.left, height: r.height }
}

const listLabels = computed(() => ({
  newChat: props.translations.newChat,
  close: props.translations.list.close,
  empty: props.translations.history.empty,
  today: props.translations.run.today,
  yesterday: props.translations.run.yesterday,
  earlier: props.translations.list.earlier,
  working: props.translations.run.working,
  newReply: props.translations.list.newReply,
  failed: props.translations.list.failed,
  delete: props.translations.history.deleteTooltip,
  deleteConfirm: props.translations.list.deleteConfirm,
  moreActions: props.translations.list.moreActions,
}))

// Every conversation with the offered agents: the stored ones, and any open
// here that is not stored yet. The open one is marked, and so is one working
// or with a reply not seen. With several agents each names its agent.
const listItems = computed(() => {
  const active = activeConversation.value as any
  const several = agentIDs.value.length > 1
  const items: any[] = []
  const item = (agentID: string, fields: any) => ({
    agentID,
    agentLabel: several ? agentLabel(agentID) : undefined,
    ...fields,
  })

  for (const agentID of agentIDs.value) {
    const open = (agentStore.getAllConversations(agentID) || []) as any[]
    const stored = (agentStore.getHistory(agentID) || []) as any[]

    // Asked, but not stored yet: a run waiting for its conversation's ID.
    for (const conv of open) {
      if (conv.conversationID || !conv.messages?.length) continue
      items.push(
        item(agentID, {
          key: `open:${agentID}:${conv.id}`,
          label: firstQuestion(conv.messages) || props.translations.newChat,
          time: conv.messages?.[0]?.createdAt,
          active: conv === active,
          running: !!conv.run,
          failed: endsInFailure(conv.messages),
        }),
      )
    }

    for (const conv of stored) {
      const id = String(conv.aiConversationID)
      const tab = open.find(c => String(c.conversationID || '') === id)
      const question = firstQuestion(conv.messages)
      items.push(
        item(agentID, {
          key: `stored:${id}`,
          conversationID: id,
          label: tab?.title || conv.title || question || props.translations.history.untitled,
          question,
          time: conv.updatedAt || conv.createdAt,
          active: !!active && String(active.conversationID || '') === id,
          running: !!agentStore.running[id] || !!tab?.run,
          failed: endsInFailure(tab ? tab.messages : conv.messages),
          unseen: !!agentStore.unseen[id],
        }),
      )
    }

    // Open and stored, but not in the history read last (started since).
    for (const conv of open) {
      const id = conv.conversationID ? String(conv.conversationID) : ''
      if (!id || stored.some((h: any) => String(h.aiConversationID) === id)) continue
      const question = firstQuestion(conv.messages)
      items.push(
        item(agentID, {
          key: `stored:${id}`,
          conversationID: id,
          label: conversationName(conv) || props.translations.history.untitled,
          question,
          time: conv.messages?.[conv.messages.length - 1]?.createdAt,
          active: conv === active,
          running: !!conv.run || !!agentStore.running[id],
          failed: endsInFailure(conv.messages),
          unseen: !!agentStore.unseen[id],
        }),
      )
    }
  }

  return items
})

async function toggleList() {
  if (listOpen.value) {
    listOpen.value = false
    return
  }
  if (props.listPlacement === 'beside') measureBeside()
  listOpen.value = true
  // Read again on each open: other screens may have added conversations.
  await loadAllHistory()
}

// The list in a page block covers the chat, so it closes once used; beside
// the drawer it stays.
function closeOver() {
  if (props.listPlacement === 'over') listOpen.value = false
}

function onPickItem(item: any) {
  const agentID = item.agentID || agentStore.activeAgentID
  if (!agentID) return
  if (String(agentStore.activeAgentID) !== String(agentID)) agentStore.setActiveAgentID(agentID)
  const convs = (agentStore.getAllConversations(agentID) || []) as any[]
  const idx = item.conversationID
    ? convs.findIndex(c => String(c.conversationID || '') === item.conversationID)
    : convs.findIndex(c => `open:${agentID}:${c.id}` === item.key)

  if (idx >= 0) agentStore.setActiveConversationIndex(agentID, idx)
  else {
    const stored = (agentStore.getHistory(agentID) || []).find(
      (h: any) => String(h.aiConversationID) === item.conversationID,
    )
    if (stored) agentStore.openConversationFromHistory(agentID, stored)
  }
  if (item.conversationID) agentStore.markConversationSeen(item.conversationID)
  closeOver()
}

// A new chat, with the agent chosen for it; it reuses an empty one already
// open rather than stacking another.
function onNewChat(chosen?: string) {
  const agentID = chosen || agentStore.activeAgentID
  if (!agentID) return
  if (String(agentStore.activeAgentID) !== String(agentID)) agentStore.setActiveAgentID(agentID)
  const convs = (agentStore.getAllConversations(agentID) || []) as any[]
  const empty = convs.findIndex(c => !c.conversationID && !c.messages?.length && !c.run)
  if (empty >= 0) agentStore.setActiveConversationIndex(agentID, empty)
  else agentStore.startNewConversation(agentID)
  closeOver()
}

async function onDeleteItem(item: any) {
  const agentID = item.agentID || agentStore.activeAgentID
  if (!agentID || !item.conversationID) return
  await agentStore.deleteConversation(agentID, item.conversationID)
}

// The open conversation's reply has been seen.
watch(
  () => (activeConversation.value as any)?.conversationID,
  id => {
    if (id) agentStore.markConversationSeen(String(id))
  },
)

// Over a page block's chat, Escape or a press outside the list closes it.
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && listOpen.value) closeOver()
}
function onPointerDown(e: PointerEvent) {
  if (!listOpen.value || props.listPlacement !== 'over') return
  const target = e.target as HTMLElement
  if (listPanel.value?.contains(target)) return
  if (target?.closest?.('[data-testid="agent-list-toggle"]')) return
  // A confirm dialog or menu the list opened is part of it.
  if (target?.closest?.('.p-confirmdialog, .p-dialog-mask, .p-menu')) return
  closeOver()
}

// Beside the drawer: follow its size, and fold when the window gets too
// narrow for both.
let hostObserver: ResizeObserver | null = null
let settleTimer: ReturnType<typeof setTimeout> | null = null
function onResize() {
  if (props.listPlacement !== 'beside') return
  if (listOpen.value && !roomBeside()) listOpen.value = false
  measureBeside()
}

onMounted(() => {
  document.addEventListener('keydown', onKeydown)
  document.addEventListener('pointerdown', onPointerDown, true)
  window.addEventListener('resize', onResize)
  if (props.listPlacement !== 'beside') return
  if (typeof ResizeObserver !== 'undefined') {
    hostObserver = new ResizeObserver(() => measureBeside())
    const host = besideHost()
    if (host) hostObserver.observe(host)
  }
  settleTimer = setTimeout(() => {
    measureBeside()
    besideReady.value = true
  }, 320)
})
onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.removeEventListener('pointerdown', onPointerDown, true)
  window.removeEventListener('resize', onResize)
  hostObserver?.disconnect()
  if (settleTimer) clearTimeout(settleTimer)
})

// The list open from the start needs every agent's conversations.
watch(
  () => [listOpen.value, agentIDs.value.join()],
  ([open]) => {
    if (open && agentIDs.value.length) loadAllHistory()
  },
  { immediate: true },
)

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
