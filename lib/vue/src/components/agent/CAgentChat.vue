<template>
  <div ref="rootEl" class="relative flex flex-col min-h-0 flex-1">
    <!-- Header: the open conversation, and the agent it is with; in the
         element `headerTo` names (the shell's topbar title) when given -->
    <Teleport :to="headerTo || 'body'" :disabled="!headerTo" defer>
      <div
        :class="
          headerTo
            ? 'flex items-center gap-3 min-w-0'
            : 'flex items-center gap-2 px-3 h-[48px] border-b border-surface shrink-0'
        "
      >
        <CAgentFace v-bind="activeAgentFace" :size="headerTo ? 'md' : 'sm'" />
        <div class="flex-1 min-w-0" data-testid="agent-chat-title">
          <span
            v-if="visibleAgents.length === 0"
            class="font-semibold text-base text-color whitespace-normal break-words block"
          >
            {{ translations.noAgents }}
          </span>
          <template v-else>
            <span
              :class="
                headerTo
                  ? 'block whitespace-normal break-words text-lg font-semibold leading-tight text-color'
                  : 'text-item-title block'
              "
            >
              {{ chatTitle }}
            </span>
            <span class="text-caption block" data-testid="agent-chat-agent">
              {{ activeAgentLabel }}
            </span>
          </template>
        </div>
        <!-- Brings the folded conversation list back -->
        <Button
          v-if="listPlacement !== 'none' && activeAgentID && visibleAgents.length > 0 && !listShown"
          icon="pi pi-bars"
          severity="secondary"
          variant="text"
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
    </Teleport>

    <!-- The person's conversations. In the drawer the list stays beside it,
         over the page; in a page block it slides over the chat; with 'none'
         the host shows it (CAgentConversations). -->
    <Teleport v-if="listPlacement !== 'none'" to="body" :disabled="listPlacement !== 'beside'">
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
              ? 'right-sidebar-list fixed z-50 overflow-hidden'
              : 'absolute inset-y-0 start-0 z-20 w-[min(280px,90%)] bg-[var(--p-content-background)] border-e border-surface shadow-lg'
          "
          :style="listPlacement === 'beside' ? besideStyle : undefined"
          data-testid="agent-list-panel"
        >
          <CConversationList
            :deletable="!readonly"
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
      :draft-key="draftKey"
      :conversation-key="conversationKey"
      :messages="filteredMessages"
      :executing="executing"
      :run="activeRun"
      :hide-thinking="!!activeAgentMeta?.hideReasoning"
      :hide-tool-usage="!!activeAgentMeta?.hideToolUsage"
      :hide-views="!!activeAgentMeta?.hideViews"
      :disabled="readonly || !activeAgentID || !!setupNotice || !ownConversation"
      :placeholder="composerPlaceholder"
      :thinking-label="translations.thinking"
      :labels="translations.run"
      :failure="translations.failure"
      :fix-links="fixLinks"
      :retryable="ownConversation"
      :attachable="takesFiles"
      :files="composerFiles"
      :files-ready="picked.ready.value"
      :file-labels="translations.files"
      stoppable
      @send="onSend"
      @retry="onRetry"
      @attach="picked.attach"
      @remove="picked.remove"
      @open-file="openFile"
      @new-chat="onNewChat()"
      @stop="onStop"
    >
      <template #empty>
        <!-- An agent that cannot run yet says what it lacks before anything is sent. -->
        <div
          v-if="setupNotice"
          class="rt-content chat-md text-color"
          data-testid="agent-setup"
          v-html="linksInNewTab(renderMarkdown(setupNotice))"
        />
        <template v-else>{{ translations.empty }}</template>
      </template>

      <!-- What the agent stopped to ask about. It sits above the composer
           rather than in the message list: it is a decision to make, not a
           turn that happened. -->
      <template v-if="pending && !readonly" #beforeComposer>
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
              <div v-if="change" class="text-sm text-muted-color" data-testid="agent-approval-body">
                <template v-for="(part, i) in changeBody" :key="i">
                  <span v-if="part.name" class="text-color font-medium">{{ part.text }}</span>
                  <template v-else>{{ part.text }}</template>
                </template>
              </div>
              <div v-else class="text-sm text-muted-color" data-testid="agent-approval-body">
                {{ translations.approval.body(pending.label) }}
              </div>
              <div v-if="pending.risk === 'destructive'" class="text-sm text-red-500 mt-1">
                {{ translations.approval.destructive }}
              </div>
            </div>
          </div>
          <CRecordChangeView v-if="change" :change="change" @open="openLink" />
          <div class="flex flex-wrap gap-2 justify-end">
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
              @click="onApprove('once')"
            />
            <Button
              :label="translations.approval.allowChat(pending.label)"
              size="small"
              :severity="pending.allChanges ? 'secondary' : undefined"
              :outlined="pending.allChanges"
              data-testid="agent-approval-tool"
              @click="onApprove('tool')"
            />
            <Button
              v-if="pending.allChanges"
              :label="translations.approval.allowAll"
              size="small"
              data-testid="agent-approval-all"
              @click="onApprove('all')"
            />
          </div>
          <div v-if="pending.allChanges" class="text-xs text-muted-color text-end">
            {{ translations.approval.allowAllNote }}
          </div>
        </div>
      </template>
    </CChatMessages>
    <CFileViewer
      :file="viewed"
      :url="viewedURL"
      testid="chat-file-viewer"
      @close="viewed = null"
      @download="downloadFile"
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
  onMounted,
  ref,
  watch,
} from 'vue'
import { postEventStream, renderMarkdown } from '@planetcrust/human-js'
import { linksInNewTab } from './chatLinks'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useAgentTurn, type ApprovalScope } from '../../composables/useAgentTurn'
import CChatMessages from './CChatMessages.vue'
import CFileViewer from '../card/CFileViewer.vue'
import { isPDFFile, isPictureFile } from '../../utils/files'
import CAgentFace from './CAgentFace.vue'
import { agentFace } from './agentFace'
import { loadSidebarAgents } from './sidebarAgents'
import CConversationList from './CConversationList.vue'
import type { AgentChatTranslations } from './translations'
import { applyRunEvent, newRun, noticeMessage, toChatMessages, type ChatFile } from './chatRun'
import { usePickedFiles } from '../../composables/usePickedFiles'
import { conversationName, useConversationList } from './conversationList'
import { finePointer } from '../../utils/chatDrafts'
import { afterSlide } from '../../utils/slideEnd'
import { parseRecordChange } from '../chat-views/recordChange'

const CRecordChangeView = defineAsyncComponent(() => import('../chat-views/CRecordChangeView.vue'))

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
  // page, or 'over' the chat itself (a page block); 'none' when the host shows
  // it beside the chat (the Assistant page's sidebar).
  listPlacement: {
    type: String as () => 'beside' | 'over' | 'none',
    default: 'over',
  },
  // Whether the list beside the chat is open when the chat opens, given the
  // room; false waits for ☰ (the agent editor, where it would cover the form).
  listOpen: {
    type: Boolean,
    default: true,
  },
  // The selector of an element outside the chat that shows its header (the
  // Assistant page puts it in the shell's topbar title); none keeps it on top.
  headerTo: {
    type: String,
    default: '',
  },
  // When true, on first mount lazily load and hydrate the most recent past
  // conversation for the active agent into the (single) tab.
  autoResume: {
    type: Boolean,
    default: false,
  },
  // Conversations are shown, but nothing is sent, approved or deleted.
  readonly: {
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

// Each finished turn, for a host that shows how it was produced (the agent
// editor's Inspect): the question it answered ('' for an approval), the
// conversation, and exec's whole response or what failed.
const emit = defineEmits<{
  // Whether the list is open against the drawer, which squares its corners
  // on that side to read as one card with it.
  besideList: [shown: boolean]
  turn: [
    turn: {
      agentID: string
      conversationID: string | null
      prompt: string
      response?: any
      error?: string
    },
  ]
}>()

// The question the turn in flight answers.
let turnPrompt = ''

const $SystemAPI = inject<any>('$SystemAPI')
const $Auth = inject<any>('$Auth')
const agentStore = useAgentChatStore()

// When the caller (e.g. the page block) passes an explicit allowlist, we
// resolve agents directly via the API and bypass the agent offer entirely — the
// editor's choice in the configurator is authoritative. The shared store is
// reserved for sidebar mode (no allowlist), so it isn't polluted by
// block-only agents.
const localAgents = ref<any[]>([])

const usingAllowlist = computed(
  () => Array.isArray(props.allowedAgentIDs) && props.allowedAgentIDs.length > 0,
)

// The agent whose conversation is open. A chat scoped to its own agents (a
// page block, the agent editor) keeps its own, so testing an agent there does
// not move the drawer and the Assistant page onto it; every other chat shares
// the store's.
const localActiveAgentID = ref<string | null>(null)
const activeAgentID = computed<string | null>(() =>
  usingAllowlist.value ? localActiveAgentID.value : agentStore.activeAgentID,
)
function setActiveAgentID(agentID: string) {
  if (usingAllowlist.value) localActiveAgentID.value = agentID
  else agentStore.setActiveAgentID(agentID)
}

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

    agentStore.setAvailableAgents(await loadSidebarAgents($SystemAPI, $Auth?.user))
  } catch {
    // silent
  }
}

onMounted(async () => {
  // Allowlist callers always fetch their own list; sidebar callers reuse the
  // store across the session, read again while an agent in it still lacks a
  // provider, which may have been added since.
  if (usingAllowlist.value) {
    if (localAgents.value.length === 0) await fetchAvailableAgents()
  } else if (
    agentStore.availableAgents.length === 0 ||
    agentStore.availableAgents.some((a: any) => a.setup)
  ) {
    await fetchAvailableAgents()
  }

  // Reconcile activeAgentID against what the caller allows.
  if (visibleAgents.value.length > 0) {
    const currentOK =
      activeAgentID.value &&
      visibleAgents.value.find(a => String(a.agentID) === String(activeAgentID.value))

    if (!currentOK) {
      const preferred =
        (props.defaultAgentID &&
          visibleAgents.value.find(a => String(a.agentID) === String(props.defaultAgentID))) ||
        visibleAgents.value[0]
      if (preferred) setActiveAgentID(preferred.agentID)
    }
  }

  if (props.autoResume && activeAgentID.value) {
    await maybeResumeLatest(activeAgentID.value)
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
  () => [mounted.value, activeAgentID.value, Object.keys(agentStore.running).join()],
  () => {
    if (usingAllowlist.value || !mounted.value || !activeAgentID.value) return
    agentStore.attachRunning(activeAgentID.value)
  },
)

watch(
  () => [mounted.value, agentStore.queuedPrompt, activeAgentID.value],
  () => {
    if (usingAllowlist.value || !mounted.value || !activeAgentID.value) return
    if (!agentStore.queuedPrompt || executing.value) return
    const text = agentStore.takeQueuedPrompt()
    const current = activeConversation.value as any
    if (current?.messages?.length) agentStore.startNewConversation(activeAgentID.value)
    onSend(text)
  },
)

const activeConversation = computed(() => {
  if (!activeAgentID.value) return null
  return agentStore.getConversation(activeAgentID.value)
})

// A conversation somebody else started, opened from an agent's History, is
// read here and never continued.
const ownConversation = computed(() => agentStore.isMine(activeConversation.value))

const composerPlaceholder = computed(() => {
  if (setupNotice.value) return props.translations.setup.waiting
  if (!ownConversation.value) return props.translations.notYours
  return props.translations.placeholder
})

const conversations = computed(() => {
  if (!activeAgentID.value) return []
  return agentStore.getAllConversations(activeAgentID.value) || []
})

const filteredMessages = computed(() => {
  if (!activeConversation.value) return []
  return (activeConversation.value as any).messages.filter(
    (m: any) => m.role === 'notice' || m.content || m.thinking || m.views?.length,
  )
})

// The run going on in the open conversation, if any.
const activeRun = computed(() => (activeConversation.value as any)?.run || null)

// The active agent's meta: whether its chat shows thinking and tool usage.
const activeAgentMeta = computed(
  () =>
    visibleAgents.value.find((a: any) => String(a.agentID) === String(activeAgentID.value))?.meta,
)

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
    (a: any) => String(a.agentID) === String(activeAgentID.value),
  )
  return agent?.setup ? setupMessage(agent.setup, agent.agentID) : ''
})

// Where a failure can be fixed, for someone who may edit the active agent.
const fixLinks = computed((): Record<string, string> => {
  const agent = visibleAgents.value.find(
    (a: any) => String(a.agentID) === String(activeAgentID.value),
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
  agentID: () => activeAgentID.value,
  conversationID: () => (activeConversation.value as any)?.conversationID,
  exec: (req: any) => $SystemAPI.agentExec(req),
  // A client without the streaming route runs whole turns.
  stream: typeof $SystemAPI?.agentExecStreamEndpoint === 'function' ? streamRun : undefined,

  onReply: (content: string, res: any, agentID: string) => {
    addToRun(agentID, {
      role: 'agent',
      content,
      thinking: res?.thinking || '',
      ...(res?.sources?.length ? { sources: res.sources } : {}),
    })
  },

  onResponse: (res: any, agentID: string) => {
    emit('turn', {
      agentID,
      conversationID: res?.conversationID || runConversation?.conversationID || null,
      prompt: turnPrompt,
      response: res,
    })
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
    emit('turn', {
      agentID,
      conversationID: runConversation?.conversationID || null,
      prompt: turnPrompt,
      error: err?.message || '',
    })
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

// Every offered agent's conversations, as the list shows them.
const list = useConversationList({
  agents: () => visibleAgents.value,
  // The drawer and the Assistant page start new chats as the instance says;
  // a chat scoped to its own agents offers all of them.
  choices: usingAllowlist.value ? undefined : () => agentStore.placeAgents('assistant'),
  translations: () => props.translations,
  activeAgentID: () => activeAgentID.value,
  setActiveAgentID,
})
const {
  agentIDs,
  historyLoading,
  loadAllHistory,
  agentLabel,
  agentChoices,
  labels: listLabels,
  items: listItems,
} = list

// The open conversation's tab: it outlives a refresh and the first reply's
// stored ID, and changes when another conversation opens.
const conversationKey = computed(() => {
  const conv = activeConversation.value as any
  return conv ? `${activeAgentID.value}:${conv.id}` : ''
})

// The files picked for the next question, uploaded to the open
// conversation's agent; switching conversation takes them back.
const takesFiles = computed(() => !!activeAgentMeta.value?.acceptFiles && ownConversation.value)
const picked = usePickedFiles({
  scope: () => conversationKey.value,
  max: 10,
  maxBytes: 25 * 1024 * 1024,
  upload: (scope, file, progress) => uploadFile(scope.split(':')[0], file, progress),
  discard: (scope, att) =>
    $SystemAPI.agentFileDiscard({ agentID: scope.split(':')[0], attachmentID: att.attachmentID }),
  tooLarge: () => props.translations.files.tooLarge,
  failed: (err: any) => err?.said || props.translations.files.uploadFailed,
  tooMany: max => props.translations.files.tooMany(max),
})
watch(conversationKey, (_, before) => {
  if (before) picked.drop(before)
})

// The picked files as the composer shows them. For an agent whose provider
// reads scans, a PDF or picture sent up but not answered yet is being read,
// and one read only in part says how far.
const readsScans = computed(() => takesFiles.value && !!activeAgentMeta.value?.readScans)
const composerFiles = computed(() =>
  picked.files.value.map(f => {
    const att = f.attachment
    if (f.failed) return f
    if (!att && f.progress >= 1 && readsScans.value) {
      if (isPicture(f.name))
        return { ...f, busy: true, note: props.translations.files.readingPicture }
      if (/\.pdf$/i.test(f.name))
        return { ...f, busy: true, note: props.translations.files.readingScan }
    }
    if (att?.pages > att?.pagesRead) {
      return { ...f, note: props.translations.files.readPages(att.pagesRead, att.pages) }
    }
    return f
  }),
)

// isPicture is a PNG, JPEG, WebP or GIF, the pictures an agent's provider reads.
function isPicture(name: string) {
  return /\.(png|jpe?g|webp|gif)$/i.test(name)
}

// uploadFile uploads a file for the agent's next question; a refusal carries
// the server's reason as said.
async function uploadFile(agentID: string, file: File, progress: (_share: number) => void) {
  const fd = new FormData()
  fd.append('upload', file)
  let data: any
  try {
    // multipart, so the client's default application/json is cleared and
    // axios sets the boundary
    ;({ data } = await $SystemAPI.api().post($SystemAPI.agentFileUploadEndpoint({ agentID }), fd, {
      headers: { 'Content-Type': undefined },
      onUploadProgress: (e: any) => progress(e.total ? e.loaded / e.total : 0),
    }))
  } catch (err: any) {
    throw Object.assign(new Error('upload failed'), { said: err?.response?.data?.error?.message })
  }
  if (data?.error) throw Object.assign(new Error('upload failed'), { said: data.error.message })
  const att = data?.response || data
  if (!att?.attachmentID) throw new Error('no attachment id')
  return att
}

// A file a question in the open conversation was sent with, fetched with the
// person's sign-in.
async function fileBlob(f: ChatFile): Promise<Blob> {
  const conv = activeConversation.value as any
  if (!conv?.conversationID) throw new Error('no conversation')
  const { data } = await $SystemAPI.api().get(
    $SystemAPI.aiConversationFileOriginalEndpoint({
      aiConversationID: conv.conversationID,
      attachmentID: f.attachmentID,
    }),
    { responseType: 'blob' },
  )
  return data
}

// A picture or PDF opens in the viewer; any other file is saved.
const viewed = ref<ChatFile | null>(null)
const viewedURLs = new Map<string, Promise<string>>()

function openFile(f: ChatFile) {
  if (isPDFFile(f) || isPictureFile(f)) viewed.value = f
  else downloadFile(f)
}

function viewedURL(f: ChatFile): Promise<string> {
  let url = viewedURLs.get(f.attachmentID)
  if (!url) {
    url = fileBlob(f).then(b => URL.createObjectURL(b))
    url.catch(() => viewedURLs.delete(f.attachmentID))
    viewedURLs.set(f.attachmentID, url)
  }
  return url
}

async function downloadFile(f: ChatFile) {
  const url = URL.createObjectURL(await fileBlob(f))
  const a = document.createElement('a')
  a.href = url
  a.download = f.name
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}

onBeforeUnmount(() => {
  for (const url of viewedURLs.values()) url.then(u => URL.revokeObjectURL(u)).catch(() => {})
})

// What is typed and not sent stays with its conversation: the person's, per
// agent; every new chat of an agent shares one, since opening a conversation
// can take over the new chat's tab.
const draftKey = computed(() => {
  const conv = activeConversation.value as any
  const me = String($Auth?.user?.userID || '')
  if (!conv || !me || !activeAgentID.value) return ''
  return `assistant.${me}.${activeAgentID.value}.${conv.conversationID || 'new'}`
})

// The drawer and the Assistant page put the caret in the box as they open and
// as another conversation is picked; a chat on a page leaves focus alone, and
// so does a touch screen.
watch(
  () => [mounted.value, draftKey.value],
  () => {
    if (!mounted.value || usingAllowlist.value || !finePointer()) return
    nextTick(() => chatMessagesRef.value?.focus())
  },
)

const activeAgentLabel = computed(() => agentLabel(activeAgentID.value as string))
const activeAgentFace = computed(() =>
  agentFace(
    visibleAgents.value.find((a: any) => String(a.agentID) === String(activeAgentID.value)),
  ),
)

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

// Open with the drawer when there is room beside it, unless the host waits
// for ☰; a page block's starts folded.
const listOpen = ref(props.listPlacement === 'beside' && props.listOpen && roomBeside())

// The drawer slides in; the list waits for it to settle before measuring.
const besideReady = ref(props.listPlacement !== 'beside')
const listShown = computed(() => listOpen.value && besideReady.value)
watch(listShown, shown => {
  if (props.listPlacement === 'beside') emit('besideList', shown)
})

// Where the list sits beside the drawer: flush against its left edge, as
// tall as it, never past the window's.
const besideRect = ref({ top: 0, left: 0, height: 0 })
const LIST_WIDTH = 280

const besideStyle = computed(() => ({
  top: `${besideRect.value.top}px`,
  left: `${Math.max(0, besideRect.value.left - LIST_WIDTH)}px`,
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
  list.pick(item)
  closeOver()
}

// A new chat, with the agent chosen for it.
function onNewChat(chosen?: string) {
  list.startNew(chosen)
  closeOver()
}

const onDeleteItem = (item: any) => (props.readonly ? undefined : list.remove(item))

// The conversation a mounted chat shows is seen, a reply that lands in it
// included.
watch(
  () => {
    const id = (activeConversation.value as any)?.conversationID
    return id && agentStore.unseen[String(id)] ? String(id) : ''
  },
  id => {
    if (id) agentStore.markConversationSeen(id)
  },
  { immediate: true },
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
let unmounted = false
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
  afterSlide(besideHost()).then(() => {
    if (unmounted) return
    measureBeside()
    besideReady.value = true
  })
})
onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.removeEventListener('pointerdown', onPointerDown, true)
  window.removeEventListener('resize', onResize)
  hostObserver?.disconnect()
  picked.drop()
  unmounted = true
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
  () => activeAgentID.value,
  async (id, prev) => {
    if (!id || id === prev) return
    if (props.autoResume) await maybeResumeLatest(id)
  },
)

// The turn itself is shared with the agent editor's chat; what this one does
// with it — conversations kept in the store, a context provider from the page
// around it — is its own.
const { pending, deny: onDeny } = turn

// A link from the waiting call's preview opens beside the chat, which keeps
// waiting for the answer.
function openLink(url: string) {
  window.open(url, '_blank', 'noopener,noreferrer')
}

// What the waiting call would change, when its tool previewed it.
const change = computed(() => parseRecordChange(pending.value?.preview))

// The card's sentence for a previewed change, the record's name set apart.
const changeBody = computed(() => {
  const c = change.value
  if (!c) return []
  if (!c.title) return [{ text: props.translations.approval.update('', c.module), name: false }]
  const mark = '\u0000'
  const [before, after = ''] = props.translations.approval.update(mark, c.module).split(mark)
  return [
    { text: before, name: false },
    { text: c.title, name: true },
    { text: after, name: false },
  ]
})

async function onApprove(scope: ApprovalScope) {
  if (props.readonly) return
  turnPrompt = ''
  startRun()
  await turn.approve(scope)
}

// again is the files of a question asked again; otherwise those picked go.
async function onSend(input: string, again?: ChatFile[]) {
  if (props.readonly) return
  if (!activeAgentID.value) return

  const files: ChatFile[] =
    again || picked.take().map((a: any) => ({ attachmentID: String(a.attachmentID), name: a.name }))
  agentStore.addMessage(activeAgentID.value, {
    role: 'user',
    content: input,
    createdAt: new Date().toISOString(),
    ...(files.length ? { files } : {}),
  })
  turnPrompt = input
  startRun()
  await turn.send(
    input,
    files.map(f => f.attachmentID),
  )
}

// A question asked again goes with the files it was first sent with.
function onRetry(question: string) {
  if (props.readonly) return
  const msgs = (activeConversation.value as any)?.messages || []
  const asked = [...msgs].reverse().find((m: any) => m.role === 'user')
  onSend(question, asked?.files || [])
}

defineExpose({
  reloadAvailableAgents: fetchAvailableAgents,
  refreshActiveConversation: async () => {
    // A run in flight is writing into the conversation; replacing its
    // messages now would cut the reply off. It refreshes itself on settling.
    if (!activeAgentID.value || executing.value) return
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
    if (!activeAgentID.value) return
    await agentStore.loadHistory(activeAgentID.value)
  },
})
</script>
