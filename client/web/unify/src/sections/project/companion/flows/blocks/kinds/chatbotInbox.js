import { chatbotName } from '../../../../config/chatbots'
import { choiceField, titleText, textField } from '../engine'
import { listAll } from '@/utils/listAll'

// Flow 6.7, ChatbotInbox: the conversations of one of the project's chatbots,
// for people to watch and answer. It never makes a chatbot; a switched-off
// one can be picked, and its inbox stays empty until it is switched on.

const K = 'project.console.companion.blocks.kinds.ChatbotInbox'

export const STATUSES = ['open', 'pending', 'everything']

// The conversation states each choice shows.
export const STATUS_FILTERS = {
  open: ['handoff_requested', 'handoff_active'],
  pending: ['handoff_requested', 'handoff_active', 'active'],
  everything: ['handoff_requested', 'handoff_active', 'active', 'closed'],
}

export const chatbotChoices = (chatbots = []) =>
  chatbots.map(c => ({
    chatbotID: String(c.chatbotID),
    name: chatbotName(c) || String(c.chatbotID),
    enabled: !!c.enabled,
  }))

const chatbots = r => r.live.chatbots || []

// The chatbot picked, while it is still one of the project's.
const chosen = r => chatbots(r).find(c => c.chatbotID === r.a.chatbotID) || null

const status = r => (STATUSES.includes(r.a.status) ? r.a.status : 'open')

export default {
  kind: 'ChatbotInbox',
  key: '6.7',
  intents: [
    { key: 'watch', tag: 'common', seeds: { status: 'open' } },
    { key: 'review', tag: 'highRisk', seeds: { status: 'everything', autoopen: false } },
    { key: 'takeOver', seeds: { status: 'open' } },
  ],
  switches: [
    { key: 'autoopen', on: true },
    { key: 'showfilter', on: true },
  ],
  deps: ['chatbots'],
  async load({ project, systemAPI }) {
    const set = await listAll(systemAPI, 'chatbotList', {
      projectID: String(project.projectID),
      limit: 1000,
    }).then(res => res?.set || [])
    return { chatbots: chatbotChoices(set) }
  },
  defaults: r => {
    const first = chatbots(r).find(c => c.enabled) || chatbots(r)[0]
    const picked = chatbots(r).find(c => c.chatbotID === r.draft.answers?.chatbotID) || first
    return {
      chatbotID: first?.chatbotID || '',
      status: 'open',
      title: picked ? r.t(`${K}.defaultTitle`, { chatbot: picked.name }) : '',
    }
  },
  fields: r => [
    {
      key: 'chatbotID',
      type: 'select',
      label: r.t(`${K}.fields.chatbotID.label`),
      value: chosen(r)?.chatbotID || '',
      options: chatbots(r).map(c => ({
        value: c.chatbotID,
        label: c.enabled ? c.name : r.t(`${K}.switchedOff`, { chatbot: c.name }),
      })),
      placeholder: r.t(`${K}.fields.chatbotID.placeholder`),
      hint: r.t(`${K}.fields.chatbotID.hint`),
      error: r.problems.find(p => p.key === 'chatbotID')?.text || '',
    },
    choiceField(r, 'status', STATUSES, { value: status(r) }),
    textField(r, 'title'),
  ],
  notes: r =>
    chosen(r) && !chosen(r).enabled ? [r.t(`${K}.offNote`, { chatbot: chosen(r).name })] : [],
  problems: r =>
    chosen(r) ? [] : [{ key: 'chatbotID', step: 3, text: r.t(`${K}.problems.chatbot`) }],
  options: r => ({
    chatbotIDs: chosen(r) ? [chosen(r).chatbotID] : [],
    statusFilter: [...STATUS_FILTERS[status(r)]],
    refreshRate: 5,
    showRefresh: false,
    autoOpenFirst: !!r.a.autoopen,
    showFilter: !!r.a.showfilter,
  }),
  summary: r =>
    r.t(`${K}.summary`, {
      chatbot: chosen(r)?.name || '—',
      status: r.t(`${K}.fields.status.options.${status(r)}`),
      title: titleText(r),
    }),
}
