// What an agent's tool grants add up to.
//
// The runtime resolves a grant that names no mode when it runs the agent
// (`withResolvedPermissions`), so the editor has to resolve it the same way to
// show the agent back to its author. One definition, used by the tool dialog
// and by the panel that summarises it.

// Reads first, then writes, then deletes: the harmless surface leads, and the
// one that cannot be taken back is last.
export const RISK_ORDER = { read: 0, write: 1, destructive: 2 }

// Custom has none. It is not a fourth state a tool can be in, it is three
// sections' worth of disagreement, and a glyph beside the word claimed it was
// a choice like the others.
export const MODE_ICONS = {
  always: 'pi pi-check-circle',
  ask: 'pi pi-question-circle',
  deny: 'pi pi-ban',
  custom: '',
}

// Ask keeps the body colour: it is the mode most tools sit in until someone
// decides otherwise, and colouring it too would leave nothing quiet to read the
// other two against.
export const MODE_COLOURS = {
  always: 'text-green-500',
  ask: '',
  deny: 'text-red-500',
  custom: '',
}

// The order they are counted and shown in: what runs freely, what stops to ask,
// what the agent does not have.
export const MODES = ['always', 'ask', 'deny']

// The three risks a tool carries, harmless first. The glyphs and colours are
// here rather than in either consumer so the readout and the dialog cannot draw
// the same risk two ways.
export const RISK_MODES = ['read', 'write', 'destructive']

export const RISK_ICONS = {
  read: 'pi pi-eye',
  write: 'pi pi-pencil',
  destructive: 'pi pi-trash',
}

// Reading is the quiet one: it is most of the list, and colouring it would
// leave the two that matter nothing to stand out against.
export const RISK_COLOURS = {
  read: 'text-muted-color',
  write: 'text-amber-500',
  destructive: 'text-red-500',
}

// Reading changes nothing and runs unannounced; anything that writes is put to
// the user first.
export function defaultModeFor(risk) {
  return risk && risk !== 'read' ? 'ask' : 'always'
}

// The tool that runs one TAQ or one workflow, named by its ID. The server mints
// it for the agent that names it; it is in no group and no catalog.
const ACTION_NAME = /^(taq|workflow)_(\d+)$/

export function isAction(name) {
  return ACTION_NAME.test(String(name))
}

// taq_42 -> { kind: 'taq', id: '42' }; null for any other name.
export function actionRef(name) {
  const m = ACTION_NAME.exec(String(name))
  return m ? { kind: m[1], id: m[2] } : null
}

// Running an automation writes, so an action asks unless its grant says
// otherwise.
export const ACTION_RISK = 'write'

// The risk a tool carries: the catalog's word for it, or write for an action
// whatever shape it arrived in.
export function riskOf(tool) {
  return isAction(tool?.name) ? ACTION_RISK : tool?.risk
}

// An action in the shape the catalog's tools have, so the dialog and the
// readout count it with them: write risk, and no group a family could name.
export function actionTool(action) {
  return { ...action, risk: ACTION_RISK, groups: [] }
}

// The input params a TAQ's agentic trigger declares, the ones a grant can pin.
export function taqParams(taq) {
  const trigger = (taq?.triggers || []).find(t => t.resourceType === 'automation:trigger:agentic')

  return (trigger?.inputSchema || [])
    .filter(p => p?.name)
    .map(p => ({ name: p.name, type: p.type || '', required: Boolean(p.required) }))
}

// A ceiling admits its own level and everything below it. A destructive tool
// under a write ceiling is not covered and stays available to grant by name.
// An action is never covered: only a grant naming it gives it to the agent.
export function coveredByFamily(tool, families) {
  if (isAction(tool.name)) return false

  return (families || []).some(
    f =>
      (tool.groups || []).includes(f.group) &&
      (RISK_ORDER[tool.risk] ?? 0) <= (RISK_ORDER[f.maxRisk || 'read'] ?? 0),
  )
}

// What one tool ends up doing. Blocked and absent are one state: an agent that
// may not use a tool and an agent that was never given it come to the same
// thing.
export function modeOf(tool, named, families) {
  const permission = named.get(tool.name)

  if (coveredByFamily(tool, families)) {
    return permission === 'deny' ? 'deny' : permission || defaultModeFor(riskOf(tool))
  }

  if (permission === undefined) return 'deny'
  return permission || defaultModeFor(riskOf(tool))
}

// Grants as stored, split into the two shapes the rest of this reads.
export function splitGrants(grants) {
  return {
    named: new Map((grants || []).filter(g => g.name).map(g => [g.name, g.permission || ''])),
    families: (grants || []).filter(g => g.group),
  }
}

// How many tools sit in each mode, in MODES order, leaving out the ones nothing
// sits in.
export function tally(tools, named, families) {
  const counts = { always: 0, ask: 0, deny: 0 }
  for (const tool of tools) counts[modeOf(tool, named, families)]++
  return MODES.filter(mode => counts[mode]).map(mode => ({ mode, n: counts[mode] }))
}

// How many of the tools an agent holds sit at each risk. A denied tool is not
// held, so a subject's risks and its permissions are two partitions of the same
// set and add up to the same total.
export function riskTally(tools, named, families) {
  const counts = { read: 0, write: 0, destructive: 0 }

  for (const tool of tools) {
    if (modeOf(tool, named, families) === 'deny') continue
    counts[riskOf(tool) || 'read']++
  }

  return counts
}

// Skills are attached to a tool, not chosen: the runtime injects one when the
// tool that triggers it is used. Offering them here invites a choice that
// changes nothing.
export const HIDDEN_AREAS = new Set(['system_skill'])

// Sections are subjects, in the order an agent meets them: what it works with,
// then what it runs, then what it builds on, then who it touches.
//
// Grouping by `usage` and `configuring` instead put 17 tools in one section and
// 94 in the other, and split five subjects across both — every TAQ tool but
// `exec` in one section, `exec` in the other. A subject now appears once, with
// all of its tools, whichever group each one belongs to.
//
// A section holds one subject and not two: reminders are a personal surface and
// share nothing with records but their group, and the schema a namespace
// defines is a different job from the pages that display it.
export const DOMAINS = [
  { key: 'records', areas: ['compose_record'] },
  { key: 'datamodel', areas: ['compose_namespace', 'compose_module'] },
  { key: 'interface', areas: ['compose_page', 'compose_chart'] },
  {
    key: 'automation',
    areas: ['automation_taq', 'automation_workflow', 'automation_trigger', 'automation_event'],
  },
  { key: 'actions', areas: ['taq', 'workflow'] },
  { key: 'people', areas: ['system_user', 'system_role', 'system_auth'] },
  { key: 'ai', areas: ['system_agent', 'system_chatbot'] },
  { key: 'reminders', areas: ['system_reminder'] },
  { key: 'workspace', areas: ['system_application', 'system_theme'] },
]

export const PLACED_AREAS = new Set(DOMAINS.flatMap(d => d.areas))

// compose_record_lookup -> compose_record; discovery_search -> discovery;
// taq_42 -> taq.
export function areaOf(name) {
  const ref = actionRef(name)
  if (ref) return ref.kind

  const parts = String(name).split('_')
  return parts.length > 2 ? `${parts[0]}_${parts[1]}` : parts[0]
}

// Which tools a namespace/module scope actually narrows.
//
// An allow entry describes a compose namespace and its modules, and the policy
// check can say nothing about a resource of any other kind: on 94 of the tools
// it is ignored, and on the two exec tools it makes the runtime refuse the call
// outright. Offering the control on all of them is how a setting that does
// nothing came to look like one that does.
const SCOPABLE = ['compose_record_', 'compose_module_', 'compose_namespace_']

// Scoped by naming the TAQ or workflow instead, not by namespace.
const SCOPE_BLOCKED = ['automation_taq_exec', 'automation_workflow_exec']

export function canScope(name) {
  return SCOPABLE.some(prefix => String(name).startsWith(prefix))
}

export function scopeBlocked(name) {
  return SCOPE_BLOCKED.includes(name)
}

// A namespace scope reaches modules everywhere except on the namespace tools,
// whose resource has no module segment to narrow.
export function scopesModules(name) {
  return canScope(name) && !String(name).startsWith('compose_namespace_')
}

// The sections a set of tools falls into, each with what it lets the agent do.
// The dialog groups its rows by this and the panel summarises by it, so they
// cannot disagree about which subject a tool belongs to.
export function sectionsOf(tools, named, families, label) {
  const byArea = new Map()

  for (const tool of tools) {
    const area = areaOf(tool.name)
    if (HIDDEN_AREAS.has(area)) continue
    if (!byArea.has(area)) byArea.set(area, [])
    byArea.get(area).push(tool)
  }

  const spec = [
    ...DOMAINS,
    { key: 'other', areas: [...byArea.keys()].filter(k => !PLACED_AREAS.has(k)).sort() },
  ]

  return spec
    .map(d => {
      const held = d.areas.filter(k => byArea.has(k)).flatMap(k => byArea.get(k))
      return {
        key: d.key,
        label: label(d.key),
        counts: tally(held, named, families),
        risks: riskTally(held, named, families),
      }
    })
    .filter(d => d.counts.some(c => c.mode !== 'deny'))
}

// Whether a grant carries anything beyond its mode — the note the model reads
// before calling the tool, a narrowing, or a pinned argument. A row shows this
// back so a configured tool can be told from an untouched one without opening
// it.
export function hasSettings(entry) {
  return Boolean(
    entry?.description ||
    entry?.allow?.length ||
    Object.keys(entry?.context?.overrides || {}).length,
  )
}

// The grants an agent keeps once it is confined to one namespace.
//
// A tool's own narrowing names a namespace, and the modules within it. Left
// naming one the agent no longer works in, it names nothing the agent can
// reach: the policy check reads the agent's scope and the tool's and requires
// both, so such a tool is denied everything. Dropping the narrowing is the only
// reading that leaves it usable.
export function confineTo(grants, namespaceID) {
  let cleared = 0

  const tools = (grants || []).map(grant => {
    const allow = grant.allow || []
    const kept = allow.filter(a => String(a.namespaceID) === String(namespaceID))
    if (kept.length !== allow.length) cleared++
    return { ...grant, allow: kept }
  })

  return { tools, cleared }
}

// The two modes a granted tool can be in, and the order they are read in.
// Blocked is not among them: an agent that may not use a tool and one that was
// never given it come to the same thing, and neither is something the agent
// has.
export const SUMMARY_MODES = ['always', 'ask']

// The two questions a subject's row answers, in the order it answers them: how
// much of it runs unattended, and how much of it can change or destroy
// something. Two partitions of the same tools, so each group sums to the row.
export const SUMMARY_COLUMNS = [...SUMMARY_MODES, ...RISK_MODES]

// What an agent's grants amount to: one row per subject carrying both
// partitions, and the same counts summed over the whole agent.
//
// A subject appears once. The counts are the row, so how much of a subject runs
// unattended is read across it, and which subject an agent is heaviest in is
// read down the column.
//
// The total is summed from the subjects themselves. Tallying the whole tool
// list instead counted the tools no subject holds — a skill is attached to the
// tool that triggers it rather than chosen, so it has no subject — and the
// headline came out above the rows beneath it.
export function summaryOf(tools, named, families, label) {
  const subjects = sectionsOf(tools, named, families, label).map(s => {
    const counts = Object.fromEntries(s.counts.map(c => [c.mode, c.n]))

    return {
      key: s.key,
      label: s.label,
      always: counts.always || 0,
      ask: counts.ask || 0,
      ...s.risks,
    }
  })

  const totals = Object.fromEntries(
    SUMMARY_COLUMNS.map(key => [key, subjects.reduce((sum, s) => sum + s[key], 0)]),
  )

  return { total: SUMMARY_MODES.reduce((sum, mode) => sum + totals[mode], 0), totals, subjects }
}
