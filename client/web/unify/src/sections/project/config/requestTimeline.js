// A Manage request's timeline: the entries the server read off the request's
// action log, as lines of the ticket's Timeline card. A line is who did it
// and its parts, each a key under `project.console.requests.timeline` with
// the values it names; the card words them.

const OPEN = ['new', 'assigned', 'in_progress', 'waiting_customer', 'waiting_third_party']
const WAITING = { waiting_customer: 'waitingCustomer', waiting_third_party: 'waitingThirdParty' }

// Changes a line never names: stamps, and what another part already says.
const SILENT = ['resolvedAt', 'lastRevisionID']

// The parts the triage advisor's own saves give.
const ADVISOR_PARTS = ['advised', 'adviceFailed']

// The label of a changed field, as a key under `project.console.requests`.
export const changeLabel = key => {
  if (key.startsWith('meta.fields.')) return `fields.${key.slice('meta.fields.'.length)}`
  if (key.startsWith('meta.tags')) return 'fields.tags'
  if (key === 'meta.resolution') return 'timeline.fields.resolution'
  if (key === 'description') return 'timeline.fields.description'
  if (key === 'riskScenarioID') return 'fields.riskScenario'
  if (key === 'aiSystemID') return 'fields.aiSystem'
  return `fields.${key}`
}

const first = v => (Array.isArray(v) && v.length ? String(v[0]) : '')

// The parts of a save, from what it changed.
const updateParts = changes => {
  const by = {}
  for (const c of changes || []) by[c.key] = { old: first(c.old), new: first(c.new) }
  const parts = []
  const told = new Set(SILENT)

  // The triage advisor's recommendation, or why it gave none.
  const advice = Object.keys(by).filter(k => k.startsWith('meta.advice.'))
  if (advice.length) {
    advice.forEach(k => told.add(k))
    const now = k => by[`meta.advice.${k}`]?.new || ''
    if (now('error')) parts.push({ key: 'adviceFailed', error: now('error') })
    else if (now('queue'))
      parts.push({
        key: 'advised',
        priority: now('priority'),
        queue: now('queue'),
        userID: now('assigneeID') === '0' ? '' : now('assigneeID'),
      })
  }
  if (by['meta.triageReason']) {
    told.add('meta.triageReason')
    const note = by['meta.triageReason'].new
    if (note) parts.push({ key: 'triageReason', note })
  }

  // Taken out of Triage, as filed or with what else the save changed.
  if (by.untriaged) {
    told.add('untriaged')
    if (by.untriaged.new === 'false') parts.push({ key: 'triaged' })
  }

  const status = by.status
  const assignee = by.assigneeID
  if (status) {
    told.add('status')
    const to = status.new
    const from = status.old
    if (to === 'resolved') {
      const note = by['meta.resolution']?.new || ''
      if (note) told.add('meta.resolution')
      parts.push(note ? { key: 'resolved', note } : { key: 'resolvedPlain' })
    } else if (to === 'closed') {
      parts.push({ key: 'closed' })
    } else if (OPEN.includes(to) && (from === 'resolved' || from === 'closed')) {
      parts.push({ key: 'reopened' })
    } else if (WAITING[to]) {
      parts.push({ key: WAITING[to] })
    } else if (to === 'in_progress') {
      parts.push({ key: WAITING[from] ? 'resumed' : 'started' })
    } else if (!(to === 'assigned' && assignee)) {
      parts.push({ key: 'status', status: to })
    }
  }

  if (assignee) {
    told.add('assigneeID')
    const id = assignee.new && assignee.new !== '0' ? assignee.new : ''
    parts.push(id ? { key: 'assigned', userID: id } : { key: 'unassigned' })
  }

  // A new impact or urgency, and the priority it gave.
  const levels = ['impact', 'urgency'].filter(k => by[`meta.${k}`])
  for (const k of levels) {
    told.add(`meta.${k}`)
    parts.push({ key: k, level: by[`meta.${k}`].new })
  }
  if (by.priority) {
    told.add('priority')
    parts.push({ key: levels.length ? 'now' : 'priority', priority: by.priority.new })
  }

  const edited = [
    ...new Set(
      Object.keys(by)
        .filter(k => !told.has(k))
        .map(changeLabel),
    ),
  ]
  if (edited.length) parts.push({ key: 'edited', labels: edited })
  return parts
}

// The version a carry-over left: the one before `to` among those the request
// is tagged with.
const carriedFrom = (versions, to) => {
  const at = (versions || []).indexOf(to)
  return at > 0 ? versions[at - 1] : ''
}

// The lines of a request's timeline, newest first. A raise a rule's firing
// filed is the rule's, and so is each later firing added to it, with what
// opens its evidence; every other line is its actor's, a collaborator or
// watcher added or taken off among them. A clock's warning or escalation is
// the service level's, with who it told. A save that changed nothing a line
// names is left out.
export const timelineLines = (timeline, request) =>
  (timeline?.entries || []).flatMap(e => {
    const line = { id: e.actionID, at: e.at, actorID: e.actorID || '' }
    if (e.event === 'created') {
      if (request.firingID) return [{ ...line, byRule: true, parts: [{ key: 'openedByRule' }] }]
      const key = request.ruleID ? 'raisedFromRule' : `raised.${request.source || 'portal'}`
      return [{ ...line, parts: [{ key }] }]
    }
    if (e.event === 'refired') {
      const events = Number(e.events) || 0
      const evidence = e.firingID
        ? {
            ruleID: e.ruleID,
            ruleVersionID: e.ruleVersionID,
            firingID: e.firingID,
            events,
            at: e.at,
          }
        : null
      return [{ ...line, byRule: true, parts: [{ key: 'refired', events }], evidence }]
    }
    if (e.event === 'carriedOver') {
      const from = carriedFrom(request.versions, e.versionID)
      return [
        {
          ...line,
          parts: [
            from
              ? { key: 'carriedOver', from, to: e.versionID }
              : { key: 'carriedOverTo', to: e.versionID },
          ],
        },
      ]
    }
    if (e.event === 'personAdded' || e.event === 'personRemoved') {
      const part = {
        key: 'person',
        change: e.event === 'personAdded' ? 'added' : 'removed',
        kind: e.personKind === 'collaborator' ? 'collaborator' : 'watcher',
        userID: e.personID || '',
        self: !!e.personID && e.personID === e.actorID,
      }
      return [{ ...line, parts: [part] }]
    }
    if (e.event === 'slaWarned' || e.event === 'slaEscalated') {
      const clock =
        request.sla?.policy === 'due_date' ? 'due' : e.clock === 'respond' ? 'respond' : 'resolve'
      return [
        { ...line, bySla: true, parts: [{ key: e.event, clock, userIDs: e.notifiedIDs || [] }] },
      ]
    }
    if (e.event === 'updated') {
      const parts = updateParts(e.changes)
      // A save that only stored a recommendation is the advisor's.
      const byAdvisor = parts.length && parts.every(p => ADVISOR_PARTS.includes(p.key))
      return parts.length ? [{ ...line, ...(byAdvisor ? { byAdvisor: true } : {}), parts }] : []
    }
    return []
  })
