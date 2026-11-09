// The GDPR Art. 35 classification of a processing operation: the questions,
// which of them still apply, the result they reach and the duties that
// follow. Wording resolves under `project.console.dpia.classification`; the
// server holds the same rules, held to them by the cases both test suites read.

// One step per question, in order. `kind` is how it is answered: `inline`
// (a single choice in a row), `stack` (a single choice in a list) or `multi`;
// `grid` lays a multi choice out in columns. `details` are the options whose
// label carries a line of explanation.
export const STEPS = [
  {
    id: 'pdCats',
    ref: 'Art. 4(1) · 9 · 10 · 30(1)(c)',
    kind: 'multi',
    grid: true,
    options: [
      'identity',
      'ids',
      'location',
      'financial',
      'employment',
      'media',
      'behaviour',
      'children',
      'special',
      'criminal',
      'none',
    ],
  },
  { id: 'mand', ref: 'Art. 35(3)', kind: 'multi', options: ['a', 'b', 'c', 'none'] },
  { id: 'list', ref: 'Art. 35(4)', kind: 'inline', options: ['yes', 'no'] },
  {
    id: 'crit',
    ref: 'Art. 35(1) · WP29 WP248',
    kind: 'multi',
    options: ['1', '2', '3', '4', '5', '6', '7', '8', '9', 'none'],
  },
  {
    id: 'exempt',
    ref: 'Art. 35(5) · 35(10)',
    kind: 'stack',
    options: ['list5', 'law', 'similar', 'none'],
    details: ['list5', 'law', 'similar'],
  },
]

const MULTI = new Set(STEPS.filter(s => s.kind === 'multi').map(s => s.id))

// The exemptions that still lift a DPIA an Art. 35(3) case or the authority's
// list requires: a law already assessed (Art. 35(10)) and an assessment
// already covering similar processing (Art. 35(1)).
const HARD_EXEMPT = ['law', 'similar', 'none']

const list = v => (Array.isArray(v) ? v : [])
const beyondNone = vv => list(vv).filter(v => v !== 'none')

// What the answers settle so far, the facts the steps and the result read.
const facts = c => {
  const cats = list(c.pdCats)
  const mand = beyondNone(c.mand)
  const nCrit = beyondNone(c.crit).length
  const hardReq = mand.length > 0 || c.list === 'yes'
  const req = hardReq || nCrit >= 2
  return {
    out: cats.length === 1 && cats[0] === 'none',
    mand,
    listed: c.list === 'yes',
    nCrit,
    hardReq,
    req,
    exempt:
      req && !!c.exempt && c.exempt !== 'none' && (!hardReq || HARD_EXEMPT.includes(c.exempt)),
  }
}

// Why a step no longer applies, as a key under `skip`, or '' when it does.
export const skipReason = (id, c = {}) => {
  const f = facts(c)
  switch (id) {
    case 'mand':
    case 'list':
    case 'crit':
      return f.out ? 'noPersonalData' : ''
    case 'exempt':
      return f.out ? 'noPersonalData' : !f.req ? 'notRequired' : ''
    default:
      return ''
  }
}

// Whether a skipped step still shows its options, muted: the exemptions, once
// personal data is processed.
export const showsPreview = (id, c = {}) =>
  id === 'exempt' && !!skipReason(id, c) && skipReason(id, c) !== 'noPersonalData'

// The options a step offers for these answers: under a mandatory case the
// exemptions narrow to those that can still lift it.
export const optionsFor = (step, c = {}) =>
  step.id === 'exempt' && facts(c).hardReq
    ? step.options.filter(o => HARD_EXEMPT.includes(o))
    : step.options

export const isAnswered = (id, c = {}) => (MULTI.has(id) ? list(c[id]).length > 0 : !!c[id])

// The steps that still apply and how many of them are answered.
export const progress = (c = {}) => {
  const live = STEPS.filter(s => !skipReason(s.id, c))
  const done = live.filter(s => isAnswered(s.id, c)).length
  return { live: live.length, done, complete: done === live.length }
}

// The answers after one option is picked. A single choice picked again is
// cleared; in a multi choice "none" stands alone.
export const pick = (c = {}, id, value) => {
  if (!MULTI.has(id)) return { ...c, [id]: c[id] === value ? undefined : value }
  const cur = list(c[id])
  if (value === 'none') return { ...c, [id]: cur.includes('none') ? [] : ['none'] }
  const rest = cur.filter(v => v !== 'none')
  return { ...c, [id]: rest.includes(value) ? rest.filter(v => v !== value) : [...rest, value] }
}

// The outcomes, each as its tone (a hue) and icon. Empty is "not yet
// classified".
const OUTCOMES = {
  'out-of-scope': { tone: 'slate', icon: 'pi-ban' },
  exempt: { tone: 'amber', icon: 'pi-file-check' },
  required: { tone: 'red', icon: 'pi-exclamation-triangle' },
  recommended: { tone: 'amber', icon: 'pi-exclamation-circle' },
  'not-required': { tone: 'green', icon: 'pi-check-circle' },
  '': { tone: 'slate', icon: 'pi-circle' },
}

// The tone and icon of a stored result.
export const outcomeOf = result => OUTCOMES[result] || OUTCOMES['']

// The classification the answers reach: `result` (the stored value, '' while
// not yet classified), `basis` (a key under `basis` and its arguments, the
// article it rests on) and the outcome's tone and icon. The first rule that
// matches decides; an exemption rests on the article its own answer names.
export const classify = (c = {}) => {
  const f = facts(c)
  const at = (result, key, args = {}) => ({ result, basis: { key, args }, ...OUTCOMES[result] })
  if (f.out) return at('out-of-scope', 'outOfScope')
  if (f.exempt) return at('exempt', c.exempt)
  if (f.req) {
    if (f.mand.length) return at('required', 'mandatory', { cases: f.mand.join(', ') })
    if (f.listed) return at('required', 'listed')
    return at('required', 'criteria', { count: f.nCrit })
  }
  const { complete } = progress(c)
  if (complete && f.nCrit === 1) return at('recommended', 'criteria', { count: 1 })
  if (complete) return at('not-required', 'notRequired')
  return at('', 'pending')
}

// The duties that follow from a result, each a key under `duties`, its
// article and icon. Reusing the assessment for the AI Act's fundamental
// rights impact assessment applies only to a process that includes an agent.
export const duties = (c = {}, hasAgent = false) => {
  const { result } = classify(c)
  const out = []
  const add = (when, key, ref, icon = 'pi-check') => when && out.push({ key, ref, icon })

  if (result === 'required') {
    add(true, 'describe', 'Art. 35(7)(a)', 'pi-file')
    add(true, 'necessity', 'Art. 35(7)(b)', 'pi-sliders-h')
    add(true, 'risks', 'Art. 35(7)(c)', 'pi-exclamation-triangle')
    add(true, 'measures', 'Art. 35(7)(d)', 'pi-shield')
    add(true, 'dpoAdvice', 'Art. 35(2)', 'pi-user')
    add(true, 'subjectViews', 'Art. 35(9)', 'pi-users')
    add(true, 'review', 'Art. 35(11)', 'pi-refresh')
    add(true, 'priorConsultation', 'Art. 36(1)', 'pi-building-columns')
    add(hasAgent, 'friaReuse', 'AI Act Art. 27(4)', 'pi-microchip')
  }
  if (result === 'exempt') {
    add(true, 'documentExemption', 'Art. 5(2)', 'pi-file')
    add(true, 'recordOfProcessing', 'Art. 30', 'pi-list')
  }
  if (result === 'recommended') {
    add(true, 'documentDecision', 'Art. 5(2)', 'pi-file')
    add(true, 'considerDpia', 'WP29 WP248', 'pi-clipboard')
  }
  if (result === 'not-required') add(true, 'recordOfProcessing', 'Art. 30', 'pi-list')
  if (result === 'not-required' || result === 'recommended')
    add(true, 'reassess', 'Art. 35(11)', 'pi-refresh')
  return out
}
