// A run as the chat shows it while it goes, and a stored conversation as the
// chat shows it once it has ended.

import { CHAT_VIEWS } from '../chat-views/chatViews'
import type { ChatToolView } from '../chat-views/toolResult'
import type { ChatSource } from './chatSources'

export type ChatStepStatus = 'running' | 'done' | 'failed' | 'waiting'

// One tool call of a run.
export interface ChatStep {
  tool: string
  title?: string
  status: ChatStepStatus
  callID?: string
  // The page its result is drawn with, for a call that has one.
  view?: ChatToolView
}

// One entry of what a run did, in the order it happened: a thought, or a
// tool call (the same object as in its steps). A `said` thought is text the
// model wrote to the person before calling a tool.
export type ChatTrailEntry =
  | { kind: 'thought'; text: string; said?: boolean }
  | { kind: 'step'; step: ChatStep }

// A run in progress: what it has done and written so far.
export interface ChatRun {
  // When it started, in ms since the epoch.
  startedAt: number
  steps: ChatStep[]
  reasoning: string
  // Its thoughts and tool calls in order.
  trail: ChatTrailEntry[]
  // The reply as the model writes it.
  text: string
  // This tab is reading its stream.
  following: boolean
  // Stop was asked before the run had a conversation to stop.
  stopAsked?: boolean
}

// What a finished reply did on the way: its steps and how long it took.
export interface ChatActivity {
  steps: ChatStep[]
  durationMs?: number
}

export interface ChatMessage {
  role: 'user' | 'agent' | string
  content: string
  thinking?: string
  // Its thoughts and tool calls in order; a reply without one shows its
  // thinking, then its steps.
  trail?: ChatTrailEntry[]
  // ISO time the message was written; none on messages older than times.
  createdAt?: string
  activity?: ChatActivity
  // A notice's kind ("timeout", "stopped", ...) and what its wording needs.
  code?: string
  detail?: Record<string, string>
  // The knowledge a reply cites, numbered as its [n] markers.
  sources?: ChatSource[]
  // Its tool results the chat draws, in the order they were called.
  views?: ChatToolView[]
  // The files a question was sent with.
  files?: ChatFile[]
}

// A file sent with a question.
export interface ChatFile {
  attachmentID: string
  name: string
}

export function newRun(startedAt = Date.now()): ChatRun {
  return { startedAt, steps: [], reasoning: '', trail: [], text: '', following: true }
}

// addThought adds text to the trail, joining the thought it ends on unless
// that one was said.
function addThought(trail: ChatTrailEntry[], text: string, sep = '\n\n') {
  if (!text) return
  const last = trail[trail.length - 1]
  if (last?.kind === 'thought' && !last.said) last.text += last.text ? sep + text : text
  else trail.push({ kind: 'thought', text })
}

// addStep adds a tool call to the steps and the trail.
function addStep(steps: ChatStep[], trail: ChatTrailEntry[], step: ChatStep) {
  steps.push(step)
  trail.push({ kind: 'step', step: steps[steps.length - 1] })
}

// viewOf is a streamed or saved result's view, when the chat draws it.
function viewOf(view: any, result: string | undefined): ChatToolView | undefined {
  if (!view?.resource || !CHAT_VIEWS.has(view.resource) || !result) return undefined
  return { resource: view.resource, data: view.data, result }
}

// viewsOf is the views of steps, in the order they were called.
export function viewsOf(steps: ChatStep[]): ChatToolView[] {
  return steps.map(s => s.view).filter((v): v is ChatToolView => !!v)
}

// trailOf is what a reply did in order: its trail, or its thinking then its
// steps for a reply that has none.
export function trailOf(msg: ChatMessage): ChatTrailEntry[] {
  if (msg.trail?.length) return msg.trail
  const out: ChatTrailEntry[] = []
  if (msg.thinking) out.push({ kind: 'thought', text: msg.thinking })
  for (const step of msg.activity?.steps || []) out.push({ kind: 'step', step })
  return out
}

// applyRunEvent folds one server-sent event of a run into it. Text the model
// wrote before calling a tool was thinking out loud, so it moves to the
// reasoning once the call starts, as a said thought of its own.
export function applyRunEvent(run: ChatRun, event: string, data: any) {
  switch (event) {
    case 'delta': {
      const text = data?.text || ''
      if (data?.kind === 'reasoning') {
        run.reasoning += text
        addThought((run.trail ||= []), text, '')
      } else if (data?.kind === 'text') run.text += text
      break
    }
    case 'tool': {
      if (data?.phase === 'start') {
        const said = run.text.trim()
        if (said) {
          run.reasoning += (run.reasoning ? '\n\n' : '') + said
          run.trail ||= []
          run.trail.push({ kind: 'thought', text: said, said: true })
        }
        run.text = ''
        addStep(run.steps, (run.trail ||= []), {
          tool: data.tool,
          title: data.title,
          status: 'running',
        })
        break
      }
      const status: ChatStepStatus = data?.waiting ? 'waiting' : data?.error ? 'failed' : 'done'
      const view = status === 'done' ? viewOf(data?.view, data?.result) : undefined
      // Calls end in the order they were made: the first of its tool still
      // running is the one this is about.
      const open = run.steps.find(s => s.tool === data?.tool && s.status === 'running')
      if (open) {
        open.status = status
        if (view) open.view = view
      } else
        addStep(run.steps, (run.trail ||= []), {
          tool: data?.tool,
          title: data?.title,
          status,
          ...(view ? { view } : {}),
        })
      break
    }
  }
}

// toChatMessages turns a stored conversation into the chat's messages: each
// question, and each reply with the tool calls made since the question folded
// into its activity. Context, tool and empty messages are not shown. Calls
// whose views were drawn but that no text followed, a turn answered by its
// views alone or cut short, are a reply of their own.
export function toChatMessages(stored: any[]): ChatMessage[] {
  const out: ChatMessage[] = []
  let asked: string | undefined
  let steps: ChatStep[] = []
  let thinking = ''
  let trail: ChatTrailEntry[] = []
  let last: string | undefined

  const flushViews = () => {
    const views = viewsOf(steps)
    if (!views.length) return
    const msg: ChatMessage = { role: 'agent', content: '', thinking, createdAt: last, views }
    if (trail.length) msg.trail = trail
    const durationMs =
      asked && last ? new Date(last).getTime() - new Date(asked).getTime() : undefined
    msg.activity = { steps, durationMs }
    out.push(msg)
  }

  for (const m of stored || []) {
    const role = m.role === 'assistant' ? 'agent' : m.role
    if (m.createdAt && role !== 'user' && role !== 'notice') last = m.createdAt
    if (role === 'user') {
      const files = (m.files || []).map((f: any) => ({
        attachmentID: String(f.attachmentID),
        name: f.name,
      }))
      if (!m.content && !files.length) continue
      flushViews()
      out.push({
        role,
        content: m.content || '',
        createdAt: m.createdAt,
        ...(files.length ? { files } : {}),
      })
      asked = m.createdAt
      steps = []
      thinking = ''
      trail = []
      continue
    }
    if (role === 'notice') {
      flushViews()
      out.push(noticeMessage(m.code, m.detail, m.content, m.createdAt))
      steps = []
      thinking = ''
      trail = []
      asked = undefined
      continue
    }
    if (role === 'tool') {
      for (const r of m.toolResults || []) {
        const step = steps.find(s => s.callID === r.callID)
        if (!step) continue
        if (r.error) step.status = 'failed'
        else {
          const view = viewOf(r.view, r.data)
          if (view) step.view = view
        }
      }
      continue
    }
    if (role !== 'agent') continue

    if (m.thinking) {
      thinking += (thinking ? '\n\n' : '') + m.thinking
      addThought(trail, m.thinking)
    }
    // Text written alongside tool calls was the model thinking out loud, as
    // it shows while the run goes; the reply is the text with none.
    const said = m.toolCalls?.length ? m.content || '' : ''
    if (said) {
      thinking += (thinking ? '\n\n' : '') + said
      addThought(trail, said)
    }
    for (const call of m.toolCalls || [])
      addStep(steps, trail, { tool: call.name, status: 'done', callID: call.callID })
    if (!m.content || said) continue

    const msg: ChatMessage = { role, content: m.content, thinking, createdAt: m.createdAt }
    if (trail.length) msg.trail = trail
    if (m.sources?.length) msg.sources = m.sources
    const views = viewsOf(steps)
    if (views.length) msg.views = views
    const durationMs =
      asked && m.createdAt ? new Date(m.createdAt).getTime() - new Date(asked).getTime() : undefined
    if (steps.length || durationMs !== undefined) msg.activity = { steps, durationMs }
    out.push(msg)
    steps = []
    thinking = ''
    trail = []
    asked = undefined
  }
  flushViews()

  return out
}

// noticeMessage is what the chat says about a run that did not finish: its
// code, the details its wording needs, and the raw reason.
export function noticeMessage(
  code: string | undefined,
  detail: Record<string, string> | undefined,
  reason = '',
  createdAt?: string,
): ChatMessage {
  return {
    role: 'notice',
    code: code || 'failed',
    detail: detail || {},
    content: reason,
    createdAt,
  }
}

// endsInFailure says a conversation's last turn failed rather than finished
// or was stopped; stored or chat messages alike.
export function endsInFailure(messages: any[]): boolean {
  const last = [...(messages || [])].reverse().find(m => m.role !== 'context')
  return last?.role === 'notice' && last.code !== 'stopped'
}

// stepLabel is what a step is called on screen.
export function stepLabel(step: ChatStep, loadingTools: string): string {
  if (step.tool === 'load_tools') return loadingTools
  return step.title || String(step.tool || '').replace(/_/g, ' ')
}

// formatDuration says how long something took: "38s", "2m 05s".
export function formatDuration(ms: number): string {
  const s = Math.max(0, Math.round(ms / 1000))
  if (s < 60) return `${s}s`
  return `${Math.floor(s / 60)}m ${String(s % 60).padStart(2, '0')}s`
}
