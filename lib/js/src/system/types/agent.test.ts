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
