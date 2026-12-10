import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { load } from 'js-yaml'
import { createI18n } from 'vue-i18n'
import CAgentChat from './CAgentChat.vue'
import { makeAgentChatTranslations } from './translations'

beforeAll(() => {
  // PrimeVue overlays bind a matchMedia listener on mount; jsdom has none.
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

// A key, followed by the values it was given.
const translations = makeAgentChatTranslations(
  (k: string, p?: Record<string, unknown>) => [k, ...Object.values(p || {})].join(' '),
  'x.',
)

function mountChat(agentExec: ReturnType<typeof vi.fn>) {
  setActivePinia(createPinia())

  const api = {
    agentExec,
    agentRead: async ({ agentID }: { agentID: string }) => ({ agentID, meta: { short: 'A' } }),
    aiConversationList: async () => ({ set: [] }),
  }

  return mount(CAgentChat, {
    props: { translations, allowedAgentIDs: ['1'], defaultAgentID: '1', autoResume: false },
    global: { provide: { $SystemAPI: api }, plugins: [i18n] },
  })
}

const mcpApp = load(
  readFileSync(resolve(__dirname, '../../../../../locale/en/human-webapp/mcpApp.yaml'), 'utf8'),
) as Record<string, unknown>
const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { mcpApp } } })

// Every message the store holds for one agent, whichever conversation it is in.
function messagesFor(vm: any, agentID: string): string[] {
  const convs = vm.$.setupState.agentStore.conversations[agentID] || []
  return convs.flatMap((c: any) => (c.messages || []).map((m: any) => String(m.content ?? '')))
}

describe('CAgentChat approvals', () => {
  // A run that stopped to ask has nothing to say yet. The output fallback used
  // to print the whole response object as the agent's answer — a wall of JSON
  // where the reply belongs.
  it('does not print the response object when a run pauses', async () => {
    const w = mountChat(
      vi.fn().mockResolvedValue({
        conversationID: '9',
        output: '',
        status: 'awaiting_approval',
        pendingApproval: { tool: 'compose_record_update', risk: 'write' },
      }),
    )
    await flushPromises()

    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('change it')
    await flushPromises()

    expect(vm.$.setupState.pending?.tool).toBe('compose_record_update')

    // Assert on what the store was actually given. The rendered text lags and
    // the filtered view depends on which agent is active, so a check against
    // either passes whether or not the JSON was ever added.
    const contents = messagesFor(vm, '1')
    expect(contents.join('\n')).not.toContain('conversationID')
    expect(contents.join('\n')).not.toContain('awaiting_approval')
  })

  // Approving "for this chat" must be remembered, or every call asks again.
  it('remembers a chat-scoped approval and sends it back', async () => {
    const exec = vi
      .fn()
      .mockResolvedValueOnce({
        conversationID: '9',
        output: '',
        status: 'awaiting_approval',
        pendingApproval: { tool: 'compose_record_update', risk: 'write' },
      })
      .mockResolvedValueOnce({ conversationID: '9', output: 'done', status: 'complete' })

    const w = mountChat(exec)
    await flushPromises()

    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('change it')
    await flushPromises()

    await vm.$.setupState.onApprove('tool')
    await flushPromises()

    expect(exec).toHaveBeenCalledTimes(2)
    expect(exec.mock.calls[1][0].approvedTools).toEqual(['compose_record_update'])
    expect(vm.$.setupState.pending).toBeNull()
  })

  // "Allow once" sends the approval with the call and does not keep it, so the
  // next use of the same tool asks again.
  it('does not remember a one-off approval', async () => {
    const exec = vi
      .fn()
      .mockResolvedValueOnce({
        conversationID: '9',
        output: '',
        status: 'awaiting_approval',
        pendingApproval: { tool: 'compose_record_update' },
      })
      .mockResolvedValueOnce({ conversationID: '9', output: 'done', status: 'complete' })
      .mockResolvedValueOnce({
        conversationID: '9',
        output: '',
        status: 'awaiting_approval',
        pendingApproval: { tool: 'compose_record_update' },
      })

    const w = mountChat(exec)
    await flushPromises()

    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('change it')
    await flushPromises()
    await vm.$.setupState.onApprove('once')
    await flushPromises()

    expect(exec.mock.calls[1][0].approvedTools).toEqual(['compose_record_update'])

    await vm.$.setupState.onSend('change it again')
    await flushPromises()
    expect(exec.mock.calls[2][0].approvedTools).toBeUndefined()
  })

  // "Allow all changes" shows only where it would cover the waiting call, and
  // never on a delete.
  it('offers all changes only when the server says it covers the call', async () => {
    for (const [pendingApproval, offered] of [
      [
        { tool: 'compose_module_create', title: 'Create module', risk: 'write', allChanges: true },
        true,
      ],
      [{ tool: 'compose_module_delete', title: 'Delete module', risk: 'destructive' }, false],
    ] as const) {
      const w = mountChat(
        vi.fn().mockResolvedValue({
          conversationID: '9',
          output: '',
          status: 'awaiting_approval',
          pendingApproval,
        }),
      )
      await flushPromises()
      const vm = w.vm as any
      vm.$.setupState.agentStore.setActiveAgentID('1')
      await vm.$.setupState.onSend('build it')
      await flushPromises()

      expect(w.find('[data-testid="agent-approval-all"]').exists()).toBe(offered)
      expect(w.find('[data-testid="agent-approval-tool"]').text()).toContain(pendingApproval.title)
      w.unmount()
    }
  })

  // A record update the server previewed is put to the person with what it
  // changes: the record by name and each field now and after. Without a
  // preview the card names the tool, as it always has.
  it('shows the change a previewed record update would make', async () => {
    const pendingApproval = {
      tool: 'compose_record_update',
      title: 'Update record',
      risk: 'write',
      preview: {
        module: { name: 'Opportunities' },
        title: 'Brightline — POS refresh',
        fields: [
          { name: 'stage', label: 'Stage', kind: 'String' },
          { name: 'probability', label: 'Probability', kind: 'String' },
        ],
        now: { stage: 'proposal', probability: '45' },
        after: { stage: 'negotiation', probability: '60' },
        unchanged: 5,
      },
    }
    for (const [pending, previewed] of [
      [pendingApproval, true],
      [{ ...pendingApproval, preview: undefined }, false],
    ] as const) {
      const w = mountChat(
        vi.fn().mockResolvedValue({
          conversationID: '9',
          output: '',
          status: 'awaiting_approval',
          pendingApproval: pending,
        }),
      )
      await flushPromises()
      const vm = w.vm as any
      vm.$.setupState.agentStore.setActiveAgentID('1')
      await vm.$.setupState.onSend('move it to negotiation')
      await vi.dynamicImportSettled()
      await flushPromises()

      const card = w.find('[data-testid="agent-approval"]')
      const body = card.find('[data-testid="agent-approval-body"]')
      const rows = card.findAll('[data-test-id="chat-view-change-row"]').map(r => r.text())
      if (previewed) {
        expect(body.text()).toBe('x.approval.update Brightline — POS refresh Opportunities')
        expect(body.find('.font-medium').text()).toBe('Brightline — POS refresh')
        expect(rows).toEqual(['Stageproposalnegotiation', 'Probability4560'])
      } else {
        expect(body.text()).toBe('x.approval.body Update record')
        expect(rows).toEqual([])
      }
      expect(card.find('[data-testid="agent-approval-tool"]').exists()).toBe(true)
      w.unmount()
    }
  })

  // Opening another conversation leaves the question with the one that asked:
  // the card is not shown there, a run there does not drop it, and approving
  // back in the asking conversation carries that conversation on.
  it('keeps the approval card with the conversation that asked', async () => {
    const exec = vi
      .fn()
      .mockResolvedValueOnce({
        conversationID: '9',
        output: '',
        status: 'awaiting_approval',
        pendingApproval: { tool: 'compose_record_update', risk: 'write' },
      })
      .mockResolvedValueOnce({ conversationID: '12', output: 'other', status: 'complete' })
      .mockResolvedValueOnce({ conversationID: '9', output: 'done', status: 'complete' })

    const w = mountChat(exec)
    await flushPromises()

    const vm = w.vm as any
    const store = vm.$.setupState.agentStore
    store.setActiveAgentID('1')
    await vm.$.setupState.onSend('change it')
    await flushPromises()
    const card = () => w.find('[data-testid="agent-approval"]').exists()
    expect(card()).toBe(true)

    store.startNewConversation('1')
    await flushPromises()
    expect(card()).toBe(false)

    await vm.$.setupState.onSend('something else')
    await flushPromises()
    expect(card()).toBe(false)

    const asking = store.getAllConversations('1').findIndex((c: any) => c.conversationID === '9')
    store.setActiveConversationIndex('1', asking)
    await flushPromises()
    expect(card()).toBe(true)

    await vm.$.setupState.onApprove('once')
    await flushPromises()
    expect(exec.mock.calls[2][0].conversationID).toBe('9')
    expect(exec.mock.calls[2][0].input).toBe('')
    expect(card()).toBe(false)
  })
})

describe('CAgentChat read-only', () => {
  // A host that only shows the chat (the page builder's preview) sends nothing
  // and offers no approval.
  it('sends nothing', async () => {
    const agentExec = vi.fn()
    const w = mountChat(agentExec)
    await w.setProps({ readonly: true })
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('build it')
    await flushPromises()
    expect(agentExec).not.toHaveBeenCalled()
    w.unmount()
  })

  it('hides a waiting approval', async () => {
    const w = mountChat(
      vi.fn().mockResolvedValue({
        conversationID: '9',
        output: '',
        status: 'awaiting_approval',
        pendingApproval: { tool: 'compose_module_create', title: 'Create module', risk: 'write' },
      }),
    )
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('build it')
    await flushPromises()
    expect(w.find('[data-testid="agent-approval"]').exists()).toBe(true)

    await w.setProps({ readonly: true })
    expect(w.find('[data-testid="agent-approval"]').exists()).toBe(false)
    w.unmount()
  })
})
