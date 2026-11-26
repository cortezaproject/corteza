import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'
import { getEventStream } from '@planetcrust/human-js'
import { applyRunEvent, newRun, toChatMessages } from '../components/agent/chatRun'
import {
  placeChoices,
  startingAgent,
  type AssistantPlace,
  type AssistantPlaceSettings,
} from '../components/agent/sidebarAgents'
import { useRightSidebarStore } from './useRightSidebarStore'

export const useAgentChatStore = defineStore('agentChat', () => {
  const $SystemAPI = inject<any>('$SystemAPI')
  const $Auth = inject<any>('$Auth', null)
  const availableAgents = ref<any[]>([])
  const activeAgentID = ref<string | null>(null)
  const conversations = ref<Record<string, any[]>>({})
  const activeConversationIndex = ref<Record<string, number>>({})

  // History — server-persisted past conversations, lazy-loaded per agent.
  const history = ref<Record<string, any[]>>({})
  const historyLoading = ref<Record<string, boolean>>({})
  const historyLoadedAt = ref<Record<string, number>>({})

  function setAvailableAgents(agents: any[]) {
    availableAgents.value = [...agents].sort((a, b) => {
      const nameA = a.meta?.short || a.handle || ''
      const nameB = b.meta?.short || b.handle || ''
      return nameA.localeCompare(nameB)
    })
    if (
      availableAgents.value.length > 0 &&
      (!activeAgentID.value || !availableAgents.value.find(a => a.agentID === activeAgentID.value))
    ) {
      activeAgentID.value = (
        startingAgent(availableAgents.value, 'assistant', places.value.assistant.agentID) ||
        availableAgents.value[0]
      ).agentID
    }
  }

  // What each place starts with and whether people pick another there: the
  // instance's assistant settings, handed over by the app before the agents
  // are read.
  const places = ref<Record<AssistantPlace, AssistantPlaceSettings>>({ home: {}, assistant: {} })

  function setPlaces(next: Partial<Record<AssistantPlace, AssistantPlaceSettings>>) {
    places.value = { home: next.home || {}, assistant: next.assistant || {} }
  }

  // The agents a person may start with in a place, its starting agent first.
  function placeAgents(place: AssistantPlace): any[] {
    return placeChoices(availableAgents.value, place, places.value[place])
  }

  // The agent a place starts with, or null when none is offered there.
  function startingAgentID(place: AssistantPlace): string | null {
    const agent = startingAgent(availableAgents.value, place, places.value[place].agentID)
    return agent ? String(agent.agentID) : null
  }

  // updateAvailableAgent puts a saved agent in place of the one the chat has,
  // so a change to how its chat shows (hideReasoning, hideToolUsage) applies
  // without a reload. An agent the chat does not offer is left out.
  function updateAvailableAgent(agent: any) {
    const i = availableAgents.value.findIndex(a => String(a.agentID) === String(agent?.agentID))
    if (i >= 0) availableAgents.value.splice(i, 1, agent)
  }

  function setActiveAgentID(agentID: string) {
    activeAgentID.value = agentID
  }

  function initConversation(agentID: string) {
    if (!conversations.value[agentID] || conversations.value[agentID].length === 0) {
      conversations.value[agentID] = [
        {
          id: 1,
          messages: [],
          conversationID: null,
        },
      ]
      activeConversationIndex.value[agentID] = 0
    }
  }

  function getConversation(agentID: string) {
    if (!conversations.value[agentID]) {
      initConversation(agentID)
    }
    const idx = activeConversationIndex.value[agentID] || 0
    return conversations.value[agentID][idx]
  }

  function getAllConversations(agentID: string) {
    if (!conversations.value[agentID]) {
      initConversation(agentID)
    }
    return conversations.value[agentID]
  }

  function addMessage(agentID: string, message: any) {
    if (!conversations.value[agentID]) initConversation(agentID)
    const idx = activeConversationIndex.value[agentID] || 0
    conversations.value[agentID][idx].messages.push(message)
  }

  function setConversationID(agentID: string, conversationID: string) {
    if (!conversations.value[agentID]) initConversation(agentID)
    const idx = activeConversationIndex.value[agentID] || 0
    conversations.value[agentID][idx].conversationID = conversationID
  }

  function setActiveConversationIndex(agentID: string, index: number) {
    if (conversations.value[agentID] && conversations.value[agentID][index]) {
      activeConversationIndex.value[agentID] = index
    }
  }

  function startNewConversation(agentID: string) {
    if (!conversations.value[agentID]) {
      initConversation(agentID)
      return
    }

    // Determine highest ID to avoid duplicate keys
    const maxId = conversations.value[agentID].reduce((acc, curr) => Math.max(acc, curr.id), 0)

    conversations.value[agentID].push({
      id: maxId + 1,
      messages: [],
      conversationID: null,
    })

    activeConversationIndex.value[agentID] = conversations.value[agentID].length - 1
  }

  function closeConversation(agentID: string, index: number) {
    if (!conversations.value[agentID]) return

    conversations.value[agentID].splice(index, 1)

    if (conversations.value[agentID].length === 0) {
      initConversation(agentID)
    } else {
      let currentActive = activeConversationIndex.value[agentID]
      if (index === currentActive) {
        // If closing current active, step back 1 or stay at 0
        activeConversationIndex.value[agentID] = Math.max(0, currentActive - 1)
      } else if (index < currentActive) {
        // If closing a tab before the active one, shift active index down
        activeConversationIndex.value[agentID] = currentActive - 1
      }
    }
  }

  function clearConversation(agentID: string) {
    conversations.value[agentID] = [
      {
        id: 1,
        messages: [],
        conversationID: null,
      },
    ]
    activeConversationIndex.value[agentID] = 0
  }

  // --- History (server-persisted) ---

  // The history reads under way, per agent
  const historyReads = new Map<string, Promise<void>>()

  // Callers that ask for an agent's history while it is being read share that read.
  function loadHistory(agentID: string): Promise<void> {
    if (!agentID) return Promise.resolve()
    let read = historyReads.get(agentID)
    if (!read) {
      read = readHistory(agentID).finally(() => historyReads.delete(agentID))
      historyReads.set(agentID, read)
    }
    return read
  }

  async function readHistory(agentID: string) {
    historyLoading.value = { ...historyLoading.value, [agentID]: true }
    try {
      const res = await $SystemAPI.aiConversationList({
        agentID,
        mine: true,
        deleted: 0,
        limit: 200,
      })
      const set = (res?.set || []) as any[]
      // Newest first; backend may already sort, but we don't trust it.
      set.sort((a, b) => {
        const ta = new Date(a.updatedAt || a.createdAt || 0).getTime()
        const tb = new Date(b.updatedAt || b.createdAt || 0).getTime()
        return tb - ta
      })
      history.value = { ...history.value, [agentID]: set }
      historyLoadedAt.value = { ...historyLoadedAt.value, [agentID]: Date.now() }
    } finally {
      historyLoading.value = { ...historyLoading.value, [agentID]: false }
    }
  }

  function getHistory(agentID: string): any[] {
    return history.value[agentID] || []
  }

  function isHistoryLoading(agentID: string): boolean {
    return !!historyLoading.value[agentID]
  }

  // Open a past conversation in a new tab (or focus existing tab if already open).
  function openConversationFromHistory(agentID: string, conv: any) {
    if (!agentID || !conv) return
    initConversation(agentID)

    const cid = String(conv.aiConversationID)
    const existingIdx = conversations.value[agentID].findIndex(
      (c: any) => c.conversationID && String(c.conversationID) === cid,
    )
    if (existingIdx >= 0) {
      activeConversationIndex.value[agentID] = existingIdx
      return
    }

    const messages = toChatMessages(conv.messages || [])

    // If the only tab is an empty, fresh one, reuse it instead of stacking.
    const current = conversations.value[agentID]
    const last = current[current.length - 1]
    if (
      current.length === 1 &&
      last &&
      !last.conversationID &&
      (!last.messages || last.messages.length === 0)
    ) {
      last.conversationID = cid
      last.messages = messages
      last.title = conv.title || ''
      last.startedBy = String(conv.createdBy || '')
      activeConversationIndex.value[agentID] = current.length - 1
      return
    }

    const maxId = current.reduce((acc, curr) => Math.max(acc, curr.id), 0)
    current.push({
      id: maxId + 1,
      messages,
      conversationID: cid,
      title: conv.title || '',
      startedBy: String(conv.createdBy || ''),
    })
    activeConversationIndex.value[agentID] = current.length - 1
  }

  // isMine tells a tab of the person's own conversation from one somebody
  // else started, opened from an agent's History; a new chat is theirs.
  function isMine(conv: any): boolean {
    const by = String(conv?.startedBy || '')
    const me = String($Auth?.user?.userID || '')
    return !by || by === '0' || !me || by === me
  }

  // Soft-delete a conversation server-side, then prune locally.
  async function deleteConversation(agentID: string, conversationID: string) {
    if (!agentID || !conversationID) return
    await $SystemAPI.aiConversationDelete({ aiConversationID: conversationID })

    // Remove from history list
    if (history.value[agentID]) {
      history.value[agentID] = history.value[agentID].filter(
        (c: any) => String(c.aiConversationID) !== String(conversationID),
      )
    }

    // Remove from any open tabs
    if (conversations.value[agentID]) {
      for (let i = conversations.value[agentID].length - 1; i >= 0; i--) {
        const c = conversations.value[agentID][i]
        if (c.conversationID && String(c.conversationID) === String(conversationID)) {
          closeConversation(agentID, i)
        }
      }
    }
  }

  // A question asked somewhere else (the home page's Ask bar) for the chat to
  // send as a new conversation once it is open and has an agent.
  const queuedPrompt = ref('')

  function queuePrompt(text: string) {
    queuedPrompt.value = (text || '').trim()
  }

  function takeQueuedPrompt(): string {
    const text = queuedPrompt.value
    queuedPrompt.value = ''
    return text
  }

  // --- Runs in progress ---
  //
  // A run belongs to the server, not to the screen that started it: closing
  // the drawer or the tab leaves it going. `running` is every run of the
  // person's that the server reports, by conversation ID; a conversation tab
  // that shows one carries it as `run` while it goes.

  const running = ref<Record<string, { agentID: string; startedAt: string }>>({})

  // A reply arrived while the drawer was closed.
  const unseenReply = ref(false)

  // Conversations whose run ended while nobody was looking at them.
  const unseen = ref<Record<string, boolean>>({})

  function markConversationSeen(conversationID: string) {
    if (!unseen.value[conversationID]) return
    const { [conversationID]: _, ...rest } = unseen.value
    unseen.value = rest
  }

  // The conversation the drawer shows right now, when it is open.
  function onScreen(conversationID: string): boolean {
    if (!useRightSidebarStore().isOpen('agent') || !activeAgentID.value) return false
    const list = conversations.value[activeAgentID.value] || []
    const open = list[activeConversationIndex.value[activeAgentID.value] || 0]
    return String(open?.conversationID || '') === conversationID
  }

  const anyRunning = computed(
    () =>
      Object.keys(running.value).length > 0 ||
      Object.values(conversations.value).some(list => list.some((c: any) => c.run)),
  )

  function markSeen() {
    unseenReply.value = false
  }

  function findConversation(conversationID: string) {
    for (const list of Object.values(conversations.value)) {
      const conv = list.find((c: any) => String(c.conversationID || '') === String(conversationID))
      if (conv) return conv
    }
    return null
  }

  // syncRunning reads the person's runs in progress from the server.
  async function syncRunning() {
    try {
      const res = await $SystemAPI.aiConversationRunning()
      const next: Record<string, any> = {}
      for (const r of res?.set || []) {
        next[String(r.conversationID)] = { agentID: String(r.agentID), startedAt: r.startedAt }
      }
      running.value = next
    } catch {
      // an older server has no runs list
    }
  }

  // handleRealtime takes the server's word that one of the person's runs
  // started or finished; true when the message was one.
  function handleRealtime(msg: any): boolean {
    if (msg?.['@type'] === 'aiConversationTitle') {
      nameConversation(msg['@value'] || {})
      return true
    }
    if (msg?.['@type'] !== 'agentRun') return false
    const v = msg['@value'] || {}
    const id = String(v.conversationID || '')
    if (!id) return true

    if (v.state === 'started') {
      running.value = {
        ...running.value,
        [id]: { agentID: String(v.agentID), startedAt: v.startedAt },
      }
      return true
    }

    const { [id]: _, ...rest } = running.value
    running.value = rest
    if (!useRightSidebarStore().isOpen('agent')) unseenReply.value = true
    if (!onScreen(id)) unseen.value = { ...unseen.value, [id]: true }

    // A tab showing the conversation without following its stream catches up.
    const conv = findConversation(id)
    if (conv && !conv.run?.following) {
      conv.run = undefined
      refreshConversation(conv)
    }
    return true
  }

  // nameConversation gives a conversation the title its first run was named
  // with, in its open tab and in the history lists.
  function nameConversation({
    conversationID,
    title,
  }: {
    conversationID?: string
    title?: string
  }) {
    const id = String(conversationID || '')
    if (!id || !title) return
    const conv = findConversation(id)
    if (conv) conv.title = title
    for (const [agentID, list] of Object.entries(history.value)) {
      if (!list.some((c: any) => String(c.aiConversationID) === id)) continue
      history.value[agentID] = list.map((c: any) =>
        String(c.aiConversationID) === id ? { ...c, title } : c,
      )
    }
  }

  // refreshConversation replaces a tab's messages with the stored ones, times
  // and steps included.
  async function refreshConversation(conv: any): Promise<boolean> {
    if (!conv?.conversationID) return false
    try {
      const fresh = await $SystemAPI.aiConversationRead({ aiConversationID: conv.conversationID })
      conv.messages = toChatMessages(fresh?.messages || [])
      conv.title = fresh?.title || conv.title || ''
      return true
    } catch {
      return false
    }
  }

  // followRun shows a run that started elsewhere in its conversation's tab:
  // everything it did so far, then the rest as it happens.
  async function followRun(conv: any, startedAt?: string) {
    conv.run = newRun(startedAt ? new Date(startedAt).getTime() : Date.now())
    try {
      await getEventStream(
        $SystemAPI,
        $SystemAPI.aiConversationStreamEndpoint({ aiConversationID: conv.conversationID }),
        e => conv.run && applyRunEvent(conv.run, e.event, e.data),
      )
    } catch {
      // over before it could be followed: the stored conversation says how it ended
    }
    conv.run = undefined
    await refreshConversation(conv)
  }

  // attachRunning opens and follows the agent's runs in progress that no tab
  // here is showing. A run this tab started and has not heard the ID of yet is
  // left alone: it is one of those.
  async function attachRunning(agentID: string) {
    const list = getAllConversations(agentID)
    if (list.some((c: any) => c.run && !c.conversationID)) return

    for (const [id, r] of Object.entries(running.value)) {
      if (r.agentID !== String(agentID)) continue
      const open = findConversation(id)
      if (open?.run) continue

      if (open) {
        followRun(open, r.startedAt)
        continue
      }
      try {
        const conv = await $SystemAPI.aiConversationRead({ aiConversationID: id })
        if (findConversation(id)?.run) continue
        openConversationFromHistory(agentID, conv)
        const tab = findConversation(id)
        if (tab) followRun(tab, r.startedAt)
      } catch {
        // gone, or not readable here
      }
    }
  }

  // stopRun ends the run going on in a conversation. One still waiting for its
  // conversation is stopped as soon as it has one.
  async function stopRun(conv: any) {
    if (!conv?.run) return
    if (!conv.conversationID) {
      conv.run.stopAsked = true
      return
    }
    try {
      await $SystemAPI.aiConversationStop({ aiConversationID: conv.conversationID })
    } catch {
      // already over
    }
  }

  return {
    running,
    unseenReply,
    unseen,
    markConversationSeen,
    anyRunning,
    markSeen,
    findConversation,
    syncRunning,
    handleRealtime,
    refreshConversation,
    followRun,
    attachRunning,
    stopRun,
    queuedPrompt,
    queuePrompt,
    takeQueuedPrompt,
    availableAgents,
    places,
    setPlaces,
    placeAgents,
    startingAgentID,
    activeAgentID,
    conversations,
    activeConversationIndex,
    history,
    historyLoading,
    historyLoadedAt,
    setAvailableAgents,
    updateAvailableAgent,
    setActiveAgentID,
    initConversation,
    getConversation,
    getAllConversations,
    addMessage,
    setConversationID,
    setActiveConversationIndex,
    startNewConversation,
    closeConversation,
    clearConversation,
    loadHistory,
    getHistory,
    isHistoryLoading,
    openConversationFromHistory,
    isMine,
    deleteConversation,
  }
})
