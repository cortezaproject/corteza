<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="publish-page">
    <SectionLead :text="lead">
      <Button
        :label="$t(`${P}.changelog`)"
        icon="pi pi-history"
        size="small"
        severity="secondary"
        outlined
        data-test-id="publish-changelog"
        as="router-link"
        :to="changelogRoute"
      />
    </SectionLead>

    <CEmptyState v-if="!isDraft && !published" data-test-id="publish-not-draft">
      {{ $t(`${P}.notDraft`) }}
    </CEmptyState>

    <CLoadingState v-else-if="loading" />

    <CEmptyState v-else-if="failed" data-test-id="publish-failed">
      {{ $t(`${P}.loadFailed`) }}
    </CEmptyState>

    <CPanel v-else-if="published" data-test-id="publish-receipt">
      <div class="flex flex-col items-center gap-3 text-center py-2">
        <span class="w-12 h-12 rounded-full grid place-items-center text-xl" :class="LIVE">
          <i class="pi pi-check" />
        </span>
        <span class="text-lg font-semibold text-color">
          {{ $t(`${P}.receipt.title`, { version: versionLabel }) }}
        </span>
        <span class="text-sm text-muted-color">{{ receiptText }}</span>
        <Button
          :label="$t(`${P}.receipt.open`)"
          icon="pi pi-arrow-right"
          icon-pos="right"
          size="small"
          data-test-id="publish-open-live"
          as="router-link"
          :to="liveRoute"
        />
      </div>
    </CPanel>

    <template v-else>
      <div class="flex flex-col gap-4" data-test-id="publish-steps">
        <div
          v-for="step in steps"
          :key="step.key"
          class="bg-surface rounded-xl border shadow-sm"
          :class="openStep === step.key ? 'border-primary' : 'border-surface'"
          :data-test-id="`publish-step-${step.key}`"
          :data-state="step.done ? 'done' : step.care ? 'care' : 'open'"
        >
          <button
            type="button"
            class="w-full flex items-center gap-3 p-4 text-start"
            :aria-expanded="openStep === step.key ? 'true' : 'false'"
            :data-test-id="`publish-step-${step.key}-toggle`"
            @click="openStep = openStep === step.key ? '' : step.key"
          >
            <CStepNumber
              :n="step.n"
              :state="
                step.done ? 'done' : step.care ? 'care' : openStep === step.key ? 'current' : 'todo'
              "
            />
            <span class="flex-1 min-w-0 flex flex-col">
              <span class="text-base font-semibold text-color">{{ step.title }}</span>
              <span class="text-sm text-muted-color">{{ step.sub }}</span>
            </span>
            <StatusPill :tone="step.tone">
              {{ step.badge }}
            </StatusPill>
            <i
              :class="openStep === step.key ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
              class="text-muted-color"
            />
          </button>

          <div v-if="openStep === step.key" class="px-4 pb-4 flex flex-col gap-3">
            <!-- 1 · What changes -->
            <template v-if="step.key === 'changes'">
              <p v-if="first" class="text-sm text-color">{{ $t(`${P}.changes.first`) }}</p>
              <CEmptyState v-else-if="!plan.changes?.length" bare size="sm">
                {{ $t(`${P}.changes.none`) }}
              </CEmptyState>
              <div
                v-for="g in groups"
                :key="g.key"
                class="flex flex-col gap-1.5"
                :data-test-id="`publish-group-${g.key}`"
              >
                <span class="flex items-center gap-2 text-sm font-semibold text-color">
                  <i :class="sectionIcon(g)" class="text-muted-color" />
                  {{ groupTitle(g) }}
                </span>
                <div
                  v-for="c in g.changes"
                  :key="`${c.op}-${c.kind}-${c.module || ''}-${c.name}`"
                  class="flex items-center gap-2 flex-wrap ps-6 text-sm"
                  :data-test-id="`publish-change-${c.kind}-${c.name}`"
                >
                  <i :class="[OP_ICON[c.op], OP_TONE[c.op]]" class="text-xs" />
                  <CTypeChip>{{ $t(`${P}.kinds.${c.kind}`, c.kind) }}</CTypeChip>
                  <span class="text-color">{{ changeName(c) }}</span>
                  <span v-if="c.detail" class="text-xs text-muted-color">{{ c.detail }}</span>
                  <StatusPill
                    v-if="c.risk === 'dangerous'"
                    tone="blocked"
                    icon="pi pi-exclamation-triangle"
                  >
                    {{ careLabel(c) }}
                  </StatusPill>
                </div>
              </div>
              <p
                v-if="!first && otherChanges"
                class="flex items-center gap-2 flex-wrap text-sm text-muted-color"
                data-test-id="publish-other-changes"
              >
                {{ otherChangesText }}
                <Button
                  :label="$t(`${P}.changes.openLog`)"
                  icon="pi pi-history"
                  size="small"
                  severity="secondary"
                  variant="text"
                  as="router-link"
                  :to="changelogRoute"
                />
              </p>
            </template>

            <!-- 2 · Bring the data across -->
            <template v-else-if="step.key === 'data'">
              <p v-if="first" class="text-sm text-color">{{ $t(`${P}.data.first`) }}</p>
              <template v-else>
                <div
                  v-for="c in lost"
                  :key="decisionKey(c)"
                  class="flex items-center gap-3 flex-wrap p-3 rounded-lg ring-1 ring-inset ring-surface"
                  :data-test-id="`publish-decision-${decisionKey(c)}`"
                >
                  <i class="pi pi-exclamation-triangle" :class="WARN" />
                  <span class="flex-1 min-w-48 text-sm text-color">
                    {{ lostText(c) }}
                  </span>
                  <CInputSelect
                    :model-value="decisions[decisionKey(c)] || null"
                    :options="decisionOptions(c)"
                    option-label="label"
                    option-value="value"
                    :placeholder="$t(`${P}.data.choose`)"
                    size="small"
                    class="min-w-64"
                    data-test-id="publish-decision-select"
                    @update:model-value="decide(c, $event)"
                  />
                </div>
                <p class="text-sm text-muted-color" data-test-id="publish-automatic">
                  {{ automaticText }}
                </p>
                <ul v-if="automatic.length" class="flex flex-col gap-1 ps-1">
                  <li
                    v-for="d in automatic"
                    :key="`${d.module}.${d.field}`"
                    class="flex items-center gap-2 text-xs text-muted-color"
                  >
                    <i :class="AUTO_ICON[d.op]" class="text-xs" />
                    {{
                      $t(`${P}.data.auto.${d.op}`, {
                        module: d.module,
                        field: d.field,
                        source: d.source,
                      })
                    }}
                  </li>
                </ul>
              </template>
            </template>

            <!-- 3 · Get it approved -->
            <template v-else-if="step.key === 'approval'">
              <p
                v-if="gatesHidden"
                class="flex items-center gap-2 text-sm text-muted-color"
                data-test-id="publish-gates-restricted"
              >
                <i class="pi pi-lock" aria-hidden="true" />
                {{ $t(`${P}.approval.restricted`) }}
              </p>
              <component
                :is="readsGates ? 'router-link' : 'div'"
                v-for="g in gates"
                :key="g.key"
                :to="readsGates ? gateRoute(g.key) : undefined"
                class="flex items-center gap-3 text-sm py-1.5 px-2 -mx-2 rounded-lg"
                :class="readsGates && 'hover:bg-emphasis'"
                :data-test-id="`publish-gate-${g.key}`"
                :data-state="g.state"
              >
                <i :class="stageByKey(g.key)?.icon" class="text-muted-color" />
                <span class="flex-1 text-color">{{ gateName(g.key) }}</span>
                <StatusPill :tone="GATE_STATE_TONE[g.state]" :icon="GATE_STATE_ICON[g.state]">
                  {{ $t(`${G}.states.${g.state}`) }}
                </StatusPill>
                <i v-if="readsGates" class="pi pi-chevron-right text-xs text-muted-color" />
              </component>
              <div class="flex items-center gap-3 flex-wrap">
                <Button
                  v-if="toRequest.length"
                  :label="
                    $t(`${P}.approval.request`, { count: toRequest.length }, toRequest.length)
                  "
                  icon="pi pi-send"
                  size="small"
                  data-test-id="publish-request-all"
                  @click="requestOpen = true"
                />
                <Button
                  :label="$t(`${P}.approval.inbox`)"
                  icon="pi pi-arrow-right"
                  icon-pos="right"
                  size="small"
                  severity="secondary"
                  variant="text"
                  as="router-link"
                  :to="inboxRoute"
                />
              </div>
            </template>

            <!-- 4 · Go live -->
            <template v-else>
              <ul class="flex flex-col gap-1.5 text-sm text-color list-disc ps-5">
                <li v-for="(line, i) in goLiveLines" :key="i">{{ line }}</li>
              </ul>
              <ul
                v-if="blockers.length"
                class="flex flex-col gap-1 text-sm"
                :class="WARN"
                data-test-id="publish-blocked"
              >
                <li v-for="b in blockers" :key="b" class="flex items-start gap-2">
                  <i class="pi pi-lock text-xs mt-1" aria-hidden="true" />
                  <span>{{ b }}</span>
                </li>
              </ul>
              <div>
                <Button
                  :label="$t(`${P}.goLive.publish`, { version: versionLabel })"
                  icon="pi pi-cloud-upload"
                  :disabled="blockers.length > 0"
                  :loading="publishing"
                  data-test-id="publish-go-live"
                  @click="goLive"
                />
              </div>
            </template>
          </div>
        </div>
      </div>
    </template>

    <GateNoteDialog
      v-model:visible="requestOpen"
      :title="$t(`${P}.approval.dialogTitle`)"
      :lead="
        $t(`${P}.approval.dialogLead`, { gates: toRequest.map(g => gateName(g.key)).join(', ') })
      "
      :note-label="$t(`${G}.dialog.raise.note`)"
      :confirm-label="$t(`${P}.approval.request`, { count: toRequest.length }, toRequest.length)"
      icon="pi pi-send"
      change-type="normal"
      :busy="requesting"
      @confirm="requestAll"
    />
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import { useSectionRead } from '../../composables/useAreaCapability'
import { REGISTER_SECTIONS } from '../../config/projectRoles'
import { GATE_STATE_ICON, GATE_STATE_TONE, gateRoute as gateRouteOf } from '../../config/gates'
import {
  allDecided,
  automaticDecisions,
  changeSummary,
  decisionKey,
  groupChanges,
  lostData,
  mappingsFor,
  needsCare,
  newFieldsOf,
  otherConfigChanges,
  waitingOn,
} from '../../config/publish'
import { stageByKey } from '../../config/stages'
import { readableError } from '../../companion/shell'
import { useConsoleStore, versionLabel as labelOf } from '../../stores/console'
import GateNoteDialog from '../gates/GateNoteDialog.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'

// Publish: a draft going live in four steps — what changes against the live
// version, what happens to its data (only data whose destination is gone
// asks a decision), every approval gate signed, and going live. A first
// version has nothing to compare or carry over.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

defineOptions({ inheritAttrs: false })

const P = 'project.console.publishFlow'
const LOG_PAGE = 50
const G = 'project.console.gates'

const OP_ICON = { added: 'pi pi-plus', removed: 'pi pi-minus', changed: 'pi pi-sync' }
const OP_TONE = { added: hue('green').text, removed: hue('red').text, changed: hue('amber').text }
const AUTO_ICON = { copy: 'pi pi-copy', cast: 'pi pi-sync', default: 'pi pi-circle' }
const LIVE = [hue('teal').bg, hue('teal').text].join(' ')
const WARN = hue('red').text

const { CEmptyState, CInputSelect, CLoadingState, CPanel, CStepNumber, CTypeChip } = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { stageName, sectionName, gateName } = useRoleText()

const loading = ref(true)
const failed = ref(false)
const plan = ref({ changes: [], suggestedMappings: [] })
const decisions = reactive({})
const openStep = ref('')
const published = ref(null)
const publishing = ref(false)
const requestOpen = ref(false)
const requesting = ref(false)

const isDraft = computed(() => props.project.status === 'draft')
const first = computed(() => !Number(props.project.parentRevisionID))
const versionLabel = computed(() => labelOf(props.project))

const versions = computed(() => store.versionsFor(props.project))
const liveVersion = computed(() => versions.value.find(v => v.state === 'active') || null)

const gateView = computed(() => store.gatesFor(props.project))
// The gates are refused to a viewer whose roles read no gated stage and
// neither read Setup › Approval gates nor raise or sign one; the step says so
// in their place.
const readsGates = useSectionRead(() => props.project, REGISTER_SECTIONS.gates)
const gatesHidden = ref(false)
const gates = computed(() => gateView.value?.gates || [])
const toRequest = computed(() => gates.value.filter(g => !['signed', 'awaiting'].includes(g.state)))

// Configuration changes the change log holds beyond the data structure the
// plan compares: policies, gates, roles, pages and the rest. Read from the
// log's first page, so a full page reads as "at least".
const log = ref([])

const load = async () => {
  if (!isDraft.value) return (loading.value = false)
  try {
    const [p] = await Promise.all([
      store.loadPlan(props.project),
      store.loadGates(props.project).catch(async err => {
        if (!store.rolesFor(props.project).length) {
          await store.loadRoles(props.project).catch(() => {})
        }
        if (readsGates.value) throw err
        gatesHidden.value = true
      }),
      store
        .loadChangelog(props.project)
        .then(set => (log.value = set))
        .catch(() => {}),
    ])
    plan.value = p || { changes: [], suggestedMappings: [] }
  } catch {
    failed.value = true
  } finally {
    loading.value = false
    openStep.value = steps.value.find(s => !s.done)?.key || 'live'
  }
}

onMounted(load)

const groups = computed(() => groupChanges(plan.value.changes))
const lost = computed(() => lostData(plan.value.changes))
const automatic = computed(() => automaticDecisions(plan.value))
const decided = computed(() => allDecided(plan.value, decisions))

const decide = (c, value) => {
  decisions[decisionKey(c)] = value
}

const decisionOptions = c => [
  ...(c.kind === 'field'
    ? newFieldsOf(plan.value, c.module).map(f => ({
        value: f,
        label: t(`${P}.data.carry`, { field: f }),
      }))
    : []),
  { value: 'drop', label: t(`${P}.data.drop`) },
]

const lostText = c =>
  c.kind === 'field'
    ? t(
        `${P}.data.lostField`,
        { module: c.module, field: c.name, records: c.records || 0 },
        c.records || 0,
      )
    : t(`${P}.data.lostModule`, { module: c.name, records: c.records || 0 }, c.records || 0)

const automaticText = computed(() => {
  if (!automatic.value.length) return t(`${P}.data.nothing`)
  const parts = ['copy', 'cast', 'default']
    .map(op => [op, automatic.value.filter(d => d.op === op).length])
    .filter(([, n]) => n)
    .map(([op, n]) => t(`${P}.data.automaticParts.${op}`, { count: n }, n))
  return t(`${P}.data.automatic`, { parts: parts.join(', ') })
})

const otherChanges = computed(() => otherConfigChanges(log.value).length)

const otherChangesText = computed(() =>
  t(
    `${P}.changes.${log.value.length >= LOG_PAGE ? 'otherAtLeast' : 'other'}`,
    { count: otherChanges.value },
    otherChanges.value,
  ),
)

const sectionIcon = g =>
  stageByKey(g.stage)?.sections.find(s => s.key === g.section)?.icon || stageByKey(g.stage)?.icon

const groupTitle = g =>
  g.section ? `${stageName(g.stage)} › ${sectionName(g.section)}` : stageName(g.stage)

const changeName = c => (c.kind === 'field' ? `${c.module} › ${c.name}` : c.name)

const careLabel = c =>
  c.records
    ? t(`${P}.changes.careRecords`, { count: c.records }, c.records)
    : t(`${P}.changes.care`)

// What the draft changes against the live version, with the configuration
// changes the change log holds beyond the plan.
const summary = computed(() =>
  changeSummary(plan.value, log.value, { first: first.value, page: LOG_PAGE }),
)

// What going live waits on; see waitingOn.
const waiting = computed(() =>
  waitingOn({
    canPublish: !!props.project.canPublishProject,
    decided: decided.value,
    ready: !!gateView.value?.ready,
    gates: gates.value,
    gatesHidden: gatesHidden.value,
  }),
)

const countLabel = ({ count, atLeast }) =>
  atLeast ? t(`${P}.changes.badgeAtLeast`, { count }) : t(`${P}.changes.badge`, { count }, count)

const steps = computed(() => {
  const changes = plan.value.changes || []
  const care = needsCare(changes).length
  const signed = gates.value.filter(g => g.state === 'signed').length
  const ready = !!gateView.value?.ready
  const { count, atLeast } = summary.value
  const asked = !first.value && lost.value.length > 0
  return [
    {
      key: 'changes',
      n: 1,
      title: t(`${P}.changes.title`),
      sub: first.value
        ? t(`${P}.changes.firstSub`)
        : t(`${P}.changes.sub`, { count: atLeast ? `${count}+` : count, care }, count),
      badge: first.value ? t(`${P}.changes.badgeFirst`) : countLabel(summary.value),
      tone: care ? 'governance' : 'neutral',
      done: !care,
      care: !!care,
    },
    {
      key: 'data',
      n: 2,
      title: t(`${P}.data.title`),
      sub: asked ? t(`${P}.data.sub`) : t(`${P}.data.subNone`),
      badge: !asked
        ? t(`${P}.data.nothingToDecide`)
        : decided.value
          ? t(`${P}.data.decided`)
          : t(`${P}.data.needed`),
      tone: !asked ? 'neutral' : decided.value ? 'live' : 'blocked',
      done: decided.value,
      blocking: !decided.value,
    },
    {
      key: 'approval',
      n: 3,
      title: t(`${P}.approval.title`),
      sub: t(`${P}.approval.sub`),
      badge: gatesHidden.value
        ? t('project.console.restricted.inline')
        : t(`${P}.approval.badge`, { n: signed, of: gates.value.length }),
      tone: ready ? 'live' : 'blocked',
      done: ready,
      blocking: !ready,
    },
    {
      key: 'live',
      n: 4,
      title: t(`${P}.goLive.title`),
      sub: t(`${P}.goLive.sub`),
      badge: waiting.value.reason
        ? t(
            `${P}.goLive.waiting.${waiting.value.reason}`,
            { count: waiting.value.count },
            waiting.value.count,
          )
        : t(`${P}.goLive.ready`),
      tone: 'neutral',
      done: false,
    },
  ]
})

// Everything standing between the draft and going live, each on its own.
const blockers = computed(() =>
  [
    !props.project.canPublishProject && t(`${P}.goLive.noRight`),
    !decided.value && t(`${P}.goLive.needData`),
    !gateView.value?.ready && t(`${P}.goLive.needGates`),
  ].filter(Boolean),
)

const lead = computed(() =>
  first.value
    ? t(`${P}.leadFirst`, { version: versionLabel.value })
    : t(`${P}.lead`, { version: versionLabel.value, live: liveVersion.value?.label || '' }),
)

const goLiveLines = computed(() => [
  first.value
    ? t(`${P}.goLive.firstLive`, { version: versionLabel.value })
    : t(`${P}.goLive.replaces`, {
        version: versionLabel.value,
        live: liveVersion.value?.label || '',
      }),
  ...(first.value ? [] : [t(`${P}.goLive.data`)]),
  t(`${P}.goLive.readOnly`),
])

const requestAll = async (note, changeType) => {
  requesting.value = true
  try {
    for (const g of toRequest.value) await store.raiseGate(props.project, g.key, note, changeType)
    requestOpen.value = false
  } catch (err) {
    $toast?.toastErrorHandler(readableError(err) || t(`${G}.actionFailed`))(err)
  } finally {
    requesting.value = false
  }
}

// The version that was live before this one, kept for the receipt.
const replaced = ref('')

const goLive = async () => {
  publishing.value = true
  replaced.value = liveVersion.value?.label || ''
  try {
    published.value = await store.publish(props.project, {
      mappings: mappingsFor(plan.value, decisions),
    })
  } catch (err) {
    $toast?.toastErrorHandler(readableError(err) || t(`${P}.failed`))(err)
  } finally {
    publishing.value = false
  }
}

const receiptText = computed(() =>
  first.value ? t(`${P}.receipt.first`) : t(`${P}.receipt.replaced`, { live: replaced.value }),
)

const liveRoute = computed(() => ({
  name: 'desk',
  query: { project: String(props.project.rootProjectID || props.project.projectID) },
}))

const changelogRoute = computed(() => ({
  name: 'project.stage',
  params: { projectId: String(props.project.projectID), stage: 'changelog' },
}))

// Where the gate keyed `key` is signed: its stage's Sign-off, or its section.
const gateRoute = key => gateRouteOf(props.project.projectID, key)

const inboxRoute = computed(() => ({
  name: 'desk',
  params: { section: 'approvals' },
  query: {
    project: String(props.project.rootProjectID || props.project.projectID),
    version: String(props.project.projectID),
  },
}))
</script>
