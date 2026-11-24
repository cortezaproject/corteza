import { computed } from 'vue'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import type { AgentChatTranslations } from './translations'
import { endsInFailure } from './chatRun'

// A conversation's first question, whole.
export function firstQuestion(messages: any[]): string {
  const firstUser = (messages || []).find((m: any) => m.role === 'user' && m.content)
  return firstUser ? String(firstUser.content).replace(/\s+/g, ' ').trim() : ''
}

// A conversation's name: its title, else its first question, whole.
export function conversationName(conv: any): string {
  return conv?.title || firstQuestion(conv?.messages)
}

// The person's conversations with the agents a chat offers, as the
// conversation list shows them, and what picking, starting and deleting one
// does to the shared store. The chat's own list and the Assistant page's
// sidebar list are both this.
export function useConversationList(opts: {
  agents: () => any[]
  // The agents a new chat may be with, the one it starts with first; the
  // chat's agents when not given.
  choices?: () => any[]
  translations: () => AgentChatTranslations
  // The agent whose conversation is open, and how to open another's. The
  // store's own by default; a chat scoped to its agents keeps its own.
  activeAgentID?: () => string | null
  setActiveAgentID?: (agentID: string) => void
}) {
  const agentStore = useAgentChatStore()
  const tr = () => opts.translations()
  const activeID = () => (opts.activeAgentID ? opts.activeAgentID() : agentStore.activeAgentID)
  const setActive = (agentID: string) =>
    opts.setActiveAgentID ? opts.setActiveAgentID(agentID) : agentStore.setActiveAgentID(agentID)

  const agentIDs = computed(() => opts.agents().map((a: any) => String(a.agentID)))

  const historyLoading = computed(() => agentIDs.value.some(id => agentStore.isHistoryLoading(id)))

  function loadAllHistory() {
    return Promise.all(agentIDs.value.map(id => agentStore.loadHistory(id)))
  }

  function agentLabel(agentID: string): string {
    const agent = opts.agents().find((a: any) => String(a.agentID) === String(agentID))
    return agent?.meta?.short || agent?.handle || ''
  }

  // The agents a new chat may be with; given choices mark the first as the
  // one a new chat starts with.
  const agentChoices = computed(() =>
    (opts.choices ? opts.choices() : opts.agents()).map((a: any, i: number) => ({
      id: String(a.agentID),
      label: agentLabel(a.agentID),
      isDefault: !!opts.choices && i === 0,
    })),
  )

  const labels = computed(() => ({
    newChat: tr().newChat,
    close: tr().list.close,
    empty: tr().history.empty,
    today: tr().run.today,
    yesterday: tr().run.yesterday,
    earlier: tr().list.earlier,
    defaultAgent: tr().list.defaultAgent,
    working: tr().run.working,
    newReply: tr().list.newReply,
    failed: tr().list.failed,
    delete: tr().history.deleteTooltip,
    deleteConfirm: tr().list.deleteConfirm,
    moreActions: tr().list.moreActions,
  }))

  const activeConversation = computed(() => {
    const id = activeID()
    return id ? agentStore.getConversation(id) : null
  })

  // Every conversation with the offered agents: the stored ones, and any open
  // here that is not stored yet. The open one is marked, and so is one working
  // or with a reply not seen. A row names no agent; the chat's header does.
  const items = computed(() => {
    const active = activeConversation.value as any
    const out: any[] = []
    const item = (agentID: string, fields: any) => ({ agentID, ...fields })

    for (const agentID of agentIDs.value) {
      const open = (agentStore.getAllConversations(agentID) || []) as any[]
      const stored = (agentStore.getHistory(agentID) || []) as any[]

      // Asked, but not stored yet: a run waiting for its conversation's ID.
      for (const conv of open) {
        if (conv.conversationID || !conv.messages?.length) continue
        out.push(
          item(agentID, {
            key: `open:${agentID}:${conv.id}`,
            label: firstQuestion(conv.messages) || tr().newChat,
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
        out.push(
          item(agentID, {
            key: `stored:${id}`,
            conversationID: id,
            label: tab?.title || conv.title || question || tr().history.untitled,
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
      // Somebody else's, opened from an agent's History, is not the person's.
      for (const conv of open) {
        const id = conv.conversationID ? String(conv.conversationID) : ''
        if (!id || stored.some((h: any) => String(h.aiConversationID) === id)) continue
        if (!agentStore.isMine(conv)) continue
        const question = firstQuestion(conv.messages)
        out.push(
          item(agentID, {
            key: `stored:${id}`,
            conversationID: id,
            label: conversationName(conv) || tr().history.untitled,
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

    return out
  })

  // Opens a row's conversation in the store, whichever chat shows it.
  function pick(item: any) {
    const agentID = item.agentID || activeID()
    if (!agentID) return
    if (String(activeID()) !== String(agentID)) setActive(agentID)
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
  }

  // A new chat, with the agent chosen for it; it reuses an empty one already
  // open rather than stacking another.
  function startNew(chosen?: string) {
    const agentID = chosen || activeID()
    if (!agentID) return
    if (String(activeID()) !== String(agentID)) setActive(agentID)
    const convs = (agentStore.getAllConversations(agentID) || []) as any[]
    const empty = convs.findIndex(c => !c.conversationID && !c.messages?.length && !c.run)
    if (empty >= 0) agentStore.setActiveConversationIndex(agentID, empty)
    else agentStore.startNewConversation(agentID)
  }

  async function remove(item: any) {
    const agentID = item.agentID || activeID()
    if (!agentID || !item.conversationID) return
    await agentStore.deleteConversation(agentID, item.conversationID)
  }

  return {
    agentIDs,
    historyLoading,
    loadAllHistory,
    agentLabel,
    agentChoices,
    labels,
    items,
    pick,
    startNew,
    remove,
  }
}
