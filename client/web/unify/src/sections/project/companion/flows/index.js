import { STAGES } from '../../config/stages'
import { setupNeighbours } from '../shell'
import agents from './agents'
import aiProviders from './aiProviders'
import { BLOCK_FLOWS } from './blocks'
import chatbots from './chatbots'
import dataLayer from './dataLayer'
import gates from './gates'
import infraProviders from './infraProviders'
import pages from './pages'
import roles from './roles'
import thisPage from './thisPage'

// Every companion flow, by key. A flow declares the section it belongs to,
// its steps (label and subtitle keys), `available` (whether its section
// offers it), `seed` (the draft it opens on, given the previous one),
// `build` (one step as the shell renders it), `applySteps` (what applying
// runs, in order), `rebase` (the draft after a partial apply, given what
// went through), `afterApply` (what follows a full apply, given the result,
// the apply context and the draft applied), the label of its
// last step's button and the message shown once applied — a key, or a
// function of the draft and the apply context. A `label` (or the key
// `labelKey`) names the flow in the companion's header in place of its
// section. `resume` (async, given the draft, { key, flow, draft, result } of
// a flow it launched that has applied, and the apply context) is the draft
// once that flow is back.
export const FLOWS = Object.fromEntries(
  [
    roles,
    gates,
    aiProviders,
    infraProviders,
    dataLayer,
    agents,
    chatbots,
    pages,
    thisPage,
    ...BLOCK_FLOWS,
  ].map(f => [f.key, f]),
)

export const flowByKey = key => FLOWS[key] || null

export const flowForSection = (stage, section) =>
  Object.values(FLOWS).find(f => f.stage === stage && f.section === section) || null

const SETUP_SECTIONS = STAGES.find(s => s.key === 'setup').sections.map(s => s.key)

// The Setup flows before and after this one that `applicable` lets the
// person apply; null while there are none.
export const neighboursOf = (key, applicable) =>
  setupNeighbours(key, FLOWS, SETUP_SECTIONS, applicable)
