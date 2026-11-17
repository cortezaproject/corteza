import { describe, expect, it } from 'vitest'
import {
  dpoCandidates,
  summaryChanges,
  summaryProblems,
  summaryUpdate,
  toSummaryForm,
} from './projectSummary'

const TEMPLATE = 'QUALITY MANAGEMENT SYSTEM'

const project = (meta = {}, labels = {}) => ({
  projectID: '1',
  labels,
  meta: { short: 'Onboarding', description: 'Decides who is onboarded', ...meta },
})

describe('the summary form', () => {
  it('reads a version with nothing beyond its name', () => {
    const form = toSummaryForm(project(), TEMPLATE)
    expect(form).toMatchObject({
      name: 'Onboarding',
      domain: '',
      icon: 'pi pi-folder',
      color: 'emerald',
      gdprRole: '',
      dpoUserID: '',
      qms: TEMPLATE,
    })
  })

  it('reads the privacy and the saved QMS', () => {
    const form = toSummaryForm(
      project({
        domain: 'ERP',
        qms: 'Our QMS',
        privacy: { gdprRole: 'processor', dpoUserID: '7', dpoEmail: 'dpo@x.io' },
      }),
      TEMPLATE,
    )
    expect(form).toMatchObject({
      domain: 'ERP',
      qms: 'Our QMS',
      gdprRole: 'processor',
      dpoUserID: '7',
      dpoEmail: 'dpo@x.io',
    })
  })

  it('treats a stored 0 as no DPO', () => {
    expect(toSummaryForm(project({ privacy: { dpoUserID: '0' } })).dpoUserID).toBe('')
  })

  it('opens clean', () => {
    const p = project({ privacy: { gdprRole: 'controller' } }, { team: 'ops' })
    expect(summaryChanges(toSummaryForm(p, TEMPLATE), toSummaryForm(p, TEMPLATE))).toEqual([])
  })

  it('names what changed, labels included', () => {
    const saved = toSummaryForm(project({}, { team: 'ops' }), TEMPLATE)
    const form = { ...saved, domain: 'ERP', labels: { team: 'dev' } }
    expect(summaryChanges(form, saved)).toEqual(['domain', 'labels'])
  })

  it('needs a name', () => {
    expect(summaryProblems({ name: '  ' })).toEqual(['name'])
    expect(summaryProblems({ name: 'A' })).toEqual([])
  })
})

describe('saving the summary', () => {
  it('keeps the rest of the meta and trims what was typed', () => {
    const p = project({ tags: ['x'] })
    const form = { ...toSummaryForm(p, TEMPLATE), name: ' New ', domain: ' ERP ' }
    const { meta } = summaryUpdate(p, form, TEMPLATE)
    expect(meta).toMatchObject({ short: 'New', domain: 'ERP', tags: ['x'] })
  })

  it('leaves an untouched template unsaved', () => {
    const p = project()
    expect(summaryUpdate(p, toSummaryForm(p, TEMPLATE), TEMPLATE).meta.qms).toBe('')
  })

  it('saves the template once it is changed, and a saved QMS as it is', () => {
    const p = project()
    const form = { ...toSummaryForm(p, TEMPLATE), qms: `${TEMPLATE}\nOwner: Ana` }
    expect(summaryUpdate(p, form, TEMPLATE).meta.qms).toBe(`${TEMPLATE}\nOwner: Ana`)

    const saved = project({ qms: TEMPLATE })
    expect(summaryUpdate(saved, toSummaryForm(saved, TEMPLATE), TEMPLATE).meta.qms).toBe(TEMPLATE)
  })

  it('sends no DPO as 0', () => {
    const p = project()
    expect(summaryUpdate(p, toSummaryForm(p), '').meta.privacy.dpoUserID).toBe('0')
  })
})

describe('DPO candidates', () => {
  it('are the members holding the Data Protection Officer role', () => {
    const members = [
      { id: '1', roles: ['builder'] },
      { id: '2', roles: ['data-protection-officer', 'builder'] },
      { id: '3' },
    ]
    expect(dpoCandidates(members).map(m => m.id)).toEqual(['2'])
  })
})
