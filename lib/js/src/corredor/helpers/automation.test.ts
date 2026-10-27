import { describe, it, beforeEach } from 'mocha'
import { expect } from 'chai'
import { stubObject, StubbedInstance } from 'ts-sinon'
import AutomationHelper, { typedValue, typedVars } from './automation'
import { Automation as AutomationAPI } from '../../api-clients'
import { NgAutomation } from '../../automation'

describe('automation', () => {
  describe('typed input', () => {
    it('types scalars', () => {
      expect(typedValue('x')).to.deep.equal({ '@type': 'String', '@value': 'x' })
      expect(typedValue(3)).to.deep.equal({ '@type': 'Integer', '@value': 3 })
      expect(typedValue(-2.5)).to.deep.equal({ '@type': 'Float', '@value': -2.5 })
      expect(typedValue(true)).to.deep.equal({ '@type': 'Boolean', '@value': true })
      expect(typedValue(false)).to.deep.equal({ '@type': 'Boolean', '@value': false })
      expect(typedValue(null)).to.deep.equal({ '@type': 'Any', '@value': null })
    })

    it('types a date as its ISO 8601 string', () => {
      expect(typedValue(new Date('2026-11-03T09:00:00Z'))).to.deep.equal({
        '@type': 'DateTime',
        '@value': '2026-11-03T09:00:00.000Z',
      })
    })

    it('sends an array as plain JSON under Array', () => {
      expect(typedValue([1, 'two', null, { three: 3 }])).to.deep.equal({
        '@type': 'Array',
        '@value': [1, 'two', null, { three: 3 }],
      })
    })

    it('sends a nested object as plain JSON under Vars', () => {
      const at = new Date('2026-11-03T09:00:00Z')
      expect(typedValue({ a: { b: [true], when: at }, skip: undefined })).to.deep.equal({
        '@type': 'Vars',
        '@value': { a: { b: [true], when: '2026-11-03T09:00:00.000Z' } },
      })
    })

    it('leaves a typed value alone', () => {
      const typed = { '@type': 'ID', '@value': '123' }
      expect(typedValue(typed)).to.equal(typed)
    })

    it('refuses a number JSON cannot carry', () => {
      expect(() => typedValue(NaN)).to.throw('NaN')
      expect(() => typedValue(Infinity)).to.throw('Infinity')
    })

    it('types every input by name and drops undefined ones', () => {
      expect(typedVars({ name: 'x', count: 2, gone: undefined })).to.deep.equal({
        name: { '@type': 'String', '@value': 'x' },
        count: { '@type': 'Integer', '@value': 2 },
      })
    })
  })

  describe('running a TAQ', () => {
    let h: AutomationHelper
    let api: StubbedInstance<AutomationAPI>

    beforeEach(() => {
      api = stubObject<AutomationAPI>(new AutomationAPI({}))
      h = new AutomationHelper({ AutomationAPI: api })
    })

    it('resolves a handle to an ID, disabled TAQs included', async () => {
      api.ngAutomationList.resolves({
        set: [
          { automationID: '501', handle: 'score-lead-v2' },
          { automationID: '500', handle: 'score-lead' },
        ],
      })
      api.ngAutomationExec.resolves({ executionID: '9', status: 'completed' })

      await h.runTAQ('score-lead', { leadID: '42' })

      expect(api.ngAutomationList.calledOnceWith({ query: 'score-lead', disabled: 1 })).true
      expect(api.ngAutomationExec.firstCall.args[0]).to.deep.equal({
        automationID: '500',
        input: { leadID: { '@type': 'String', '@value': '42' } },
        entryPoint: undefined,
      })
    })

    it('leaves an ID alone and takes one off an object', async () => {
      api.ngAutomationExec.resolves({ status: 'completed' })

      await h.runTAQ('500')
      await h.runTAQ(new NgAutomation({ automationID: '501' }), {}, { entryPoint: 'manual' })

      expect(api.ngAutomationList.notCalled).true
      expect(api.ngAutomationExec.args.map(a => a[0].automationID)).to.deep.equal(['500', '501'])
      expect(api.ngAutomationExec.secondCall.args[0].entryPoint).to.equal('manual')
    })

    it('says which handle it did not find', async () => {
      api.ngAutomationList.resolves({ set: [{ automationID: '501', handle: 'score-lead-v2' }] })

      await h.runTAQ('score-lead').then(
        () => expect.fail('expected the lookup to fail'),
        e => expect(e.message).to.equal('TAQ score-lead not found'),
      )
      expect(api.ngAutomationExec.notCalled).true
    })

    it('refuses a handle more than one TAQ has', async () => {
      api.ngAutomationList.resolves({
        set: [
          { automationID: '500', handle: 'score-lead' },
          { automationID: '600', handle: 'score-lead' },
        ],
      })

      await h.runTAQ('score-lead').then(
        () => expect.fail('expected the lookup to fail'),
        e => expect(e.message).to.contain('name it by ID'),
      )
    })

    it('returns the run as plain JSON', async () => {
      const run = {
        executionID: '9',
        executableID: '500',
        status: 'completed',
        startedAt: '2026-10-27T10:00:00Z',
        duration: '12ms',
      }
      api.ngAutomationExec.resolves(run)

      expect(await h.runTAQ('500')).to.deep.equal(run)
    })

    it('throws when the run failed', async () => {
      api.ngAutomationExec.resolves({ executionID: '9', status: 'failed', error: 'step 2 broke' })

      const err = await h.runTAQ('500').then(
        () => expect.fail('expected the run to throw'),
        e => e,
      )

      expect(err.message).to.equal('TAQ 500 failed: step 2 broke')
      expect(err.executionID).to.equal('9')
    })
  })
})
