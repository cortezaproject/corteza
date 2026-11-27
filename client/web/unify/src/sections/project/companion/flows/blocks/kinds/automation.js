import { textField } from '../engine'
import { listAll } from '@/utils/listAll'

// Flow 6.4, Automation: a button that runs one of the project's TAQs by hand.
// It never makes a TAQ; one that is switched off is offered disabled, since
// @Human refuses to run it.

const K = 'project.console.companion.blocks.kinds.Automation'

const taqName = taq => String(taq.meta?.short || taq.handle || taq.automationID)

// What a button can run: every manual trigger of the project's TAQs, as
// Compose's button editor finds them. A TAQ with several names the trigger
// too.
export const manualTargets = (taqs = []) =>
  taqs.flatMap(taq => {
    const manual = (taq.triggers || []).filter(t => t.eventType === 'onManual' && t.handle)
    return manual.map(t => ({
      value: `${taq.automationID}:${t.handle}`,
      automationID: String(taq.automationID),
      triggerHandle: String(t.handle),
      resourceType: String(t.resourceType || 'compose'),
      name: manual.length > 1 && t.meta?.short ? `${taqName(taq)} (${t.meta.short})` : taqName(taq),
      enabled: taq.enabled !== false && t.enabled !== false,
    }))
  })

const targets = r => r.live.targets || []

// The target picked, while it can still run.
const chosen = r => targets(r).find(x => x.value === r.a.target && x.enabled) || null

const label = r => String(r.a.label ?? '').trim()

export default {
  kind: 'Automation',
  key: '6.4',
  intents: [
    { key: 'advance', tag: 'common' },
    { key: 'send' },
    { key: 'destructive', seeds: { danger: true } },
  ],
  switches: [{ key: 'danger', on: false }],
  deps: ['automations'],
  async load({ project, automationAPI }) {
    const set = automationAPI
      ? await listAll(automationAPI, 'ngAutomationList', {
          projectID: String(project.projectID),
          disabled: 1,
          limit: 1000,
        }).then(res => res?.set || [])
      : []
    return { targets: manualTargets(set) }
  },
  defaults: r => {
    const first = targets(r).find(x => x.enabled)
    const picked = targets(r).find(x => x.value === r.draft.answers?.target) || first
    return { target: first?.value || '', label: picked?.name || '' }
  },
  fields: r => [
    {
      key: 'target',
      type: 'select',
      label: r.t(`${K}.fields.target.label`),
      value: chosen(r)?.value || '',
      options: targets(r).map(x =>
        x.enabled
          ? { value: x.value, label: x.name }
          : { value: x.value, label: r.t(`${K}.disabled`, { name: x.name }), disabled: true },
      ),
      placeholder: r.t(`${K}.fields.target.placeholder`),
      hint: r.t(`${K}.fields.target.hint`),
      error: r.problems.find(p => p.key === 'target')?.text || '',
    },
    textField(r, 'label'),
  ],
  notes: r => [r.t(`${K}.workflows`)],
  problems: r => {
    const out = []
    if (!chosen(r)) out.push({ key: 'target', step: 3, text: r.t(`${K}.problems.target`) })
    if (!label(r)) out.push({ key: 'label', step: 3, text: r.t(`${K}.problems.label`) })
    return out
  },
  title: () => '',
  cellTitle: r => label(r),
  options: r => {
    const x = chosen(r)
    return {
      buttons: x
        ? [
            {
              label: label(r),
              variant: r.a.danger ? 'danger' : 'primary',
              enabled: true,
              automationID: x.automationID,
              triggerHandle: x.triggerHandle,
              resourceType: x.resourceType,
              scriptType: 'taq',
            },
          ]
        : [],
      magnifyOption: '',
    }
  },
  summary: r => r.t(`${K}.summary`, { label: label(r) || '—', name: chosen(r)?.name || '—' }),
}
