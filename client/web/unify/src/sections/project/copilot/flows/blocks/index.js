import { blockFlow } from './engine'
import content from './kinds/content'
import iframe from './kinds/iframe'
import metric from './kinds/metric'
import progress from './kinds/progress'
import record from './kinds/record'
import recordList from './kinds/recordList'
import recordRevisions from './kinds/recordRevisions'

// The block kinds that have a co-pilot, each spec turned into its flow.
export const SPECS = [content, iframe, metric, progress, record, recordList, recordRevisions]

export const BLOCK_FLOWS = SPECS.map(blockFlow)

// The flow that puts a `kind` block on a page; null for a kind without one.
export const blockFlowFor = kind => BLOCK_FLOWS.find(f => f.blockKind === kind) || null
