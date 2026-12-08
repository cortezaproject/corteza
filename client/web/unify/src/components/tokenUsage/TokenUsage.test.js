import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import TokenUsage from './TokenUsage.vue'

vi.mock('@/sections/admin/components/Dashboard/TrendChart.vue', () => ({
  default: {
    name: 'TrendChart',
    props: {
      labels: Array,
      rangeLabels: Array,
      series: Array,
      stacked: Boolean,
      selectable: Boolean,
      height: Number,
    },
    template: '<div data-testid="chart" />',
  },
}))

const usage = {
  range: { bucket: 'day', buckets: ['2026-11-03', '2026-11-04'], to: '2026-11-05T00:00:00Z' },
  totals: {
    calls: 4,
    inputTokens: 1200,
    cacheReadTokens: 6000,
    cacheWriteTokens: 300,
    outputTokens: 500,
  },
  series: {
    inputTokens: [200, 1000],
    cacheReadTokens: [1000, 5000],
    cacheWriteTokens: [300, 0],
    outputTokens: [100, 400],
  },
  byModel: [
    {
      llmProviderID: '1',
      provider: 'Claude',
      model: 'claude-opus-5-5',
      calls: 3,
      inputTokens: 1100,
      cacheReadTokens: 6000,
      cacheWriteTokens: 300,
      outputTokens: 450,
    },
    {
      llmProviderID: '2',
      provider: 'Mistral AI',
      model: 'guard',
      calls: 1,
      inputTokens: 100,
      cacheReadTokens: 0,
      cacheWriteTokens: 0,
      outputTokens: 50,
    },
  ],
  byConversation: [
    {
      conversationID: '77',
      firstMessage: 'Build a weather tracker',
      user: 'Ana',
      calls: 4,
      inputTokens: 1200,
      cacheReadTokens: 6000,
      cacheWriteTokens: 300,
      outputTokens: 500,
    },
  ],
  byAgent: [
    {
      agentID: '9',
      name: 'App Builder',
      calls: 4,
      inputTokens: 1200,
      cacheReadTokens: 6000,
      cacheWriteTokens: 300,
      outputTokens: 500,
    },
  ],
}

const mountUsage = props =>
  mount(TokenUsage, {
    props: { load: vi.fn(async () => usage), ...props },
    global: {
      plugins: [
        createI18n({
          legacy: false,
          locale: 'en',
          missingWarn: false,
          fallbackWarn: false,
          messages: { en: { agent: { tokenUsage: { startedIn: '{user} in {place}' } } } },
        }),
      ],
      stubs: {
        RangeSelect: true,
        RouterLink: { props: ['to'], template: '<a :data-to="JSON.stringify(to)"><slot /></a>' },
      },
    },
  })

describe('TokenUsage', () => {
  it('asks for the remembered range and shows the totals', async () => {
    const load = vi.fn(async () => usage)
    const w = mountUsage({ load })
    await flushPromises()

    expect(load).toHaveBeenCalledTimes(1)
    expect(load.mock.calls[0][0]).toEqual(expect.objectContaining({ bucket: expect.any(String) }))
    expect(w.find('[data-testid="token-usage-calls"]').text()).toBe('4')
    expect(w.find('[data-testid="token-usage-cacheRead"]').text()).toBe('6K')
    expect(w.find('[data-testid="token-usage-output"]').text()).toBe('500')
  })

  it('stacks the four kinds on one chart, in a fixed order', async () => {
    const w = mountUsage()
    await flushPromises()

    const chart = w.findComponent({ name: 'TrendChart' })
    expect(chart.props('stacked')).toBe(true)
    expect(chart.props('selectable')).toBe(false)
    expect(chart.props('series').map(s => s.key)).toEqual([
      'input',
      'cacheWrite',
      'cacheRead',
      'output',
    ])
    expect(chart.props('series')[2].data).toEqual([1000, 5000])
  })

  it('lists models with their share and opens a conversation from its row', async () => {
    const w = mountUsage()
    await flushPromises()

    const models = w.find('[data-testid="token-usage-models"]').text()
    expect(models).toMatch(/Claude ·\s*claude-opus-5-5/)
    expect(models).toMatch(/Mistral AI ·\s*guard/)

    const startedBy = w.find('[data-testid="token-usage-started-by"]')
    expect(startedBy.text()).toBe('Ana')
    expect(startedBy.find('[data-testid="token-usage-messaging"]').exists()).toBe(false)

    await w.find('[data-testid="token-usage-conversations"] button').trigger('click')
    expect(w.emitted('open-conversation')[0]).toEqual(['77'])
  })

  it('titles each table and stacks them, not side by side', async () => {
    const w = mountUsage()
    await flushPromises()

    const models = w.find('[data-testid="token-usage-models"]').element.closest('section')
    const conversations = w
      .find('[data-testid="token-usage-conversations"]')
      .element.closest('section')
    expect(models.querySelector('h3').textContent.trim()).toBe('agent.tokenUsage.modelsTitle')
    expect(conversations.querySelector('h3').textContent.trim()).toBe(
      'agent.tokenUsage.conversationsTitle',
    )
    expect(models.parentElement).toBe(conversations.parentElement)
    expect(models.parentElement.className).not.toMatch(/grid-cols-2/)
  })

  it('labels a Messaging run, linking its room only for someone in it', async () => {
    const totals = {
      calls: 1,
      inputTokens: 10,
      cacheReadTokens: 0,
      cacheWriteTokens: 0,
      outputTokens: 1,
    }
    const messaging = {
      ...usage,
      byConversation: [
        {
          ...totals,
          conversationID: '81',
          messaging: true,
          chatRoomID: '500',
          chatRoom: 'Launch plans for the autumn release',
          chatRoomKind: 'room',
          startedAt: '2026-11-04T09:00:00Z',
          user: 'Ana',
        },
        {
          ...totals,
          conversationID: '82',
          messaging: true,
          chatRoomID: '501',
          chatRoomKind: 'direct',
        },
        { ...totals, conversationID: '83', messaging: true, user: 'Bor' },
      ],
    }
    const w = mountUsage({ load: async () => messaging })
    await flushPromises()

    const rows = w.findAll('[data-testid="token-usage-conversations"] tbody tr')
    expect(rows).toHaveLength(3)
    expect(w.find('[data-testid="token-usage-conversations"] button').exists()).toBe(false)

    for (const row of rows) {
      const tds = row.findAll('td')
      expect(tds[0].find('[data-testid="token-usage-messaging"]').exists()).toBe(false)
      const chip = tds[1].find('[data-testid="token-usage-messaging"]')
      expect(chip.text()).toContain('agent.tokenUsage.messaging')
      expect(chip.find('i.pi-at').exists()).toBe(true)
    }
    expect(rows[0].find('[data-testid="token-usage-started-by"]').text()).toMatch(
      /^Ana\s*in\s*agent\.tokenUsage\.messaging$/,
    )
    expect(rows[2].find('[data-testid="token-usage-started-by"]').text()).toMatch(/^Bor\s*in\s/)

    const [room, direct, notIn] = rows.map(r => r.findAll('td')[0])
    const link = room.find('a')
    expect(link.text()).toBe('Launch plans for the autumn release')
    expect(JSON.parse(link.attributes('data-to'))).toEqual({
      name: 'messaging',
      params: { roomID: '500' },
    })
    expect(link.attributes('target')).toBe('_blank')
    expect(link.classes()).toContain('c-new-tab')
    expect(rows[0].text()).toContain(new Date('2026-11-04T09:00:00Z').toLocaleString())

    expect(direct.find('a').text()).toBe('agent.tokenUsage.messagingPrivate')
    expect(JSON.parse(direct.find('a').attributes('data-to')).params.roomID).toBe('501')

    expect(notIn.find('a').exists()).toBe(false)
    expect(notIn.text()).toContain('agent.tokenUsage.messagingNotIn')
  })

  it('lists agents for a provider, each linking to its editor in a new tab', async () => {
    const w = mountUsage({
      scope: 'agent',
      agentRoute: a => ({ name: 'agentic.edit', params: { agentID: a.agentID } }),
    })
    await flushPromises()

    const agents = w.find('[data-testid="token-usage-agents"]')
    expect(agents.element.closest('section').querySelector('h3').textContent.trim()).toBe(
      'agent.tokenUsage.agentsTitle',
    )
    expect(agents.find('[data-testid="token-usage-started-by"]').exists()).toBe(false)
    const link = agents.find('a')
    expect(link.text()).toBe('App Builder')
    expect(JSON.parse(link.attributes('data-to')).params.agentID).toBe('9')
    expect(link.attributes('target')).toBe('_blank')
    expect(link.classes()).toContain('c-new-tab')
  })

  it('says so when the range has no calls, and when loading fails', async () => {
    const empty = { ...usage, totals: {}, byModel: [], byConversation: [] }
    const w = mountUsage({ load: async () => empty })
    await flushPromises()
    expect(w.find('[data-testid="token-usage-models"]').text()).toContain('agent.tokenUsage.empty')

    const failed = mountUsage({
      load: async () => {
        throw new Error('403')
      },
    })
    await flushPromises()
    expect(failed.find('[data-testid="token-usage-failed"]').exists()).toBe(true)
  })
})
