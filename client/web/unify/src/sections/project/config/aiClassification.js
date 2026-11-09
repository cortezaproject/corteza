// The EU AI Act classification of an AI system: the questions, which of them
// still apply, the result they reach and the duties that follow. Wording
// resolves under `project.console.aiSystems.classification`; the server holds
// the same rules (server/system/types/project_ai_system_classification.go),
// held to them by the cases both test suites read.

const Y = ['yes', 'no']

// One step per question, in order. `kind` is how it is answered: `inline`
// (a single choice in a row), `stack` (a single choice in a list) or `multi`.
export const STEPS = [
  { id: 'ai', ref: 'Art. 3(1)', kind: 'inline', options: Y },
  { id: 'excl', ref: 'Art. 2', kind: 'inline', options: ['no', 'yes'] },
  {
    id: 'prohib',
    ref: 'Art. 5(1)',
    kind: 'multi',
    options: ['a', 'b', 'ba', 'bb', 'c', 'd', 'e', 'f', 'g', 'h', 'none'],
  },
  { id: 'annex1', ref: 'Art. 6(1) · Annex I', kind: 'inline', options: Y },
  {
    id: 'annex3',
    ref: 'Art. 6(2) · Annex III',
    kind: 'stack',
    options: ['1', '2', '3', '4', '5', '6', '7', '8', 'none'],
  },
  { id: 'profiling', ref: 'Art. 6(3)', kind: 'inline', options: Y },
  { id: 'derog', ref: 'Art. 6(3)', kind: 'stack', options: ['a', 'b', 'c', 'd', 'none'] },
  { id: 'transp', ref: 'Art. 50', kind: 'multi', options: ['1', '2', '3', '4', 'none'] },
  { id: 'role', ref: 'Art. 3(3)–(4)', kind: 'inline', options: ['provider', 'deployer', 'both'] },
]

const MULTI = new Set(STEPS.filter(s => s.kind === 'multi').map(s => s.id))

const beyondNone = vv => (vv || []).some(v => v !== 'none')

// What the answers settle so far, the facts the steps and the result read.
const facts = c => {
  const out = c.ai === 'no' || c.excl === 'yes'
  const prohib = beyondNone(c.prohib)
  return {
    out,
    prohib,
    hrPath: !out && !prohib,
    annex3: !!c.annex3 && c.annex3 !== 'none',
  }
}

// Why a step no longer applies, as a key under `skip`, or '' when it does.
export const skipReason = (id, c = {}) => {
  const f = facts(c)
  switch (id) {
    case 'excl':
      return c.ai === 'no' ? 'notAi' : ''
    case 'prohib':
      return f.out ? 'outOfScope' : ''
    case 'annex1':
    case 'transp':
      return f.out ? 'outOfScope' : f.prohib ? 'prohibited' : ''
    case 'annex3':
      return !f.hrPath ? 'notNeeded' : c.annex1 === 'yes' ? 'annex1' : ''
    case 'profiling':
      return !f.hrPath || c.annex1 === 'yes' ? 'notNeeded' : !f.annex3 ? 'annex3Only' : ''
    case 'derog':
      return !f.hrPath || c.annex1 === 'yes'
        ? 'notNeeded'
        : !f.annex3
          ? 'annex3Only'
          : c.profiling === 'yes'
            ? 'profiles'
            : ''
    case 'role':
      return f.out ? 'outOfScope' : ''
    default:
      return ''
  }
}

export const isAnswered = (id, c = {}) => (MULTI.has(id) ? (c[id] || []).length > 0 : !!c[id])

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
  const cur = c[id] || []
  if (value === 'none') return { ...c, [id]: cur.includes('none') ? [] : ['none'] }
  const rest = cur.filter(v => v !== 'none')
  return { ...c, [id]: rest.includes(value) ? rest.filter(v => v !== value) : [...rest, value] }
}

// The outcomes, each as its stored risk class, legal basis, tone (a hue) and
// icon. Empty is "not yet classified".
const OUTCOMES = {
  'out-of-scope': { tone: 'slate', icon: 'pi-ban' },
  prohibited: { tone: 'red', icon: 'pi-times-circle' },
  high: { tone: 'red', icon: 'pi-exclamation-triangle' },
  'not-high': { tone: 'amber', icon: 'pi-file-check' },
  limited: { tone: 'blue', icon: 'pi-eye' },
  minimal: { tone: 'green', icon: 'pi-check-circle' },
  '': { tone: 'slate', icon: 'pi-circle' },
}

// The classification the answers reach: `riskClass` (the stored value),
// `basis` (the article it rests on), `reason` (which summary applies) and the
// outcome's tone and icon. The first rule that matches decides.
export const classify = (c = {}) => {
  const f = facts(c)
  const at = (riskClass, basis, reason = riskClass) => ({
    riskClass,
    basis,
    reason,
    ...OUTCOMES[riskClass],
  })
  if (c.ai === 'no') return at('out-of-scope', 'Art. 3(1)', 'notAi')
  if (c.excl === 'yes') return at('out-of-scope', 'Art. 2', 'excluded')
  if (f.prohib) return at('prohibited', 'Art. 5(1)')
  if (c.annex1 === 'yes') return at('high', 'Art. 6(1) · Annex I', 'annex1')
  if (f.annex3 && (c.profiling === 'yes' || c.derog === 'none'))
    return at(
      'high',
      `Art. 6(2) · Annex III(${c.annex3})`,
      c.profiling === 'yes' ? 'profiles' : 'noDerogation',
    )
  if (f.annex3 && c.derog) return at('not-high', 'Art. 6(3)', 'derogation')
  if (beyondNone(c.transp)) return at('limited', 'Art. 50')
  if (progress(c).complete) return at('minimal', 'Art. 95')
  return at('', '', 'pending')
}

// When duties not in force from the start apply (Art. 113): the two
// prohibitions added to Art. 5(1), and the high-risk duties by the annex that
// makes a system high-risk. ISO dates.
export const APPLIES_FROM = {
  newProhibitions: '2026-12-02',
  annex3: '2027-12-02',
  annex1: '2028-08-02',
}
const NEW_PROHIBITIONS = ['ba', 'bb']

// The duties that follow from a result, each a key under `duties`, its
// article, icon and, for one not yet in force from the start, the ISO date it
// applies `from`. Duties for providers or deployers only drop out once the
// role says the project is not one. EU database registration, the
// fundamental rights impact assessment and informing affected people follow
// Annex III only; a point 2 system is registered nationally.
export const duties = (c = {}) => {
  const { riskClass } = classify(c)
  const role = c.role || 'both'
  const P = role !== 'deployer'
  const D = role !== 'provider'
  const out = []
  const add = (when, key, ref, icon = 'pi-check', from = '') =>
    when && out.push({ key, ref, icon, ...(from ? { from } : {}) })

  if (riskClass === 'prohibited') {
    const picked = (c.prohib || []).filter(v => v !== 'none')
    const onlyNew = picked.every(v => NEW_PROHIBITIONS.includes(v))
    add(true, 'stopUse', 'Art. 5', 'pi-times-circle', onlyNew ? APPLIES_FROM.newProhibitions : '')
    add(true, 'redesign', 'Art. 5', 'pi-refresh')
    return out
  }
  if (riskClass === 'high') {
    const annex3 = c.annex1 !== 'yes'
    const national = annex3 && c.annex3 === '2'
    const from = annex3 ? APPLIES_FROM.annex3 : APPLIES_FROM.annex1
    const high = (when, key, ref) => add(when, key, ref, 'pi-check', from)
    high(P, 'riskManagement', 'Art. 9')
    high(P, 'dataGovernance', 'Art. 10')
    high(P, 'technicalDocumentation', 'Art. 11 · Annex IV')
    high(P, 'recordKeeping', 'Art. 12')
    high(P, 'instructions', 'Art. 13')
    high(P, 'humanOversight', 'Art. 14')
    high(P, 'accuracy', 'Art. 15')
    high(P, 'qualityManagement', 'Art. 17')
    high(P, 'conformity', 'Art. 43 · 48')
    high(P && annex3 && !national, 'registration', 'Art. 49(1)')
    high(P && national, 'registerNational', 'Art. 49(5)')
    high(P, 'postMarket', 'Art. 72 · 73')
    high(D, 'useAndMonitor', 'Art. 26')
    high(D, 'assignOversight', 'Art. 26(2)')
    high(D, 'reportToProvider', 'Art. 26(5)')
    high(D && annex3, 'informAffected', 'Art. 26(11)')
    high(D && annex3 && !national, 'fria', 'Art. 27')
    high(D && annex3 && !national, 'registerUse', 'Art. 49(3)')
  }
  if (riskClass === 'not-high') {
    add(P, 'documentAssessment', 'Art. 6(4)', 'pi-file')
    add(P, 'registerNotHigh', 'Art. 49(2)', 'pi-database')
  }
  if (riskClass && riskClass !== 'out-of-scope') {
    const transp = c.transp || []
    add(transp.includes('1') && P, 'informInteraction', 'Art. 50(1)', 'pi-comment')
    add(transp.includes('2') && P, 'markSynthetic', 'Art. 50(2)', 'pi-verified')
    add(transp.includes('3') && D, 'informEmotion', 'Art. 50(3)', 'pi-eye')
    add(transp.includes('4') && D, 'discloseDeepFakes', 'Art. 50(4)', 'pi-info-circle')
    add(true, 'aiLiteracy', 'Art. 4', 'pi-graduation-cap')
    add(riskClass === 'minimal' || riskClass === 'limited', 'codesOfConduct', 'Art. 95', 'pi-users')
  }
  return out
}

// Whether a duty's `from` date is still ahead of `now`.
export const notYetInForce = (d, now = new Date()) => !!d.from && new Date(d.from) > now
