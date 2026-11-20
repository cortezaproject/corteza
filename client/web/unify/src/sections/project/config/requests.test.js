import { describe, expect, it } from 'vitest'
import {
  adviceUsable,
  ART73_CASES,
  regulatoryAnswered,
  regulatoryFollowUp,
  blankRequest,
  byNewest,
  CATEGORY_FIELD,
  fieldGroups,
  isOpen,
  OPEN_STATUSES,
  regulatoryChecks,
  asksArt73,
  requestFromApi,
  requestMatches,
  requestPayload,
  requestSnapshot,
  SECTION_TYPES,
  STATUSES,
  triages,
} from './requests'

const row = {
  requestID: '41',
  ref: 'INC-0003',
  projectID: '7',
  revisionID: '9',
  type: 'incident',
  title: 'Bulk ticket deletion',
  description: 'Three tickets went in a minute.',
  status: 'assigned',
  priority: 'high',
  source: 'monitoring',
  assigneeID: '12',
  riskScenarioID: '0',
  aiSystemID: '33',
  ruleID: '81',
  firingID: '85',
  meta: {
    tags: ['tickets'],
    fields: { impact: 'multiple_users' },
    resolution: '',
    actionID: '519',
    repeats: 2,
    lastFiredAt: '2026-10-22T10:00:00Z',
  },
  versions: ['9', '10'],
  archived: false,
  canUpdate: true,
  createdAt: '2026-10-22T09:00:00Z',
  createdBy: '12',
}

describe('requestFromApi', () => {
  it('flattens a row, an unset ID reading as none', () => {
    const r = requestFromApi(row)
    expect(r).toMatchObject({
      id: '41',
      ref: 'INC-0003',
      revisionID: '9',
      versions: ['9', '10'],
      archived: false,
      assigneeID: '12',
      riskScenarioID: '',
      aiSystemID: '33',
      ruleID: '81',
      firingID: '85',
      repeats: 2,
      lastFiredAt: '2026-10-22T10:00:00Z',
      tags: ['tickets'],
      fields: { impact: 'multiple_users' },
      canUpdate: true,
    })
  })

  it('reads a row with no meta', () => {
    const r = requestFromApi({ requestID: '1', type: 'task' })
    expect(r.tags).toEqual([])
    expect(r.fields).toEqual({})
    expect([r.repeats, r.lastFiredAt]).toEqual([0, ''])
    expect(r.status).toBe('new')
    expect(r.versions).toEqual([])
    expect(r.archived).toBe(false)
    expect(r.canUpdate).toBe(false)
    expect([r.parentID, r.blocksParent]).toEqual(['', false])
  })

  it('reads the request a backlog item belongs to, and whether it blocks it', () => {
    const r = requestFromApi({
      requestID: '2',
      type: 'issue_backlog',
      parentID: '41',
      meta: { blocksParent: true },
    })
    expect([r.parentID, r.blocksParent]).toEqual(['41', true])
  })
})

describe('requestPayload', () => {
  it('raises with its type and version', () => {
    const r = { ...blankRequest('incident', '9'), title: ' Override rate ' }
    expect(requestPayload(r)).toMatchObject({
      type: 'incident',
      revisionID: '9',
      title: 'Override rate',
      assigneeID: '0',
    })
  })

  it('updates without them, and drops fields left empty', () => {
    const r = requestFromApi(row)
    r.fields = { impact: 'widespread', urgency: ' ', severity: 'major' }
    const p = requestPayload(r)
    expect(p).not.toHaveProperty('type')
    expect(p).not.toHaveProperty('revisionID')
    expect(p.fields).toEqual({ impact: 'widespread', severity: 'major' })
    expect(p.riskScenarioID).toBe('0')
  })

  it('compares what a save would send, whatever order the fields were set in', () => {
    const a = { ...requestFromApi(row), fields: { impact: 'widespread', severity: 'major' } }
    const b = { ...requestFromApi(row), fields: { severity: 'major', impact: 'widespread' } }
    expect(requestSnapshot(a)).toBe(requestSnapshot(b))
  })
})

describe('triage', () => {
  it('reads whether a request awaits it', () => {
    expect(requestFromApi({ ...row, untriaged: true }).untriaged).toBe(true)
    expect(requestFromApi(row).untriaged).toBe(false)
    expect(blankRequest('incident', '9').untriaged).toBe(false)
  })

  it('says a raise is classified as raised, and a confirm takes it out', () => {
    expect(requestPayload(blankRequest('incident', '9')).triaged).toBe(true)
    const waiting = requestFromApi({ ...row, untriaged: true })
    expect(requestPayload(waiting).triaged).toBe(false)
    expect(requestPayload({ ...waiting, untriaged: false }).triaged).toBe(true)
  })

  it('takes one out when a person changes how it is classified, routed or worked', () => {
    const saved = requestFromApi({ ...row, untriaged: true, meta: { ...row.meta, impact: 'high' } })
    expect(triages(saved, saved)).toBe(false)
    expect(triages({ ...saved, title: 'Renamed', tags: ['x'] }, saved)).toBe(false)
    for (const [k, v] of Object.entries({
      impact: 'low',
      urgency: 'high',
      queue: 'problems',
      assigneeID: '13',
      status: 'in_progress',
    }))
      expect(triages({ ...saved, [k]: v }, saved), k).toBe(true)
    expect(triages({ ...saved, untriaged: false }, saved)).toBe(true)
    expect(triages(blankRequest('incident', '9'), null)).toBe(true)
  })

  it("reads the advisor's recommendation, and tells one from a reason for none", () => {
    const advice = {
      queue: 'first_line',
      impact: 'high',
      urgency: 'medium',
      assigneeID: '13',
      why: 'Uploads fail for everyone.',
      priority: 'high',
      model: 'small',
      at: '2026-11-07T10:00:00Z',
    }
    const r = requestFromApi({ ...row, untriaged: true, meta: { ...row.meta, advice } })
    expect(r.advice).toEqual({ ...advice, error: '' })
    expect(adviceUsable(r.advice)).toBe(true)
    expect(requestFromApi(row).advice).toBeNull()
    expect(adviceUsable(null)).toBe(false)
    expect(adviceUsable({ ...r.advice, error: 'failed' })).toBe(false)
    expect(adviceUsable({ ...r.advice, impact: 'huge' })).toBe(false)
    expect(
      requestFromApi({ ...row, meta: { advice: { error: 'not_permitted' } } }).advice.error,
    ).toBe('not_permitted')
  })

  it('sends why it was triaged at another priority, and nothing when there is none', () => {
    const r = requestFromApi({ ...row, meta: { ...row.meta, triageReason: 'One region only.' } })
    expect(r.triageReason).toBe('One region only.')
    expect(requestPayload({ ...r, triageReason: '  Two regions.  ' }).triageReason).toBe(
      'Two regions.',
    )
    expect(requestPayload({ ...r, triageReason: '' }).triageReason).toBeUndefined()
  })
})

describe('the vocabularies', () => {
  it('names a type for every Manage request section', () => {
    expect(Object.keys(SECTION_TYPES)).toEqual([
      'incidents',
      'features',
      'privacy',
      'tasks',
      'reviews',
      'backlog',
    ])
  })

  it('counts the first five statuses open', () => {
    expect(OPEN_STATUSES).toEqual(STATUSES.slice(0, 5))
    expect(isOpen({ status: 'waiting_third_party' })).toBe(true)
    expect(isOpen({ status: 'resolved' })).toBe(false)
  })

  it('gives an incident its three groups, the last two folded', () => {
    const groups = fieldGroups('incident')
    expect(groups.map(g => g.key)).toEqual(['classification', 'detection', 'scope'])
    expect(groups[0].fields.map(f => f.key)).toContain('severity')
    expect(groups.filter(g => g.advanced).map(g => g.key)).toEqual(['detection', 'scope'])
    expect(fieldGroups('unknown')).toEqual([])
  })

  it('gives a feature request and a task their own groups', () => {
    expect(fieldGroups('feature_request').map(g => g.key)).toEqual([
      'productContext',
      'discovery',
      'demand',
      'delivery',
      'governance',
    ])
    expect(fieldGroups('task').map(g => g.key)).toEqual(['work', 'planning', 'governance'])
    expect(CATEGORY_FIELD.task).toBe('task_type')
  })

  it('gives privacy, review and backlog requests their own groups', () => {
    expect(fieldGroups('privacy_request').map(g => g.key)).toEqual([
      'privacyClassification',
      'dataSubject',
      'verification',
      'legalTiming',
      'inScope',
    ])
    expect(fieldGroups('review').map(g => g.key)).toEqual([
      'reviewDefinition',
      'schedule',
      'inScope',
    ])
    expect(fieldGroups('issue_backlog').map(g => g.key)).toEqual([
      'engineering',
      'planning',
      'quality',
    ])
    expect(fieldGroups('privacy_request', true).find(g => g.key === 'legalTiming')).toBeUndefined()
    expect(CATEGORY_FIELD).toMatchObject({
      privacy_request: 'privacy_request_type',
      review: 'review_type',
      issue_backlog: 'issue_type',
    })
  })

  it('leaves out of a task template when work should start', () => {
    const planning = fieldGroups('task', true).find(g => g.key === 'planning')
    expect(planning.fields.map(f => f.key)).toEqual(['estimated_effort', 'acceptance_criteria'])
  })
})

describe('requestMatches', () => {
  it('matches the ref, title, description and tags', () => {
    const r = requestFromApi(row)
    for (const q of ['inc-0003', 'bulk', 'a minute', 'TICKETS'])
      expect(requestMatches(r, q)).toBe(true)
    expect(requestMatches(r, 'refund')).toBe(false)
    expect(requestMatches(r, '  ')).toBe(true)
  })
})

it('lists newest first', () => {
  const set = [{ createdAt: '2026-10-01' }, { createdAt: '2026-10-22' }].sort(byNewest)
  expect(set[0].createdAt).toBe('2026-10-22')
})

it('asks each request the questions the law puts to it before it is resolved', () => {
  expect(regulatoryChecks('incident')).toEqual(['serious_incident_art73'])
  expect(regulatoryChecks('incident', { incident_category: 'privacy' })).toEqual([
    'personal_data_affected',
    'serious_incident_art73',
  ])
  expect(
    regulatoryChecks(
      'incident',
      { affected_data_categories: 'Contact details' },
      { riskClass: 'minimal' },
    ),
  ).toEqual(['personal_data_affected'])
  expect(
    regulatoryChecks('incident', { incident_category: 'availability' }, { riskClass: 'limited' }),
  ).toEqual([])
  expect(asksArt73(null)).toBe(true)
  expect(asksArt73({ riskClass: '' })).toBe(true)
  expect(asksArt73({ riskClass: 'high' })).toBe(true)
  expect(asksArt73({ riskClass: 'prohibited' })).toBe(true)
  expect(asksArt73({ riskClass: 'not-high' })).toBe(false)
  expect(
    regulatoryChecks('privacy_request', { privacy_request_type: 'breach_assessment' }),
  ).toEqual(['authority_notification_art33'])
  expect(regulatoryChecks('privacy_request', { privacy_request_type: 'access' })).toEqual([
    'privacy_outcome',
  ])
  expect(regulatoryChecks('privacy_request', { privacy_request_type: 'complaint' })).toEqual([])
  expect(regulatoryChecks('task')).toEqual([])
})

it('resolves a request not wholly fulfilled only with its reasons and the rights told', () => {
  const access = f => ({ privacy_request_type: 'access', ...f })
  expect(regulatoryAnswered('privacy_request', access({}))).toBe(false)
  expect(regulatoryAnswered('privacy_request', access({ privacy_outcome: 'fulfilled' }))).toBe(true)
  expect(
    regulatoryAnswered(
      'privacy_request',
      access({ privacy_outcome: 'refused', refusal_reasons: 'Unfounded' }),
    ),
  ).toBe(false)
  expect(
    regulatoryAnswered(
      'privacy_request',
      access({
        privacy_outcome: 'partly_fulfilled',
        refusal_reasons: 'Third parties',
        rights_told: 'yes',
      }),
    ),
  ).toBe(true)
})

it('asks a serious incident its Art. 73 case, and resolves only once it is named', () => {
  expect(ART73_CASES).toEqual({ widespread: 2, death: 10, other: 15 })
  expect(regulatoryFollowUp('incident', { serious_incident_art73: 'yes' })).toBe(
    'serious_incident_case',
  )
  expect(regulatoryFollowUp('incident', { serious_incident_art73: 'no' })).toBe('')
  expect(regulatoryFollowUp('privacy_request', { privacy_request_type: 'breach_assessment' })).toBe(
    '',
  )

  expect(regulatoryAnswered('incident', {})).toBe(false)
  expect(regulatoryAnswered('incident', { serious_incident_art73: 'no' })).toBe(true)
  expect(regulatoryAnswered('incident', { serious_incident_art73: 'yes' })).toBe(false)
  expect(
    regulatoryAnswered('incident', {
      serious_incident_art73: 'yes',
      serious_incident_case: 'death',
    }),
  ).toBe(true)
  expect(regulatoryAnswered('task')).toBe(true)
})

describe('a request logged from a channel', () => {
  it('sends the channel and who asked only when it is raised', () => {
    const r = {
      ...blankRequest('incident', '7'),
      title: 'x',
      channel: 'phone',
      requesterName: ' Ana Novak ',
      requesterContact: ' ana@example.com ',
    }
    expect(requestPayload(r)).toMatchObject({
      channel: 'phone',
      requesterName: 'Ana Novak',
      requesterContact: 'ana@example.com',
    })
    expect(requestPayload({ ...r, requesterID: '42' })).toMatchObject({
      requesterID: '42',
      requesterName: undefined,
      requesterContact: undefined,
    })
    const saved = requestPayload({ ...r, id: '9' })
    expect(saved.channel).toBeUndefined()
    expect(saved.requesterName).toBeUndefined()
  })

  it('reads who asked off the API row', () => {
    const r = requestFromApi({
      requestID: '1',
      channel: 'walk_in',
      requesterID: '0',
      requesterName: 'Ana',
      requesterContact: '+386',
    })
    expect([r.channel, r.requesterID, r.requesterName, r.requesterContact]).toEqual([
      'walk_in',
      '',
      'Ana',
      '+386',
    ])
  })
})
