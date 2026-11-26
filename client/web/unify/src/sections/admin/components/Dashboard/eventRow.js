import { resourceKind } from '@planetcrust/human-vue'
import { detailOf, subjectOf } from '../../views/system/ActionLog/row'
import { describeEvent } from './eventLabel'

const WORKFLOW = 'corteza::automation:workflow'
const FALLBACK = { icon: 'pi pi-circle', hue: 'gray' }

const given = id => !!id && String(id) !== '0'

// One dashboard item (an action-log entry or a workflow session, as the
// attention list and the bucket dialog hold them) in the Event log's row
// shape: the kind's tile, whether it failed, the event, its subject and
// details, who acted and when.
export function eventRow(item) {
  const raw = item?.raw || {}

  if (item?.kind === 'session') {
    const kind = resourceKind(WORKFLOW) ?? FALLBACK
    return {
      icon: kind.icon,
      hue: kind.hue,
      failed: raw.status === 'failed',
      event: describeEvent(WORKFLOW, 'run'),
      subject: item.title || '',
      detail: item.detail || '',
      actorID: given(raw.createdBy) ? String(raw.createdBy) : '',
      at: item.at,
    }
  }

  const kind = resourceKind(raw.resource) ?? FALLBACK
  const subject = subjectOf(raw)
  return {
    icon: kind.icon,
    hue: kind.hue,
    failed: !!raw.error,
    event: describeEvent(raw.resource, raw.action),
    subject,
    detail: raw.error || detailOf(raw, subject),
    actorID: given(raw.actorID) ? String(raw.actorID) : '',
    at: item?.at || raw.timestamp,
  }
}

// What a status reads as on a rounded pill: the tone of its meaning.
const TONES = {
  active: 'positive',
  enabled: 'positive',
  published: 'positive',
  draft: 'info',
  suspended: 'attention',
  disabled: 'attention',
  deprecated: 'attention',
}

export const statusTone = status => TONES[status] || 'neutral'
