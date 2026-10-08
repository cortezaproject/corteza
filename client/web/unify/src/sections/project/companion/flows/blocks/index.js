import { blockFlow } from './engine'
import agentChat from './kinds/agentChat'
import automation from './kinds/automation'
import calendar from './kinds/calendar'
import chart from './kinds/chart'
import chatbotInbox from './kinds/chatbotInbox'
import comment from './kinds/comment'
import content from './kinds/content'
import file from './kinds/file'
import geometry from './kinds/geometry'
import iframe from './kinds/iframe'
import metric from './kinds/metric'
import navigation from './kinds/navigation'
import progress from './kinds/progress'
import record from './kinds/record'
import recordList from './kinds/recordList'
import recordOrganizer from './kinds/recordOrganizer'
import recordRevisions from './kinds/recordRevisions'
import tabs from './kinds/tabs'

// The block kinds that have a companion, each spec turned into its flow.
export const SPECS = [
  agentChat,
  automation,
  calendar,
  chart,
  chatbotInbox,
  comment,
  content,
  file,
  geometry,
  iframe,
  metric,
  navigation,
  progress,
  record,
  recordList,
  recordOrganizer,
  recordRevisions,
  tabs,
]

export const BLOCK_FLOWS = SPECS.map(blockFlow)

// The flow that puts a `kind` block on a page; null for a kind without one.
export const blockFlowFor = kind => BLOCK_FLOWS.find(f => f.blockKind === kind) || null
