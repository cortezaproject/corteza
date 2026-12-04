import { useConfirmDelete, useHeldLoading } from '@planetcrust/human-vue'
import { computed, inject, onMounted, provide, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  duplicateOf,
  ENFORCEMENT_RESOURCE,
  EVENT_TITLES,
  eventLabel,
  eventTitles,
  goneSteps,
  MODULE_RESOURCE,
  ruleFromApi,
  rulePayload,
  targetID,
} from '../../config/monitoringRules'
import { personName } from '../../config/people'
import { scenarioFromApi } from '../../config/riskFrameworks'
import { enforcementFromApi } from '../../config/runtimeEnforcement'
import { aiSystemFromApi } from '../../config/aiSystems'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useRecords } from '../../composables/useRecords'
import { relativeTime } from '../../utils/time'
import { listAll } from '@/utils/listAll'

export const T = 'project.console.monitoringRules'

// A select reads '' as nothing chosen, so the empty option rides on a stand-in.
export const NONE = '\u0000none'
export const unNone = v => (v === NONE || v == null ? '' : v)

const RULE_REGISTER = Symbol('ruleRegister')

// The register's parts read what the register holds through this.
export const useRuleRegisterContext = () => inject(RULE_REGISTER)

// What the Monitoring Rules register shares between its list and its editor:
// the version's rules, the event catalogue and what a step may name, the
// list's search and filter, and the words a rule reads as.
export function useRuleRegister(props) {
  const { t, locale } = useI18n()
  const $SystemAPI = inject('$SystemAPI')
  const $ComposeAPI = inject('$ComposeAPI')
  const $toast = inject('$toast', null)
  const { openId, open, replace, close } = useOpenPanel()

  const mayEdit = useAreaCapability(() => props.project, 'govern.monitoringRules', 'edit')
  const editable = computed(() => props.editable && mayEdit.value)
  const readOnly = useReadOnlyLine(
    () => props.project,
    () => props.editable,
    mayEdit,
  )

  const project = toRef(props, 'project')
  const members = toRef(props, 'members')
  const projectID = computed(() => String(props.project?.projectID || ''))

  const records = useRecords(project, {
    list: 'projectMonitoringRuleList',
    create: 'projectMonitoringRuleCreate',
    update: 'projectMonitoringRuleUpdate',
    remove: 'projectMonitoringRuleDelete',
    idKey: 'projectMonitoringRuleID',
    fromApi: ruleFromApi,
    toPayload: rulePayload,
  })
  const { items, loading, failed } = records
  const pending = useHeldLoading(loading)

  // The event catalogue, and the version's scenarios, AI systems, enforcements
  // and modules, for the pickers and the card lines.
  const catalogue = ref([])
  const scenarios = ref([])
  const systems = ref([])
  const enforcements = ref([])
  const modules = ref([])
  const graphIDs = ref(null)

  // The IDs of what the version holds that a step may name.
  const held = computed(() =>
    graphIDs.value ? new Set([...graphIDs.value, ...enforcements.value.map(e => e.id)]) : null,
  )

  const loadRefs = async () => {
    const id = projectID.value
    const [ev, c, s, e, g] = await Promise.all([
      $SystemAPI.projectMonitoringRuleEvents({ projectID: id }),
      listAll($SystemAPI, 'projectFriaScenarioList', { projectID: id, limit: 500 }),
      listAll($SystemAPI, 'projectAiSystemList', { projectID: id, limit: 500 }),
      listAll($SystemAPI, 'projectRuntimeEnforcementList', { projectID: id, limit: 500 }),
      $SystemAPI.projectGraph({ projectID: id }),
    ])
    catalogue.value = Array.isArray(ev) ? ev : []
    scenarios.value = (c?.set || []).map(scenarioFromApi)
    systems.value = (s?.set || []).map(aiSystemFromApi)
    enforcements.value = (e?.set || []).map(enforcementFromApi)
    modules.value = (g?.nodes || [])
      .filter(n => n.kind === 'module')
      .map(n => ({ id: String(n.id), name: n.name || '' }))
    graphIDs.value = (g?.nodes || []).map(n => String(n.id))
    loadFields()
  }

  // The fields of the version's modules, by module ID, for a step's field.
  const fields = ref({})
  const loadFields = async () => {
    const namespaceID = String(props.project?.config?.namespaceID || '')
    if (!namespaceID || namespaceID === '0') return
    const { set = [] } = await listAll($ComposeAPI, 'moduleList', { namespaceID, limit: 1000 })
    fields.value = Object.fromEntries(
      (set || []).map(m => [
        String(m.moduleID),
        (m.fields || []).map(f => ({ name: f.name, label: f.label || f.name })),
      ]),
    )
  }

  // The catalogue's event titles, for the editor and the Evidence modal.
  const titles = computed(() => eventTitles(catalogue.value))
  provide(EVENT_TITLES, titles)

  onMounted(() =>
    Promise.all([records.load(), loadRefs()]).catch(err =>
      $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
    ),
  )

  const scenarioOf = id => scenarios.value.find(s => s.id === id) || null
  const scenarioLabel = s =>
    `${t(`${T}.scenarioKinds.${s.kind}`)} · ${s.title || t(`${T}.untitledScenario`)}`
  const scenarioName = id => {
    if (!id) return t(`${T}.noScenario`)
    const s = scenarioOf(id)
    return s ? scenarioLabel(s) : t(`${T}.scenarioGone`)
  }
  // The AI systems a scenario is linked to, [] for none.
  const scenarioSystems = id => scenarioOf(id)?.aiSystemIDs || []

  const targetName = target => {
    const id = targetID(target)
    if (target.startsWith(`${MODULE_RESOURCE}/`)) {
      return modules.value.find(m => m.id === id)?.name || t(`${T}.targetGone`)
    }
    if (target.startsWith(`${ENFORCEMENT_RESOURCE}/`)) {
      return enforcements.value.find(e => e.id === id)?.title || t(`${T}.targetGone`)
    }
    return target
  }

  const fieldLabel = st =>
    (fields.value[targetID(st.target)] || []).find(f => f.name === st.field)?.label || st.field

  const stepName = st => {
    const base = eventLabel(st.event, titles.value)
    if (!st.target) return base
    const on = t(`${T}.summary.on`, { event: base, target: targetName(st.target) })
    const conditions = [
      st.field ? t(`${T}.summary.field`, { field: fieldLabel(st) }) : '',
      st.recordID ? t(`${T}.summary.record`, { record: st.recordID }) : '',
    ].filter(Boolean)
    return conditions.length ? `${on} (${conditions.join(', ')})` : on
  }

  const windowLabel = r =>
    t(`${T}.units.${r.windowUnit}`, { count: r.windowN || 0 }, r.windowN || 0)

  const summary = r => {
    const names = r.steps.filter(s => s.event).map(stepName)
    if (!names.length) return t(`${T}.summary.none`)
    const window = windowLabel(r)
    switch (r.pattern) {
      case 'single':
        return t(`${T}.summary.single`, { event: names[0] })
      case 'single-window':
        return t(`${T}.summary.singleWindow`, { event: names[0], window })
      case 'count':
        return t(`${T}.summary.count`, {
          count: r.count || 2,
          events: names.join(t(`${T}.summary.or`)),
          window,
        })
      case 'any-seq':
        return t(`${T}.summary.anySeq`, { events: names.join(' + '), window })
      default:
        return t(`${T}.summary.strictSeq`, { events: names.join(' → '), window })
    }
  }

  const goneLine = r => {
    const steps = goneSteps(r, held.value)
    return t(`${T}.goneSteps`, { steps: steps.join(', ') }, steps.length)
  }

  const firesLine = r =>
    r.fires ? t(`${T}.fires`, { count: r.fires }, r.fires) : t(`${T}.notFired`)

  const updatedLine = r => {
    const owner = personName(r.ownerID, id => members.value.find(m => m.id === id))
    const when = relativeTime(r.updatedAt || r.createdAt, locale.value)
    return owner ? t(`${T}.ownerUpdated`, { owner, when }) : t(`${T}.updated`, { when })
  }

  // The list's search and filter, kept while a rule is open.
  const query = ref('')
  const filter = ref({ aiSystemID: '', riskScenarioID: '', pattern: '' })

  // A scenario of another AI system drops out of the filter with the system.
  watch(
    () => filter.value.aiSystemID,
    id => {
      const sc = filter.value.riskScenarioID
      if (id && sc && !scenarioSystems(sc).includes(id))
        filter.value = { ...filter.value, riskScenarioID: '' }
    },
  )

  // The event a new rule started from the Event log reference watches.
  const startEvent = ref(null)

  // A copy of a rule as a new draft, opened at once.
  async function duplicate(r) {
    if (!r) return
    try {
      const saved = await records.save(
        duplicateOf(r, t(`${T}.copyName`, { name: r.name || t(`${T}.untitled`) })),
      )
      open(saved.id)
    } catch (err) {
      $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err)
    }
  }

  const { confirmDelete } = useConfirmDelete()

  // Deletes a rule once confirmed; `onDeleted` runs after.
  const remove = (r, onDeleted = () => {}) =>
    confirmDelete({
      header: t(`${T}.deleteHeader`),
      message: t(`${T}.deleteConfirm`, { name: r.name || t(`${T}.untitled`) }),
      onConfirm: async () => {
        try {
          await records.destroy(r.id)
          onDeleted()
        } catch (err) {
          $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
        }
      },
    })

  const register = {
    project,
    projectID,
    members,
    editable,
    readOnly,
    records,
    items,
    loading,
    failed,
    pending,
    catalogue,
    scenarios,
    systems,
    enforcements,
    modules,
    fields,
    held,
    titles,
    openId,
    open,
    replace,
    close,
    query,
    filter,
    startEvent,
    duplicate,
    remove,
    scenarioOf,
    scenarioLabel,
    scenarioName,
    scenarioSystems,
    targetName,
    fieldLabel,
    summary,
    goneLine,
    firesLine,
    updatedLine,
  }
  provide(RULE_REGISTER, register)
  return register
}
