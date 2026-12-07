import { computed, ref } from 'vue'

// One agent turn, however the chat around it stores its messages.
//
// Two chats run agents — the sidebar and the page block through CAgentChat, and
// the agent editor's test chat through AiChat — and each assembled the request
// and read the response for itself. The approval gate was added to one and not
// the other, so a paused run printed the whole response object where the reply
// belongs and left the run with no way to continue. The parts that must not
// diverge live here; where a chat keeps its messages does not.

export type PendingApproval = {
  tool: string
  label: string
  risk?: string
  // Approving all changes would cover this call.
  allChanges: boolean
  agentID: string
  // The conversation the run stopped in; null while it has no stored ID.
  conversationID: string | null
  // What the call would change, when its tool can say without making it.
  preview?: unknown
}

// What an approval covers: this call, this tool for the chat, or every change
// that deletes nothing for the chat.
export type ApprovalScope = 'once' | 'tool' | 'all'

// The server's name for every tool that deletes nothing.
export const ALL_CHANGES = '*changes'

export type AgentTurnOptions = {
  // The agent this turn runs, read at call time: one chat switches agents.
  agentID: () => string | null | undefined
  conversationID: () => string | null | undefined

  exec: (req: Record<string, unknown>) => Promise<any>

  // Runs the turn as a stream instead of exec, resolving with the same
  // response exec would. Aborting the signal stops reading it; a stream that
  // rejects with `stopped` set was stopped.
  stream?: (req: Record<string, unknown>, signal: AbortSignal) => Promise<any>
  // The person stopped the run before it finished.
  onStopped?: (agentID: string) => void
  // The turn is over, however it ended; res is undefined when it failed.
  onSettled?: (res: any, agentID: string) => void

  // Where a reply goes, and what the caller wants to do with the whole
  // response — record a trace, keep the returned context.
  onReply: (content: string, res: any, agentID: string) => void
  onResponse?: (res: any, agentID: string) => void
  onError?: (err: any, agentID: string) => void

  // Sent with every run when it returns anything.
  context?: () => Record<string, unknown> | undefined

  // What the agent says when the tool is refused.
  deniedMessage: () => string
}

export function useAgentTurn(opts: AgentTurnOptions) {
  const executing = ref(false)

  // What each conversation's run stopped to ask about, by approvalKey.
  const waiting = ref<Record<string, PendingApproval>>({})

  // What the open conversation's run stopped to ask about, if anything.
  const pending = computed<PendingApproval | null>(() => {
    const agentID = opts.agentID()
    if (!agentID) return null
    return waiting.value[approvalKey(agentID, opts.conversationID())] || null
  })

  function setWaiting(key: string, p: PendingApproval | null) {
    const next = { ...waiting.value }
    if (p) next[key] = p
    else delete next[key]
    waiting.value = next
  }

  // Tools the user has approved, per agent and conversation. An approval is a
  // UX memory, not a control: the server asks again on a conversation it has
  // not been told about, and nothing here can grant what the invoking user
  // could not do anyway.
  const approvedTools = ref<Record<string, string[]>>({})

  // The run in flight, so Stop can end it.
  let controller: AbortController | null = null

  function approvalKey(agentID: string, conversationID: string | null | undefined) {
    return `${agentID}:${conversationID || 'new'}`
  }

  function isPaused(res: any) {
    return res?.status === 'awaiting_approval'
  }

  // A run that stopped to ask usually has nothing to say yet, and the fallback
  // would print the whole response object as the agent's answer. Only fall back
  // when the run actually finished. A finished run whose output is empty
  // answered with its views alone.
  function replyOf(res: any): string {
    if (isPaused(res)) return res?.output || ''
    if (res && typeof res === 'object' && typeof res.output === 'string') return res.output

    return (
      res?.output || (typeof res === 'string' ? res : res?.response?.text || JSON.stringify(res))
    )
  }

  // run covers both a fresh question and the resume that follows an approval; a
  // resume carries no input of its own, only the tools it may use, and goes to
  // the conversation that asked.
  async function run(
    input: string,
    once: string[] = [],
    resume?: PendingApproval,
    files: string[] = [],
  ) {
    const agentID = resume ? resume.agentID : opts.agentID()
    if (!agentID) return

    const conversationID = resume ? resume.conversationID : opts.conversationID()

    executing.value = true
    setWaiting(approvalKey(agentID, conversationID), null)
    let settled: any

    try {
      const context = opts.context?.()
      const approved = [
        ...(approvedTools.value[approvalKey(agentID, conversationID)] || []),
        ...once,
      ]

      const req = {
        agentID,
        input,
        ...(conversationID ? { conversationID } : {}),
        ...(context && Object.keys(context).length > 0 ? { context } : {}),
        ...(approved.length ? { approvedTools: approved } : {}),
        ...(files.length ? { files } : {}),
      }

      let res: any
      if (opts.stream) {
        controller = new AbortController()
        res = await opts.stream(req, controller.signal)
      } else {
        res = await opts.exec(req)
      }

      opts.onResponse?.(res, agentID)

      const reply = replyOf(res)
      if (reply) opts.onReply(reply, res, agentID)

      if (isPaused(res) && res?.pendingApproval?.tool) {
        const askedIn = res.conversationID || conversationID || null
        setWaiting(approvalKey(agentID, askedIn), {
          tool: res.pendingApproval.tool,
          label: res.pendingApproval.title || res.pendingApproval.tool,
          risk: res.pendingApproval.risk,
          allChanges: !!res.pendingApproval.allChanges,
          agentID,
          conversationID: askedIn,
          ...(res.pendingApproval.preview ? { preview: res.pendingApproval.preview } : {}),
        })
      }

      settled = res
      return res
    } catch (err: any) {
      if (controller?.signal.aborted || err?.stopped) opts.onStopped?.(agentID)
      else opts.onError?.(err, agentID)
    } finally {
      controller = null
      opts.onSettled?.(settled, agentID)
      executing.value = false
    }
  }

  // stop stops reading the run in flight. A chat whose server owns the run
  // stops it there.
  function stop() {
    controller?.abort()
  }

  // files are the IDs of the uploads that go with the question.
  async function send(input: string, files: string[] = []) {
    return run(input, [], undefined, files)
  }

  async function approve(scope: ApprovalScope) {
    const p = pending.value
    if (!p) return

    const key = approvalKey(p.agentID, p.conversationID)
    if (scope !== 'once') {
      approvedTools.value = {
        ...approvedTools.value,
        [key]: [...(approvedTools.value[key] || []), scope === 'all' ? ALL_CHANGES : p.tool],
      }
    }

    setWaiting(key, null)

    // A one-off approval is sent with the call and not remembered, so the next
    // use of the same tool asks again.
    return run('', scope === 'once' ? [p.tool] : [], p)
  }

  function deny() {
    const p = pending.value
    if (!p) return

    setWaiting(approvalKey(p.agentID, p.conversationID), null)
    opts.onReply(opts.deniedMessage(), null, p.agentID)
  }

  return { executing, pending, approvedTools, send, run, approve, deny, stop }
}
