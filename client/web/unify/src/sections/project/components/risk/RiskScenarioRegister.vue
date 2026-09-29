<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="risk-register">
    <ExplainerSteps v-if="inContext" :parts="explainer" test-id="risk-explainer" />

    <div class="flex items-center gap-2 flex-wrap" data-test-id="framework-tabs">
      <button
        v-for="f in frameworkTabs"
        :key="f.handle"
        type="button"
        class="inline-flex items-center gap-2 h-9 px-3.5 rounded-full border text-sm font-semibold transition-colors"
        :class="
          f.handle === frameworkHandle
            ? 'bg-primary border-transparent text-primary-contrast'
            : 'bg-surface border-surface text-color hover:bg-emphasis'
        "
        :data-test-id="`framework-tab-${f.handle}`"
        @click="selectFramework(f.handle)"
      >
        <span
          v-if="frameworkHue(f)"
          class="w-5 h-5 rounded-full grid place-items-center"
          :class="hue(frameworkHue(f)).solid"
          data-test-id="framework-tab-icon"
        >
          <i :class="frameworkIcon(f)" class="text-xs" />
        </span>
        <i v-else :class="frameworkIcon(f)" class="text-xs" data-test-id="framework-tab-icon" />
        {{ f.short || f.name }}
        <span
          class="text-xs font-semibold rounded-full px-1.5"
          :class="
            f.handle === frameworkHandle ? 'bg-surface text-color' : 'bg-emphasis text-muted-color'
          "
        >
          {{ f.count }}
        </span>
      </button>
      <button
        v-if="editable"
        type="button"
        class="inline-flex items-center gap-2 h-9 px-3.5 rounded-full border border-dashed border-surface text-sm font-semibold text-muted-color hover:text-color hover:bg-emphasis transition-colors"
        data-test-id="framework-new"
        @click="editFramework(null)"
      >
        <i class="pi pi-plus text-xs" />
        {{ $t('project.console.risk.framework.new') }}
      </button>
    </div>

    <div class="flex items-center gap-3 pb-4 border-b border-surface">
      <div class="flex-1 min-w-0 text-sm text-muted-color" data-test-id="framework-subtitle">
        {{ framework.subtitle || framework.name }}
      </div>
      <Button
        v-if="!framework.builtin && framework.id"
        :label="
          editable
            ? $t('project.console.risk.framework.edit')
            : $t('project.console.risk.framework.view')
        "
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="outlined"
        data-test-id="framework-edit"
        @click="editFramework(framework)"
      />
    </div>

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t('project.console.risk.search')"
      :shown="$t('project.console.risk.shown', { shown: shown.length, total: inFramework.length })"
      test-id="risk"
    >
      <template v-if="editable" #actions>
        <Button
          size="small"
          aria-haspopup="true"
          aria-controls="risk-add-menu"
          data-test-id="risk-add"
          @click="addMenu.toggle($event)"
        >
          <i class="pi pi-plus" />
          <span>{{ $t('project.console.risk.addScenario') }}</span>
          <i class="pi pi-chevron-down text-xs" />
        </Button>
        <Menu id="risk-add-menu" ref="addMenu" :model="addItems" popup>
          <template #item="{ item, props: itemProps }">
            <a
              v-bind="itemProps.action"
              class="flex items-center gap-2"
              :data-test-id="`risk-add-${item.kind}`"
            >
              <i :class="item.icon" />
              <span>{{ item.label }}</span>
            </a>
          </template>
        </Menu>
      </template>
    </RegisterToolbar>

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="n in 3" :key="n" class="h-36 rounded-xl bg-emphasis animate-pulse" />
    </div>

    <CEmptyState v-else-if="!shown.length" data-test-id="risk-empty">
      {{
        inFramework.length ? $t('project.console.register.none') : $t('project.console.risk.empty')
      }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :value="shown"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="risk-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.risk.columns.scenario')">
          <template #body="{ data: s }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`risk-row-${s.id}`">
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="hue(scenarioKindHue(s.kind)).solid"
              >
                <i :class="scenarioKindIcon(s.kind)" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color">
                  {{ s.title || $t('project.console.risk.untitled') }}
                </div>
                <div class="text-xs text-muted-color">{{ metaLine(s) }}</div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.risk.columns.kind')">
          <template #body="{ data: s }">
            <StatusPill
              :tone="s.kind === 'benefit' ? 'live' : 'high'"
              :icon="scenarioKindIcon(s.kind)"
            >
              {{ $t(`project.console.risk.kinds.${s.kind}`) }}
            </StatusPill>
          </template>
        </Column>
        <Column :header="$t('project.console.risk.columns.severity')">
          <template #body="{ data: s }">
            <StatusPill v-if="s.severity" :tone="SEVERITY_TONE[s.kind][s.severity]">
              {{ severityLabel(s.kind, s.severity) }}
            </StatusPill>
            <span v-else class="text-sm text-muted-color">—</span>
          </template>
        </Column>
        <Column :header="$t('project.console.risk.columns.description')">
          <template #body="{ data: s }">
            <span class="text-sm text-muted-color line-clamp-2">
              {{ s.description || $t('project.console.risk.noDescription') }}
            </span>
          </template>
        </Column>
      </DataTable>
    </div>

    <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3" data-test-id="risk-grid">
      <button
        v-for="s in shown"
        :key="s.id"
        type="button"
        class="text-left bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 transition-shadow hover:shadow-md"
        :data-test-id="`risk-card-${s.id}`"
        @click="open(s.id)"
      >
        <div class="flex items-start gap-3">
          <span
            class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
            :class="hue(scenarioKindHue(s.kind)).solid"
          >
            <i :class="scenarioKindIcon(s.kind)" />
          </span>
          <div class="flex-1 min-w-0">
            <div class="text-base font-semibold leading-tight text-color line-clamp-2">
              {{ s.title || $t('project.console.risk.untitled') }}
            </div>
            <div class="text-xs text-muted-color mt-0.5" data-test-id="risk-card-meta">
              {{ metaLine(s) }}
            </div>
          </div>
          <StatusPill v-if="s.severity" :tone="SEVERITY_TONE[s.kind][s.severity]">
            {{ severityLabel(s.kind, s.severity) }}
          </StatusPill>
        </div>
        <p class="flex-1 text-sm text-muted-color leading-relaxed line-clamp-5">
          {{ s.description || $t('project.console.risk.noDescription') }}
        </p>
        <div class="flex items-center gap-2 flex-wrap">
          <StatusPill
            :tone="s.kind === 'benefit' ? 'live' : 'high'"
            :icon="scenarioKindIcon(s.kind)"
            data-test-id="risk-card-kind"
          >
            {{ $t(`project.console.risk.kinds.${s.kind}`) }}
          </StatusPill>
        </div>
        <div class="flex items-center gap-2 pt-3 border-t border-surface text-xs text-muted-color">
          <span class="flex-1">{{ $t('project.console.risk.open') }}</span>
          <i class="pi pi-chevron-right text-xs" />
        </div>
      </button>
    </div>

    <RiskFrameworkDialog
      v-model:visible="frameworkDialog.visible"
      :framework="frameworkDialog.framework"
      :editable="editable"
      :saving="frameworkDialog.saving"
      @save="saveFramework"
      @delete="removeFramework"
    />
  </div>

  <div
    v-else-if="draft"
    class="flex flex-col"
    data-test-id="risk-record"
    @focusout="autosave.commit"
  >
    <RecordHeader
      :title="draft.title || $t('project.console.risk.untitled')"
      :subtitle="`${$t(`project.console.risk.kinds.${draft.kind}`)} · ${framework.name}`"
      :back-label="$t('project.console.risk.back')"
      :delete-label="$t('project.console.risk.delete')"
      :editable="editable"
      :deletable="!!draft.id"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @retry="autosave.retry"
      @delete="remove"
    >
      <template #tags>
        <StatusPill v-if="draft.severity" :tone="SEVERITY_TONE[draft.kind][draft.severity]">
          {{ severityLabel(draft.kind, draft.severity) }}
        </StatusPill>
      </template>
    </RecordHeader>

    <div class="flex flex-col gap-4 p-5 max-w-5xl">
      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading
          :n="1"
          :title="sectionTitle('description')"
          :text="sectionText('description')"
        />
        <blockquote
          v-if="framing"
          class="border-l-2 border-primary pl-3 text-sm italic text-muted-color"
          data-test-id="risk-framing"
        >
          {{ framing }}
        </blockquote>
        <FormField id="risk-title" :label="$t('project.console.risk.fields.title')">
          <InputText
            id="risk-title"
            v-model="draft.title"
            :disabled="!editable"
            data-test-id="risk-title"
          />
        </FormField>
        <FormField id="risk-description" :label="$t('project.console.risk.fields.description')">
          <Textarea
            id="risk-description"
            v-model="draft.description"
            rows="3"
            auto-resize
            :disabled="!editable"
            data-test-id="risk-description"
          />
        </FormField>
        <FormField :label="$t(`project.console.risk.fields.severity.${draft.kind}`)">
          <div class="grid gap-2 md:grid-cols-4" data-test-id="risk-severity-pick">
            <button
              v-for="sev in SEVERITIES"
              :key="sev"
              type="button"
              :disabled="!editable"
              class="text-left border rounded-lg p-3 flex flex-col gap-0.5 transition-colors disabled:cursor-default"
              :class="
                draft.severity === sev
                  ? 'border-primary bg-emphasis'
                  : 'border-surface hover:bg-emphasis'
              "
              :aria-pressed="draft.severity === sev"
              :data-test-id="`risk-severity-${sev}`"
              @click="pickSeverity(sev)"
            >
              <span class="text-sm font-semibold text-color">
                {{ severityLabel(draft.kind, sev) }}
              </span>
              <span class="text-xs text-muted-color">
                {{ $t(`project.console.risk.severity.${draft.kind}.${sev}.blurb`) }}
              </span>
            </button>
          </div>
        </FormField>
      </section>

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading :n="2" :title="sectionTitle('trigger')" :text="sectionText('trigger')" />
        <OptionPicker
          v-model="draft.triggerTypes"
          :options="withSelected(options.triggers, draft.triggerTypes)"
          cards
          :disabled="!editable"
          :empty-text="$t('project.console.risk.noOptions')"
          :unknown-hint="$t('project.console.risk.unknownOption')"
          test-id="risk-triggers"
          @update:model-value="autosave.commit"
        />
        <FormField
          id="risk-trigger-desc"
          :label="$t(`project.console.risk.fields.triggerDescription.${draft.kind}`)"
        >
          <Textarea
            id="risk-trigger-desc"
            v-model="draft.triggerDescription"
            rows="2"
            auto-resize
            :disabled="!editable"
            data-test-id="risk-trigger-description"
          />
        </FormField>
      </section>

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading :n="3" :title="sectionTitle('parties')" :text="sectionText('parties')" />
        <FormField :label="$t(`project.console.risk.fields.parties.${draft.kind}`)">
          <OptionPicker
            v-model="draft.impactedParties"
            :options="withSelected(options.parties, draft.impactedParties)"
            :disabled="!editable"
            :empty-text="$t('project.console.risk.noOptions')"
            :unknown-hint="$t('project.console.risk.unknownOption')"
            test-id="risk-parties"
            @update:model-value="autosave.commit"
          />
        </FormField>
        <FormField :label="$t('project.console.risk.fields.groups')">
          <OptionPicker
            v-model="draft.vulnerableGroups"
            :options="withSelected(options.groups, draft.vulnerableGroups)"
            cards
            :disabled="!editable"
            :empty-text="$t('project.console.risk.noOptions')"
            :unknown-hint="$t('project.console.risk.unknownOption')"
            test-id="risk-groups"
            @update:model-value="autosave.commit"
          />
        </FormField>
        <FormField id="risk-groups-notes" :label="$t('project.console.risk.fields.groupsNotes')">
          <Textarea
            id="risk-groups-notes"
            v-model="draft.vulnerableGroupsNotes"
            rows="2"
            auto-resize
            :disabled="!editable"
            data-test-id="risk-groups-notes"
          />
        </FormField>
      </section>

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading
          :n="4"
          :title="sectionTitle('values')"
          :text="sectionText('values')"
          :count="draft.rights.length"
        />
        <FilterChips
          v-if="options.chapters.length > 1"
          v-model="chapter"
          :options="chapterOptions"
          test-id="risk-chapter"
        />
        <OptionPicker
          v-model="draft.rights"
          :options="valueOptions"
          cards
          :disabled="!editable"
          :empty-text="$t('project.console.risk.noOptions')"
          :unknown-hint="$t('project.console.risk.unknownOption')"
          test-id="risk-values"
          @update:model-value="autosave.commit"
        />
      </section>

      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4">
        <PartHeading :n="5" :title="sectionTitle('vectors')" :text="sectionText('vectors')" />
        <OptionPicker
          v-model="draft.harmVectors"
          :options="withSelected(options.vectors, draft.harmVectors)"
          cards
          :disabled="!editable"
          :empty-text="$t('project.console.risk.noOptions')"
          :unknown-hint="$t('project.console.risk.unknownOption')"
          test-id="risk-vectors"
          @update:model-value="autosave.commit"
        />
        <FormField
          id="risk-vectors-desc"
          :label="$t('project.console.risk.fields.vectorsDescription')"
        >
          <Textarea
            id="risk-vectors-desc"
            v-model="draft.harmVectorsDescription"
            rows="2"
            auto-resize
            :disabled="!editable"
            data-test-id="risk-vectors-description"
          />
        </FormField>
      </section>
    </div>
  </div>

  <CEmptyState v-else-if="!loading" data-test-id="record-missing">
    {{ $t('project.console.record.notFound') }}
  </CEmptyState>
</template>

<script setup>
import { components, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { useRecordAutosave } from '../../composables/useRecordAutosave'
import { useRecords } from '../../composables/useRecords'
import { hue } from '../../config/palette'
import {
  blankScenario,
  frameworkFromApi,
  frameworkHue,
  frameworkIcon,
  frameworkOptions,
  frameworkPayload,
  RIGHTS,
  SCENARIO_KINDS,
  scenarioFromApi,
  scenarioKindHue,
  scenarioKindIcon,
  scenarioMatches,
  scenarioPayload,
  SEVERITIES,
  SEVERITY_TONE,
  severityKey,
  withSelected,
} from '../../config/riskFrameworks'
import ExplainerSteps from '../shared/ExplainerSteps.vue'
import FilterChips from '../shared/FilterChips.vue'
import FormField from '../shared/FormField.vue'
import PartHeading from '../shared/PartHeading.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import StatusPill from '../StatusPill.vue'
import OptionPicker from './OptionPicker.vue'
import RiskFrameworkDialog from './RiskFrameworkDialog.vue'

// Risk Scenarios: the project's one register of harm and benefit scenarios,
// shown under Policies and Risk and again under Govern. Scenarios are
// grouped by the framework they are written against — the built-in
// Fundamental Rights one or a custom framework of the project — and a
// scenario picks its triggers, parties, groups, values and vectors from that
// framework's options. Under Policies and Risk an explainer stands in for the
// section's lead.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const { CEmptyState } = components
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open } = useOpenRecord()

const PARTS = ['drafted', 'reevaluated', 'shared']

const inContext = computed(() => route.params.stage === 'context')

const explainer = computed(() =>
  PARTS.map(part => ({
    title: t(`project.console.risk.parts.${part}.title`),
    text: t(`project.console.risk.parts.${part}.text`),
  })),
)

const project = toRef(props, 'project')

const scenarios = useRecords(project, {
  list: 'projectFriaScenarioList',
  create: 'projectFriaScenarioCreate',
  update: 'projectFriaScenarioUpdate',
  remove: 'projectFriaScenarioDelete',
  idKey: 'projectFriaScenarioID',
  fromApi: scenarioFromApi,
  toPayload: scenarioPayload,
})

const frameworks = useRecords(project, {
  list: 'projectRiskFrameworkList',
  create: 'projectRiskFrameworkCreate',
  update: 'projectRiskFrameworkUpdate',
  remove: 'projectRiskFrameworkDelete',
  idKey: 'projectRiskFrameworkID',
  fromApi: frameworkFromApi,
  toPayload: frameworkPayload,
})

const loading = computed(() => scenarios.loading.value || frameworks.loading.value)

onMounted(() =>
  Promise.all([scenarios.load(), frameworks.load()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.record.loadFailed'))(err),
  ),
)

// --- frameworks -----------------------------------------------------------------

const builtin = computed(() => ({
  handle: RIGHTS,
  builtin: true,
  name: t('project.console.risk.rights.name'),
  short: t('project.console.risk.rights.short'),
  subtitle: t('project.console.risk.rights.subtitle'),
}))

const frameworkByHandle = handle =>
  handle === RIGHTS
    ? builtin.value
    : frameworks.items.value.find(f => f.handle === handle) || {
        handle,
        name: handle,
        short: handle,
        subtitle: '',
      }

const frameworkHandle = computed(() =>
  openId.value && draft.value ? draft.value.framework : String(route.query.framework || RIGHTS),
)

const framework = computed(() => frameworkByHandle(frameworkHandle.value))

const frameworkTabs = computed(() =>
  [builtin.value, ...frameworks.items.value].map(f => ({
    ...f,
    count: scenarios.items.value.filter(s => s.framework === f.handle).length,
  })),
)

const selectFramework = handle => {
  const { framework: _f, record: _r, kind: _k, ...rest } = route.query
  router.replace({ query: handle === RIGHTS ? rest : { ...rest, framework: handle } })
  filter.value = { kind: '', severity: [] }
  query.value = ''
}

const frameworkDialog = reactive({ visible: false, framework: null, saving: false })

const editFramework = f => {
  Object.assign(frameworkDialog, { visible: true, framework: f, saving: false })
}

const saveFramework = async f => {
  frameworkDialog.saving = true
  try {
    const saved = await frameworks.save(f)
    frameworkDialog.visible = false
    selectFramework(saved.handle)
    $toast?.toastSuccess(t('project.console.record.saved'))
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.record.saveFailed'))(err)
  } finally {
    frameworkDialog.saving = false
  }
}

const removeFramework = f =>
  confirmDelete({
    message: t('project.console.risk.framework.deleteConfirm', { name: f.name }),
    onConfirm: async () => {
      try {
        await frameworks.destroy(f.id)
        frameworkDialog.visible = false
        selectFramework(RIGHTS)
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.record.deleteFailed'))(err)
      }
    },
  })

// --- list ---------------------------------------------------------------------

const filter = ref({ kind: '', severity: [] })
const query = ref('')

const inFramework = computed(() =>
  scenarios.items.value.filter(s => s.framework === frameworkHandle.value),
)

const shown = computed(() =>
  inFramework.value
    .filter(s => scenarioMatches(s, filter.value, query.value))
    .sort((a, b) => SEVERITIES.indexOf(b.severity) - SEVERITIES.indexOf(a.severity)),
)

const severityLabel = (k, sev) => t(`project.console.risk.severity.${k}.${sev}.label`)

// Kind, counted under the other filters; and the severities this framework's
// scenarios carry, each in its kind's words: harms run Low → Critical,
// benefits Minor → Transformative.
const filters = computed(() => {
  const base = inFramework.value.filter(s =>
    scenarioMatches(s, { ...filter.value, kind: '' }, query.value),
  )
  return [
    {
      key: 'kind',
      label: t('project.console.risk.columns.kind'),
      all: t('project.console.register.all'),
      options: SCENARIO_KINDS.map(value => ({
        value,
        label: t(`project.console.risk.kinds.${value}`),
        icon: scenarioKindIcon(value),
        count: base.filter(s => s.kind === value).length,
      })),
    },
    {
      key: 'severity',
      label: t('project.console.risk.columns.severity'),
      all: t('project.console.register.all'),
      multiple: true,
      options: SCENARIO_KINDS.flatMap(k =>
        SEVERITIES.filter(sev => inFramework.value.some(s => severityKey(s) === `${k}-${sev}`)).map(
          sev => ({ value: `${k}-${sev}`, label: severityLabel(k, sev) }),
        ),
      ),
    },
  ]
})

const metaLine = s =>
  [
    t(
      'project.console.risk.meta.parties',
      { count: s.impactedParties.length },
      s.impactedParties.length,
    ),
    t('project.console.risk.meta.commitments', { count: s.rights.length }, s.rights.length),
    s.vulnerableGroups.length &&
      t(
        'project.console.risk.meta.groups',
        { count: s.vulnerableGroups.length },
        s.vulnerableGroups.length,
      ),
  ]
    .filter(Boolean)
    .join(' · ')

const close = () => {
  const { record: _r, kind: _k, ...rest } = route.query
  router.push({ query: rest })
}

// The two kinds a new scenario can be, each with the icon its card will carry.
const addMenu = ref(null)
const addItems = computed(() =>
  ['harm', 'benefit'].map(kind => ({
    kind,
    label: t(kind === 'harm' ? 'project.console.risk.addHarm' : 'project.console.risk.addBenefit'),
    icon: scenarioKindIcon(kind),
    command: () => addScenario(kind),
  })),
)

const addScenario = k => {
  router.push({ query: { ...route.query, record: 'new', kind: k } })
}

// --- record -------------------------------------------------------------------

const draft = ref(null)
const chapter = ref('')

const original = computed(() =>
  openId.value && openId.value !== 'new' ? scenarios.byId(openId.value) : null,
)

const clone = v => JSON.parse(JSON.stringify(v))

// What a scenario's autosave compares: every written field but the
// stale-data guard, and nothing while it has no title.
const snapshot = s => {
  if (!s.title.trim()) return null
  const { updatedAt: _u, ...fields } = scenarioPayload(s)
  return JSON.stringify(fields)
}

const autosave = useRecordAutosave({
  draft,
  editable: toRef(props, 'editable'),
  snapshot,
  write: scenarios.save,
  meta: ['id', 'updatedAt'],
  onCreated: saved => {
    const { kind: _k, ...query } = route.query
    router.replace({ query: { ...query, record: saved.id } })
  },
  onError: err => $toast?.toastErrorHandler(t('project.console.record.saveFailed'))(err),
})
const { status: saveStatus, savedAt, error: saveError } = autosave

watch(
  [openId, () => scenarios.loaded.value],
  () => {
    if (draft.value && openId.value && draft.value.id === openId.value) return
    chapter.value = ''
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = blankScenario(
          String(route.query.framework || RIGHTS),
          route.query.kind === 'benefit' ? 'benefit' : 'harm',
        )
        autosave.reset()
      }
      return
    }
    draft.value = original.value ? clone(original.value) : null
    autosave.reset()
  },
  { immediate: true },
)

const pickSeverity = sev => {
  draft.value.severity = draft.value.severity === sev ? '' : sev
  autosave.commit()
}

const options = computed(() =>
  frameworkOptions(framework.value.builtin ? null : framework.value, draft.value?.kind, t),
)

const chapterOptions = computed(() => [
  { key: '', label: t('project.console.register.all') },
  ...options.value.chapters,
])

const valueOptions = computed(() =>
  withSelected(options.value.values, draft.value?.rights).filter(
    v => !chapter.value || v.chapter === chapter.value || v.unknown,
  ),
)

const framing = computed(() => {
  const k = draft.value?.kind
  if (framework.value.builtin) return t(`project.console.risk.rights.framing.${k}`)
  return (k === 'benefit' ? framework.value.framingBenefit : framework.value.framingHarm) || ''
})

// Section copy varies by kind; the values section also by framework.
const sectionKey = part => (part === 'values' && !framework.value.builtin ? 'commitments' : part)

const sectionTitle = part =>
  t(`project.console.risk.sections.${sectionKey(part)}.${draft.value.kind}.title`)

const sectionText = part =>
  t(`project.console.risk.sections.${sectionKey(part)}.${draft.value.kind}.text`)

const remove = () =>
  confirmDelete({
    message: t('project.console.risk.deleteConfirm', {
      title: draft.value.title || t('project.console.risk.untitled'),
    }),
    onConfirm: async () => {
      try {
        await scenarios.destroy(draft.value.id)
        autosave.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.record.deleteFailed'))(err)
      }
    },
  })
</script>
