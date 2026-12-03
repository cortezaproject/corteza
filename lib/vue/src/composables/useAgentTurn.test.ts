import { describe, it, expect, vi } from 'vitest'
import { ref } from 'vue'
import { useAgentTurn, ALL_CHANGES } from './useAgentTurn'

function setup(exec: any, over: Partial<any> = {}) {
  const replies: string[] = []
  let conversationID: string | null = null

  const turn = useAgentTurn({
    agentID: () => '1',
    conversationID: () => conversationID,
    exec,
    onReply: c => replies.push(c),
    onResponse: (res: any) => {
      if (res?.conversationID) conversationID = res.conversationID
    },
    deniedMessage: () => 'refused',
    ...over,
  })

  return { turn, replies, convID: () => conversationID }
}

const paused = {
  conversationID: '9',
  output: '',
  status: 'awaiting_approval',
  pendingApproval: { tool: 'compose_record_create', title: 'Create record', risk: 'write' },
}

describe('useAgentTurn', () => {
  // The fallback exists so an agent that returns nothing useful does not leave
  // the turn blank; on a paused run it printed the response object instead.
  it('says nothing when a run stops to ask', async () => {
    const { turn, replies } = setup(vi.fn().mockResolvedValue(paused))

    await turn.send('add a card')

    expect(replies).toEqual([])
    expect(turn.pending.value?.tool).toBe('compose_record_create')
    expect(turn.pending.value?.label).toBe('Create record')
  })

  it('falls back to the response text on a run that finished', async () => {
    const { turn, replies } = setup(
      vi.fn().mockResolvedValue({ response: { text: 'plain answer' } }),
    )

    await turn.send('hi')

    expect(replies).toEqual(['plain answer'])
    expect(turn.pending.value).toBeNull()
  })

  // A run answered by its views alone has no text; the response object is
  // not its reply.
  it('says nothing for a finished run with an empty output', async () => {
    const { turn, replies } = setup(
      vi.fn().mockResolvedValue({ conversationID: '9', output: '', status: 'complete' }),
    )

    await turn.send('chart it')

    expect(replies).toEqual([])
  })

  // A pending approval left standing after the run resumes would ask twice.
  it('clears the question once the run carries on', async () => {
    const exec = vi
      .fn()
      .mockResolvedValueOnce(paused)
      .mockResolvedValueOnce({ conversationID: '9', output: 'Added it.', status: 'complete' })
    const { turn, replies } = setup(exec)

    await turn.send('add a card')
    await turn.approve('once')

    expect(replies).toEqual(['Added it.'])
    expect(turn.pending.value).toBeNull()
  })

  it('sends a one-off approval without remembering it', async () => {
    const exec = vi
      .fn()
      .mockResolvedValueOnce(paused)
      .mockResolvedValue({ conversationID: '9', output: 'ok', status: 'complete' })
    const { turn } = setup(exec)

    await turn.send('add a card')
    await turn.approve('once')
    await turn.send('add another')

    expect(exec.mock.calls[1][0]).toMatchObject({
      input: '',
      conversationID: '9',
      approvedTools: ['compose_record_create'],
    })
    expect(exec.mock.calls[2][0].approvedTools).toBeUndefined()
  })

  it('remembers a chat-scoped approval for every later call', async () => {
    const exec = vi
      .fn()
      .mockResolvedValueOnce(paused)
      .mockResolvedValue({ conversationID: '9', output: 'ok', status: 'complete' })
    const { turn } = setup(exec)

    await turn.send('add a card')
    await turn.approve('tool')
    await turn.send('add another')

    expect(exec.mock.calls[2][0].approvedTools).toEqual(['compose_record_create'])
  })

  // "Allow all changes" is remembered as the server's name for it, sent on the
  // resume and on every later run in the chat.
  it('remembers an approval of all changes for every later call', async () => {
    const exec = vi
      .fn()
      .mockResolvedValueOnce({
        ...paused,
        pendingApproval: { ...paused.pendingApproval, allChanges: true },
      })
      .mockResolvedValue({ conversationID: '9', output: 'ok', status: 'complete' })
    const { turn } = setup(exec)

    await turn.send('build it')
    expect(turn.pending.value?.allChanges).toBe(true)
    await turn.approve('all')
    await turn.send('add another')

    expect(exec.mock.calls[1][0].approvedTools).toEqual([ALL_CHANGES])
    expect(exec.mock.calls[2][0].approvedTools).toEqual([ALL_CHANGES])
  })

  // The memory is keyed by conversation, so a new one asks again.
  it('does not carry an approval into another conversation', async () => {
    let conversationID: string | null = '9'
    const exec = vi.fn().mockResolvedValue({ output: 'ok', status: 'complete' })

    const turn = useAgentTurn({
      agentID: () => '1',
      conversationID: () => conversationID,
      exec,
      onReply: () => {},
      deniedMessage: () => 'refused',
    })

    turn.approvedTools.value = { '1:9': ['compose_record_create'] }
    await turn.send('one')
    expect(exec.mock.calls[0][0].approvedTools).toEqual(['compose_record_create'])

    conversationID = '10'
    await turn.send('two')
    expect(exec.mock.calls[1][0].approvedTools).toBeUndefined()
  })

  // The question belongs to the conversation that asked: another one does not
  // show it, and approving resumes the one that asked.
  it('keeps a waiting approval with the conversation that asked', async () => {
    const conversationID = ref<string | null>(null)
    const exec = vi
      .fn()
      .mockResolvedValueOnce(paused)
      .mockResolvedValueOnce({ conversationID: '12', output: 'other', status: 'complete' })
      .mockResolvedValueOnce({ conversationID: '9', output: 'done', status: 'complete' })

    const turn = useAgentTurn({
      agentID: () => '1',
      conversationID: () => conversationID.value,
      exec,
      onReply: () => {},
      onResponse: (res: any) => {
        if (res?.conversationID) conversationID.value = res.conversationID
      },
      deniedMessage: () => 'refused',
    })

    await turn.send('change it')
    expect(turn.pending.value?.conversationID).toBe('9')

    conversationID.value = null
    expect(turn.pending.value).toBeNull()
    await turn.send('something else')

    conversationID.value = '9'
    expect(turn.pending.value?.tool).toBe('compose_record_create')

    await turn.approve('once')
    expect(exec.mock.calls[2][0].conversationID).toBe('9')
    expect(exec.mock.calls[2][0].approvedTools).toEqual(['compose_record_create'])
    expect(turn.pending.value).toBeNull()
  })

  it('says so when the tool is refused, rather than going quiet', async () => {
    const { turn, replies } = setup(vi.fn().mockResolvedValue(paused))

    await turn.send('delete everything')
    turn.deny()

    expect(replies).toEqual(['refused'])
    expect(turn.pending.value).toBeNull()
  })

  it('reports an error without leaving the chat busy', async () => {
    const errors: any[] = []
    const { turn } = setup(vi.fn().mockRejectedValue(new Error('boom')), {
      onError: (e: any) => errors.push(e),
    })

    await turn.send('hi')

    expect(errors).toHaveLength(1)
    expect(turn.executing.value).toBe(false)
  })

  // A streamed turn ends like any other: one reply, the conversation kept.
  it('streams a turn when it can', async () => {
    const exec = vi.fn()
    const stream = vi.fn(async () => ({
      conversationID: '7',
      output: 'There are 3.',
      status: 'complete',
    }))
    const { turn, replies, convID } = setup(exec, { stream })

    await turn.send('how many?')

    expect(exec).not.toHaveBeenCalled()
    expect(stream.mock.calls[0][0]).toMatchObject({ agentID: '1', input: 'how many?' })
    expect(replies).toEqual(['There are 3.'])
    expect(convID()).toBe('7')
  })

  // Stop aborts the run in flight and says so, rather than reporting an error.
  it('stops a streamed turn', async () => {
    const errors: any[] = []
    let stopped = ''
    const stream = vi.fn(
      (_req: any, signal: AbortSignal) =>
        new Promise((_resolve, reject) =>
          signal.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError'))),
        ),
    )
    const { turn } = setup(vi.fn(), {
      stream,
      onError: (e: any) => errors.push(e),
      onStopped: (agentID: string) => (stopped = agentID),
    })

    const running = turn.send('long task')
    expect(turn.executing.value).toBe(true)
    turn.stop()
    await running

    expect(stopped).toBe('1')
    expect(errors).toEqual([])
    expect(turn.executing.value).toBe(false)
  })
})
