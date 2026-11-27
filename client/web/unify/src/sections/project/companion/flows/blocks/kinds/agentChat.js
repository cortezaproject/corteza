import { agentName, missingForInvocation } from '../../../../config/agents'
import { textField } from '../engine'
import { listAll } from '@/utils/listAll'

// Flow 6.3, AgentChat: a chat panel on the page, answered by one of the
// project's agents. It never makes an agent; one that cannot run yet is
// offered disabled, saying why.

const K = 'project.console.companion.blocks.kinds.AgentChat'

// The project's agents as the flow offers them; `missing` is what keeps one
// from answering (`inactive`, `provider`, `model`), empty when it can.
export const agentChoices = (agents = [], providers = []) =>
  agents.map(a => ({
    agentID: String(a.agentID),
    name: agentName(a) || String(a.agentID),
    missing: missingForInvocation(a, providers),
  }))

const agents = r => r.live.agents || []

// The agent picked, while it can still answer.
const chosen = r => agents(r).find(a => a.agentID === r.a.agentID && !a.missing.length) || null

export default {
  kind: 'AgentChat',
  key: '6.3',
  intents: [
    { key: 'onScreen', tag: 'common' },
    { key: 'lookUp' },
    { key: 'draft', tag: 'highRisk' },
  ],
  switches: [{ key: 'resume', on: true }],
  deps: ['agents'],
  async load({ project, systemAPI }) {
    const projectID = String(project.projectID)
    const [list, providers] = await Promise.all([
      listAll(systemAPI, 'agentList', { projectID, limit: 1000 }).then(res => res?.set || []),
      systemAPI
        .llmProviderList({ status: 'active' })
        .then(res => (res?.set || []).filter(p => !p.isGuard))
        .catch(() => []),
    ])
    return { agents: agentChoices(list, providers) }
  },
  defaults: r => {
    const first = agents(r).find(a => !a.missing.length)
    const picked = agents(r).find(a => a.agentID === r.draft.answers?.agentID) || first
    return {
      agentID: first?.agentID || '',
      title: picked ? r.t(`${K}.defaultTitle`, { agent: picked.name }) : '',
    }
  },
  fields: r => [
    {
      key: 'agentID',
      type: 'select',
      label: r.t(`${K}.fields.agentID.label`),
      value: chosen(r)?.agentID || '',
      options: agents(r).map(a =>
        a.missing.length
          ? {
              value: a.agentID,
              label: r.t(`${K}.unready`, {
                agent: a.name,
                why: r.t(`${K}.missing.${a.missing[0]}`),
              }),
              disabled: true,
            }
          : { value: a.agentID, label: a.name },
      ),
      placeholder: r.t(`${K}.fields.agentID.placeholder`),
      hint: r.t(`${K}.fields.agentID.hint`),
      error: r.problems.find(p => p.key === 'agentID')?.text || '',
    },
    textField(r, 'title'),
  ],
  problems: r => (chosen(r) ? [] : [{ key: 'agentID', step: 3, text: r.t(`${K}.problems.agent`) }]),
  options: r => {
    const id = chosen(r)?.agentID || ''
    return { allowedAgentIDs: id ? [id] : [], defaultAgentID: id, autoResume: !!r.a.resume }
  },
  summary: r => r.t(`${K}.summary`, { agent: chosen(r)?.name || '—' }),
}
