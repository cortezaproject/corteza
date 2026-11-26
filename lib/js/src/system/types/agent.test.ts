import { expect } from 'chai'
import { Agent } from './agent'

describe('system Agent', () => {
  it('starts a new agent with room for a build and no temperature', () => {
    const { model, limits } = new Agent().execution
    expect(model.temperature).to.equal(null)
    expect(limits).to.include({ maxIterations: 25, budget: 500000, outputTokens: 0, timeout: '5m' })
  })

  it('keeps the limits and temperature a stored agent carries', () => {
    const a = new Agent({
      agentID: '7',
      execution: {
        model: { llmProviderID: '1', model: 'm', temperature: 0.2 },
        limits: {
          maxIterations: 4,
          budget: 1000,
          outputTokens: 300,
          timeout: '30s',
          softLimitRatio: 0.5,
        },
      },
    })
    expect(a.execution.model.temperature).to.equal(0.2)
    expect(a.execution.limits).to.include({
      maxIterations: 4,
      budget: 1000,
      outputTokens: 300,
      timeout: '30s',
    })
  })
})

describe('Agent offer', () => {
  it('keeps the places the agent is left out of, and nothing when it is offered in both', () => {
    const a = new Agent({ meta: { offer: { everyone: true, notIn: ['home'] } } } as any)
    expect(a.meta.offer).to.deep.equal({ everyone: true, roles: [], users: [], notIn: ['home'] })
    const b = new Agent({ meta: { offer: { everyone: true, notIn: [] } } } as any)
    expect(b.meta.offer).to.not.have.property('notIn')
  })

  it('reads who the agent is offered to, and starts offered to nobody', () => {
    const blank = new Agent()
    expect(blank.meta.offer).to.deep.equal({ everyone: false, roles: [], users: [] })

    const a = new Agent({
      meta: { offer: { everyone: false, roles: ['5'], users: ['42'] } },
    } as any)
    expect(a.meta.offer).to.deep.equal({ everyone: false, roles: ['5'], users: ['42'] })
    expect(new Agent({ meta: { offer: { everyone: true } } } as any).meta.offer.everyone).to.equal(
      true,
    )
  })

  it('keeps what keeps it from running, and starts with nothing', () => {
    const problems = [{ code: 'model_unavailable', provider: 'Mistral AI', model: 'm-1' }]
    const a = new Agent({ problems } as any)
    expect(a.problems).to.deep.equal(problems)
    expect(a.problems[0]).to.not.equal(problems[0])
    expect(new Agent().problems).to.deep.equal([])
  })

  it('reads whether the person may run it', () => {
    expect(new Agent({ canRunAgent: true } as any).canRunAgent).to.equal(true)
    expect(new Agent().canRunAgent).to.equal(false)
  })
})
