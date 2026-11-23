// The cards of a permission part, in the order and under the rail headings
// the grid draws them. A part's component card is General, under Platform. A
// component operation whose key names one of the part's types ("user.create",
// "users.search") is drawn in that type's card, ahead of the type's own rows;
// it still reads and writes the rule on the component. A card of operations
// (Messaging) gathers the component operations whose keys share a prefix. A
// type the groups do not list goes under Projects when it is a project's,
// otherwise under Other.

// Rail headings per part: [heading, short types in card order]. A part not
// listed here has no headings: General, then its types by name.
const GROUPS = {
  system: [
    ['platform', ['component']],
    ['access', ['user', 'user-group', 'role', 'auth-client', 'tenant']],
    [
      'ai',
      [
        'agent',
        'llm-provider',
        'ai-conversation',
        'knowledge-base',
        'chatbot',
        'chatbot-session',
        'chatbot-session-step',
        'chatbot-session-handoff',
      ],
    ],
    [
      'data',
      ['dal-connection', 'connection', 'configured-connection', 'label-definition', 'apigw-route'],
    ],
    ['automation', ['queue']],
    ['interfaces', ['application', 'messaging', 'template']],
    [
      'projects',
      [
        'project',
        'project-ai-system',
        'project-policy',
        'project-sensitive-data',
        'project-dpia',
        'project-fria-scenario',
        'project-risk-framework',
        'project-runtime-enforcement',
        'project-monitoring-rule',
        'project-knowledge-register',
        'project-external-form',
        'project-pwa',
        'project-cdn',
        'project-request',
        'project-submission',
      ],
    ],
  ],
  compose: [
    ['platform', ['component']],
    ['interfaces', ['namespace', 'page', 'page-layout', 'chart']],
    ['data', ['module', 'module-field', 'record']],
  ],
}

// Cards of component operations, not of a type: the key prefix their
// operations share and the resource kind their icon is drawn from.
const OPERATION_CARDS = {
  system: { messaging: { prefix: 'messaging-', kind: 'system:chat-room' } },
}

// Component operation prefixes that name a type other than by its own name.
const ALIASES = { labels: 'label-definition' }

// Where a heading's name is translated: the admin sidebar's own groups, or the
// permissions page's for the ones the sidebar has no group for.
export const groupLabelKey = group =>
  ['platform', 'projects', 'other'].includes(group)
    ? `permissions.ui.groups.${group}`
    : `navigation.admin.groups.${group}`

// "corteza::system:user" → "user"; "corteza::system" → "component".
export const shortType = type => type.split(':')[3] || 'component'

// The type a component operation belongs to, or null when it is the part's own.
export function operationOwner(op, shorts) {
  const base = op.split('.')[0]
  const owner = [ALIASES[base], base, base.replace(/s$/, '')].find(
    s => s && s !== 'component' && shorts.has(s),
  )
  return owner || null
}

// The part's cards: { type, short, kind, group, rows: [{ op, any, source, band }] }.
// `kind` is the resource kind the card's icon is drawn from; `operations`
// marks a card of operations.
// `source` is the short type the row's label is read under; `band` is
// "component" for a moved row, "each" for a card's own rows under moved ones,
// and "" otherwise.
export function permissionCards(part, permissions) {
  const types = Object.keys(permissions)
  const component = types.find(t => shortType(t) === 'component')
  const shorts = new Set(types.map(shortType))

  const gathered = OPERATION_CARDS[part] || {}
  const moved = {}
  const general = []
  for (const op of component ? permissions[component].ops : []) {
    const card = Object.keys(gathered).find(k => op.startsWith(gathered[k].prefix))
    const owner = card ? `card:${card}` : operationOwner(op, shorts)
    if (owner) (moved[owner] ||= []).push(op)
    else general.push(op)
  }

  const operationCard = (short, group) => ({
    type: `${component}:card:${short}`,
    short,
    kind: gathered[short].kind,
    operations: true,
    group,
    rows: moved[`card:${short}`].map(op => ({
      op,
      any: permissions[component].any,
      source: 'component',
      band: '',
    })),
  })

  const card = (type, group) => {
    const short = shortType(type)
    if (short === 'component') {
      const rows = general.map(op => ({ op, any: permissions[type].any, source: short, band: '' }))
      return { type, short, kind: `console:${part}`, group, rows }
    }
    const lead = (moved[short] || []).map(op => ({
      op,
      any: permissions[component].any,
      source: 'component',
      band: 'component',
    }))
    const own = permissions[type].ops.map(op => ({
      op,
      any: permissions[type].any,
      source: short,
      band: lead.length ? 'each' : '',
    }))
    return { type, short, kind: type, group, rows: [...lead, ...own] }
  }

  const byShort = Object.fromEntries(types.map(t => [shortType(t), t]))
  const groups = GROUPS[part]
  if (!groups) {
    const rest = types
      .filter(t => t !== component)
      .sort((a, b) => shortType(a).localeCompare(shortType(b)))
    return [...(component ? [component] : []), ...rest].map(t => card(t, ''))
  }

  const listed = new Set(groups.flatMap(([, list]) => list))
  const place = (short, group) => {
    if (byShort[short]) return card(byShort[short], group)
    if (gathered[short] && moved[`card:${short}`]) return operationCard(short, group)
    return null
  }
  const unlisted = types.filter(t => !listed.has(shortType(t))).sort()
  const extra = { projects: [], other: [] }
  unlisted.forEach(t => extra[shortType(t).startsWith('project-') ? 'projects' : 'other'].push(t))

  const cards = []
  for (const [group, list] of groups) {
    list.map(s => place(s, group)).forEach(c => c && cards.push(c))
    if (group === 'projects') extra.projects.forEach(t => cards.push(card(t, group)))
  }
  if (!groups.some(([g]) => g === 'projects')) extra.other.push(...extra.projects)
  extra.other.forEach(t => cards.push(card(t, 'other')))
  return cards
}
