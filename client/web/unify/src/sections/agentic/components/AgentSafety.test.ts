import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import AgentSafety from './AgentSafety.vue'

// The agent's Safety section lists the platform's input screening and the
// runtime enforcements of its project that check it, each linking to its
// panel in Govern › Runtime Enforcement.

function mountSafety(props: Record<string, string>, agentSafety: () => Promise<unknown>) {
  const api = { agentSafety: vi.fn(agentSafety) }
  const w = mount(AgentSafety, {
    props,
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      provide: { $SystemAPI: api },
      mocks: { $t: (k: string, p?: object) => (p ? `${k}${JSON.stringify(p)}` : k) },
      stubs: {
        CLoadingState: true,
        RouterLink: { props: ['to'], template: '<a :data-to="JSON.stringify(to)"><slot /></a>' },
      },
    },
  })
  return { w, api }
}

describe('AgentSafety', () => {
  it('lists the enforcements that check the agent, linked to their panels', async () => {
    const { w, api } = mountSafety({ agentId: '42', projectId: '7' }, async () => ({
      injectionGuard: true,
      inputClassifier: 'llama_guard',
      enforcements: [
        {
          runtimeEnforcementID: '91',
          projectID: '7',
          title: 'Mask cards',
          status: 'draft',
          stage: 'input',
          kind: 'pii',
          action: 'redact',
        },
      ],
    }))
    await flushPromises()

    expect(api.agentSafety).toHaveBeenCalledWith({ agentID: '42' })
    expect(w.find('[data-testid="agent-safety-classifier"]').text()).toContain(
      '"provider":"llama_guard"',
    )

    const row = w.find('[data-testid="agent-safety-enforcement-91"]')
    expect(row.text()).toContain('Mask cards')
    expect(row.text()).toContain('project.console.runtimeEnforcement.stages.input.short')
    expect(row.text()).toContain('project.console.runtimeEnforcement.checkKinds.pii.short')
    expect(row.text()).toContain('project.console.runtimeEnforcement.actions.redact.short')
    expect(JSON.parse(row.find('a').attributes('data-to')!)).toEqual({
      name: 'project.stage',
      params: { projectId: '7', stage: 'govern', section: 'runtimeEnforcement' },
      query: { panel: '91' },
    })
  })

  it('says when no enforcement checks the agent, and when there is no Llama Guard', async () => {
    const { w } = mountSafety({ agentId: '42', projectId: '7' }, async () => ({
      injectionGuard: true,
      enforcements: [],
    }))
    await flushPromises()

    expect(w.find('[data-testid="agent-safety-none"]').exists()).toBe(true)
    expect(w.find('[data-testid="agent-safety-classifier"]').text()).toContain(
      'agent.editor.safety.classifier.off',
    )
  })

  it('tells a global agent only the platform checks apply', async () => {
    const { w } = mountSafety({ agentId: '42' }, async () => ({
      injectionGuard: true,
      enforcements: [],
    }))
    await flushPromises()

    expect(w.find('[data-testid="agent-safety-global"]').exists()).toBe(true)
    expect(w.find('[data-testid="agent-safety-none"]').exists()).toBe(false)
  })

  it('says the checks could not be loaded instead of showing none', async () => {
    const { w } = mountSafety({ agentId: '42', projectId: '7' }, async () => {
      throw new Error('denied')
    })
    await flushPromises()

    expect(w.find('[data-testid="agent-safety-failed"]').exists()).toBe(true)
    expect(w.find('[data-testid="agent-safety-none"]').exists()).toBe(false)
  })
})
