import { describe, expect, it } from 'vitest'
import {
  blankGroup,
  fieldCount,
  personalDataAnswers,
  personalDataGroupFromApi,
  personalDataGroupPayload,
  personalDataOn,
  pickedFields,
  purposeMissing,
  togglePick,
} from './personalData'

const row = {
  projectPersonalDataGroupID: '61',
  name: 'Field group 1',
  meta: {
    picks: [{ moduleID: '20', fields: ['email', 'phone'] }],
    purposes: [{ id: 'p1', purpose: 'Contacting claimants', basis: 'contract' }],
  },
}

describe('personal data field groups', () => {
  it('round-trips a row and drops empty picks from the payload', () => {
    const g = personalDataGroupFromApi(row)
    expect(g.picks).toEqual([{ moduleID: '20', fields: ['email', 'phone'] }])
    expect(g.purposes[0]).toMatchObject({ id: 'p1', basis: 'contract', necessity: '' })
    const payload = personalDataGroupPayload({
      ...g,
      picks: [...g.picks, { moduleID: '21', fields: [] }],
    })
    expect(payload.picks).toEqual([{ moduleID: '20', fields: ['email', 'phone'] }])
  })

  it('toggles a field in and out of a group', () => {
    let g = blankGroup()
    g = togglePick(g, '20', 'email', true)
    g = togglePick(g, '20', 'phone', true)
    g = togglePick(g, '21', 'name', true)
    expect(g.picks).toEqual([
      { moduleID: '20', fields: ['email', 'phone'] },
      { moduleID: '21', fields: ['name'] },
    ])
    g = togglePick(g, '21', 'name', false)
    expect(g.picks).toEqual([{ moduleID: '20', fields: ['email', 'phone'] }])
    expect(togglePick(g, '22', 'x', false).picks).toEqual(g.picks)
  })

  it('counts a purpose as incomplete by its four parts', () => {
    expect(purposeMissing({ purpose: 'x' })).toBe(4)
    expect(
      purposeMissing({ basis: 'consent', necessity: 'n', transparency: 't', retention: 'r' }),
    ).toBe(0)
  })

  it('counts fields once across groups and reads what a system includes', () => {
    const groups = [
      personalDataGroupFromApi(row),
      personalDataGroupFromApi({
        projectPersonalDataGroupID: '62',
        meta: {
          picks: [
            { moduleID: '20', fields: ['email'] },
            { moduleID: '30', fields: ['iban'] },
          ],
          purposes: [{ id: 'p2', purpose: 'Billing', basis: 'contract' }],
        },
      }),
    ]
    expect(pickedFields(groups)).toEqual([
      { moduleID: '20', fields: ['email', 'phone'] },
      { moduleID: '30', fields: ['iban'] },
    ])
    expect(fieldCount(groups)).toBe(3)
    expect(personalDataOn(['20', '99'], groups)).toEqual([
      { moduleID: '20', fields: ['email', 'phone'], purposes: ['Contacting claimants', 'Billing'] },
    ])
    expect(personalDataOn(['99'], groups)).toEqual([])
  })

  it('reads the version answers', () => {
    expect(
      personalDataAnswers({
        config: { dataGovernance: { personalData: 'yes', controller: 'Acme' } },
      }),
    ).toMatchObject({
      personalData: 'yes',
      controller: 'Acme',
    })
    expect(personalDataAnswers(null).personalData).toBe('')
  })
})
