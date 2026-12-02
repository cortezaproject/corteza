import { describe, it, expect } from 'vitest'
import { applyRunEvent, endsInFailure, formatDuration, newRun, toChatMessages } from './chatRun'

const lookupView = {
  resource: 'ui://human/compose/record-lookup',
  data: { module: { name: 'Deals' } },
}

describe('applyRunEvent', () => {
  it('builds steps, reasoning and the reply from the stream', () => {
    const run = newRun(0)
    applyRunEvent(run, 'delta', { kind: 'reasoning', text: 'Look it up.' })
    applyRunEvent(run, 'delta', { kind: 'text', text: 'Let me check.' })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'a_tool', title: 'A tool' })
    applyRunEvent(run, 'tool', { phase: 'end', tool: 'a_tool', error: 'boom' })
    applyRunEvent(run, 'tool', { phase: 'end', tool: 'b_tool', waiting: true })
    applyRunEvent(run, 'delta', { kind: 'flush' })
    applyRunEvent(run, 'delta', { kind: 'text', text: 'Done.' })

    expect(run.steps).toEqual([
      { tool: 'a_tool', title: 'A tool', status: 'failed' },
      { tool: 'b_tool', title: undefined, status: 'waiting' },
    ])
    // Text written before a tool call was the model thinking out loud.
    expect(run.reasoning).toBe('Look it up.\n\nLet me check.')
    expect(run.text).toBe('Done.')
  })

  // The trail keeps thoughts and tool calls in the order they happened, each
  // call under the thought that led to it.
  it('keeps thoughts and tool calls in order', () => {
    const run = newRun(0)
    applyRunEvent(run, 'delta', { kind: 'reasoning', text: 'Find the ' })
    applyRunEvent(run, 'delta', { kind: 'reasoning', text: 'namespaces.' })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'a_tool', title: 'A tool' })
    applyRunEvent(run, 'tool', { phase: 'end', tool: 'a_tool', error: 'boom' })
    applyRunEvent(run, 'delta', { kind: 'reasoning', text: 'Now the modules.' })
    applyRunEvent(run, 'delta', { kind: 'text', text: 'Let me check.' })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'b_tool' })

    expect(run.trail).toEqual([
      { kind: 'thought', text: 'Find the namespaces.' },
      { kind: 'step', step: { tool: 'a_tool', title: 'A tool', status: 'failed' } },
      { kind: 'thought', text: 'Now the modules.' },
      { kind: 'thought', text: 'Let me check.', said: true },
      { kind: 'step', step: { tool: 'b_tool', title: undefined, status: 'running' } },
    ])
  })

  // TL;DR: what the model tells the person before a tool call stays a
  // sentence of its own, never joined to the reasoning around it.
  // Example: "I'll look up your namespaces." was merged into the thinking
  // before it and vanished from the chat when the lookup started.
  it('keeps what was said before a tool call apart from the reasoning', () => {
    const run = newRun(0)
    applyRunEvent(run, 'delta', { kind: 'text', text: 'I will look it up.' })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'a_tool' })
    applyRunEvent(run, 'tool', { phase: 'end', tool: 'a_tool' })
    applyRunEvent(run, 'delta', { kind: 'reasoning', text: 'Found it.' })
    applyRunEvent(run, 'delta', { kind: 'text', text: 'One more.' })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'b_tool' })

    expect(run.trail.map(e => (e.kind === 'thought' ? [e.text, !!e.said] : e.step.tool))).toEqual([
      ['I will look it up.', true],
      'a_tool',
      ['Found it.', false],
      ['One more.', true],
      'b_tool',
    ])
  })
})

describe('toChatMessages', () => {
  it('folds each reply’s tool calls and time into it, and leaves old messages without times', () => {
    const msgs = toChatMessages([
      { role: 'user', content: 'old question' },
      { role: 'assistant', content: 'old answer' },
      { role: 'context', content: 'now' },
      { role: 'user', content: 'new question', createdAt: '2026-11-06T10:00:00Z' },
      { role: 'assistant', content: '', toolCalls: [{ callID: '1', name: 'x' }] },
      { role: 'tool', toolResults: [{ callID: '1', error: 'nope' }] },
      { role: 'assistant', content: 'answer', createdAt: '2026-11-06T10:01:05Z' },
    ])

    expect(msgs.map(m => m.content)).toEqual([
      'old question',
      'old answer',
      'new question',
      'answer',
    ])
    expect(msgs[1].activity).toBeUndefined()
    expect(msgs[3].activity).toEqual({
      steps: [{ tool: 'x', status: 'failed', callID: '1' }],
      durationMs: 65000,
    })
  })

  // Text that comes with tool calls is thinking out loud, not the reply: the
  // reply after it keeps the question's time.
  it('folds text written alongside tool calls into the reasoning', () => {
    const msgs = toChatMessages([
      { role: 'user', content: 'q', createdAt: '2026-11-06T10:00:00Z' },
      {
        role: 'assistant',
        content: 'Let me look.',
        toolCalls: [{ callID: '1', name: 'x' }],
        createdAt: '2026-11-06T10:00:01Z',
      },
      { role: 'assistant', content: 'answer', createdAt: '2026-11-06T10:00:45Z' },
    ])

    expect(msgs.map(m => m.content)).toEqual(['q', 'answer'])
    expect(msgs[1].thinking).toBe('Let me look.')
    expect(msgs[1].activity?.durationMs).toBe(45000)
  })

  // A stored conversation gives the same order as the run did: thinking and
  // text before each call, then the call, a failed one marked.
  it('keeps thoughts and tool calls in order', () => {
    const msgs = toChatMessages([
      { role: 'user', content: 'q' },
      {
        role: 'assistant',
        thinking: 'Plan.',
        content: 'Let me look.',
        toolCalls: [{ callID: '1', name: 'x' }],
      },
      { role: 'tool', toolResults: [{ callID: '1', error: 'nope' }] },
      {
        role: 'assistant',
        thinking: 'Next.',
        content: '',
        toolCalls: [{ callID: '2', name: 'y' }],
      },
      { role: 'assistant', content: 'answer' },
    ])

    expect(msgs[1].trail).toEqual([
      { kind: 'thought', text: 'Plan.\n\nLet me look.' },
      { kind: 'step', step: { tool: 'x', status: 'failed', callID: '1' } },
      { kind: 'thought', text: 'Next.' },
      { kind: 'step', step: { tool: 'y', status: 'done', callID: '2' } },
    ])
  })
})

describe('formatDuration', () => {
  it('says seconds, then minutes and seconds', () => {
    expect(formatDuration(38000)).toBe('38s')
    expect(formatDuration(125000)).toBe('2m 05s')
  })
})

describe('notices', () => {
  // A stored notice shows as what it is, with its code and details; the turn
  // after it starts afresh.
  it('keeps a stored notice with its code and details', () => {
    const msgs = toChatMessages([
      { role: 'user', content: 'go', createdAt: '2026-11-06T15:00:00Z' },
      {
        role: 'notice',
        content: 'agent execution timed out',
        code: 'timeout',
        detail: { limit: '1s' },
        createdAt: '2026-11-06T15:00:01Z',
      },
    ])
    expect(msgs[1]).toEqual({
      role: 'notice',
      code: 'timeout',
      detail: { limit: '1s' },
      content: 'agent execution timed out',
      createdAt: '2026-11-06T15:00:01Z',
    })
  })

  // A conversation failed when its last turn ended in a notice other than a stop.
  it('tells a failed conversation from a stopped or finished one', () => {
    const asked = { role: 'user', content: 'go' }
    expect(endsInFailure([asked, { role: 'notice', code: 'timeout' }])).toBe(true)
    expect(endsInFailure([asked, { role: 'notice', code: 'stopped' }])).toBe(false)
    expect(endsInFailure([asked, { role: 'assistant', content: 'done' }])).toBe(false)
    expect(
      endsInFailure([asked, { role: 'notice', code: 'failed' }, { role: 'context', content: 'x' }]),
    ).toBe(true)
  })
})

// TL;DR: a tool result the chat draws travels with its step, live and once
// the conversation is saved, and a reply lists the views of its calls.
describe('views', () => {
  it('keeps a streamed result with its view on the step', () => {
    const run = newRun(0)
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'compose_record_lookup' })
    applyRunEvent(run, 'tool', {
      phase: 'end',
      tool: 'compose_record_lookup',
      view: lookupView,
      result: '{"records":[]}',
    })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'other' })
    applyRunEvent(run, 'tool', {
      phase: 'end',
      tool: 'other',
      view: { resource: 'ui://elsewhere/x' },
      result: '{}',
    })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'compose_record_lookup' })
    applyRunEvent(run, 'tool', {
      phase: 'end',
      tool: 'compose_record_lookup',
      view: lookupView,
      result: '{}',
      error: 'boom',
    })

    expect(run.steps.map(s => s.view)).toEqual([
      { ...lookupView, result: '{"records":[]}' },
      undefined,
      undefined,
    ])
  })

  it('gives a saved reply the views of its calls, in order', () => {
    const msgs = toChatMessages([
      { role: 'user', content: 'deals?' },
      {
        role: 'assistant',
        content: '',
        toolCalls: [
          { name: 'compose_record_lookup', callID: 'a' },
          { name: 'x', callID: 'b' },
        ],
      },
      { role: 'tool', toolResults: [{ callID: 'a', data: '{"records":[1]}', view: lookupView }] },
      {
        role: 'tool',
        toolResults: [{ callID: 'b', data: 'Error', error: 'boom', view: lookupView }],
      },
      { role: 'assistant', content: 'Here they are.' },
    ])

    expect(msgs[1].views).toEqual([{ ...lookupView, result: '{"records":[1]}' }])
    expect(msgs[1].activity?.steps.map(s => s.status)).toEqual(['done', 'failed'])
  })

  // TL;DR: a turn answered by its views alone has no closing text; its views
  // are a reply of their own rather than lost.
  it('keeps the views of a turn that ended without text', () => {
    const msgs = toChatMessages([
      { role: 'user', content: 'chart it', createdAt: '2026-12-01T10:00:00Z' },
      { role: 'assistant', content: '', toolCalls: [{ name: 'system_view_show', callID: 'a' }] },
      {
        role: 'tool',
        createdAt: '2026-12-01T10:00:04Z',
        toolResults: [{ callID: 'a', data: '{"shown":"chart"}', view: lookupView }],
      },
      { role: 'user', content: 'thanks', createdAt: '2026-12-01T10:01:00Z' },
      { role: 'assistant', content: 'Glad to help.' },
    ])

    expect(msgs.map(m => m.role)).toEqual(['user', 'agent', 'user', 'agent'])
    expect(msgs[1].content).toBe('')
    expect(msgs[1].views).toEqual([{ ...lookupView, result: '{"shown":"chart"}' }])
    expect(msgs[1].activity?.durationMs).toBe(4000)
    expect(msgs[3].views).toBeUndefined()
  })

  // TL;DR: a run cut short keeps what it drew, ahead of the notice that says
  // why it stopped; so does the last turn of a conversation.
  it('keeps the views of a run cut short, and of the last turn', () => {
    const cut = toChatMessages([
      { role: 'user', content: 'deals?' },
      {
        role: 'assistant',
        content: '',
        toolCalls: [{ name: 'compose_record_lookup', callID: 'a' }],
      },
      { role: 'tool', toolResults: [{ callID: 'a', data: '{"records":[1]}', view: lookupView }] },
      { role: 'notice', code: 'stopped' },
    ])
    expect(cut.map(m => m.role)).toEqual(['user', 'agent', 'notice'])
    expect(cut[1].views).toHaveLength(1)

    const last = toChatMessages([
      { role: 'user', content: 'deals?' },
      {
        role: 'assistant',
        content: '',
        toolCalls: [{ name: 'compose_record_lookup', callID: 'a' }],
      },
      { role: 'tool', toolResults: [{ callID: 'a', data: '{"records":[1]}', view: lookupView }] },
    ])
    expect(last.map(m => m.role)).toEqual(['user', 'agent'])
    expect(last[1].views).toHaveLength(1)
  })

  // TL;DR: calls of one tool end in the order they were made, so each result
  // lands on its own call while the run goes.
  it('gives each of two calls of one tool its own result', () => {
    const run = newRun(0)
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'compose_record_lookup' })
    applyRunEvent(run, 'tool', { phase: 'start', tool: 'compose_record_lookup' })
    for (const result of ['{"records":[1]}', '{"records":[2]}'])
      applyRunEvent(run, 'tool', {
        phase: 'end',
        tool: 'compose_record_lookup',
        view: lookupView,
        result,
      })

    expect(run.steps.map(s => s.view?.result)).toEqual(['{"records":[1]}', '{"records":[2]}'])
  })

  it('gives a reply without drawn results no views', () => {
    const msgs = toChatMessages([
      { role: 'user', content: 'hi' },
      { role: 'assistant', content: 'Hello.' },
    ])
    expect(msgs[1].views).toBeUndefined()
  })
})
