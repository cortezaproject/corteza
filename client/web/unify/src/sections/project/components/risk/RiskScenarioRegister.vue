<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="risk-register">
    <div class="grid gap-3 md:grid-cols-3">
      <div
        v-for="(part, i) in PARTS"
        :key="part"
        class="rounded-xl bg-emphasis p-3 flex flex-col gap-1"
      >
        <div class="flex items-center gap-2 text-sm font-semibold text-color">
          <span
            class="w-5 h-5 rounded-full grid place-items-center text-xs bg-surface text-muted-color"
          >
            {{ i + 1 }}
          </span>
          {{ $t(`project.console.risk.parts.${part}.title`) }}
        </div>
        <div class="text-xs text-muted-color">
          {{ $t(`project.console.risk.parts.${part}.text`) }}
        </div>
      </div>
    </div>

    <div class="flex items-center gap-2 flex-wrap" data-test-id="framework-tabs">
      <button
        v-for="f in frameworkTabs"
        :key="f.handle"
        type="button"
        class="inline-flex items-center gap-2 h-9 px-3.5 rounded-full border text-sm transition-colors"
        :class="
          f.handle === frameworkHandle
            ? 'bg-emphasis border-primary text-color font-semibold'
            : 'border-surface text-muted-color hover:text-color'
        "
        :data-test-id="`framework-tab-${f.handle}`"
        @click="selectFramework(f.handle)"
      >
        <i :class="f.builtin ? 'pi pi-shield' : 'pi pi-sitemap'" class="text-xs" />
        {{ f.short || f.name }}
        <span class="text-xs font-semibold rounded-full px-1.5 bg-surface text-muted-color">
          {{ f.count }}
        </span>
      </button>
      <Button
        v-if="editable"
        :label="$t('project.console.risk.framework.new')"
        icon="pi pi-plus"
        size="small"
        severity="secondary"
        variant="outlined"
        rounded
        data-test-id="framework-new"
        @click="editFramework(null)"
      />
    </div>

    <div class="flex items-start gap-3">
      <div class="flex-1 min-w-0">
        <div class="text-base font-semibold text-color">{{ framework.name }}</div>
        <div v-if="framework.subtitle" class="text-sm text-muted-color">
          {{ framework.subtitle }}
        </div>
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

    <div class="flex items-center gap-3 flex-wrap">
      <FilterChips v-model="kind" :options="kindOptions" test-id="risk-kind" />
      <SearchField
        v-model="query"
        :placeholder="$t('project.console.risk.search')"
        test-id="risk-search"
      />
      <span class="flex-1" />
      <template v-if="editable">
        <Button
          :label="$t('project.console.risk.addHarm')"
          icon="pi pi-plus"
          size="small"
          severity="danger"
          variant="outlined"
          data-test-id="risk-add-harm"
          @click="addScenario('harm')"
        />
        <Button
          :label="$t('project.console.risk.addBenefit')"
          icon="pi pi-plus"
          size="small"
          severity="success"
          variant="outlined"
          data-test-id="risk-add-benefit"
          @click="addScenario('benefit')"
        />
      </template>
    </div>

    <div class="flex items-center gap-3 flex-wrap">
      <FilterChips
        v-model="severities"
        :options="severityOptions"
        multiple
        test-id="risk-severity"
      />
      <Button
        v-if="query || severities.length || kind"
        :label="$t('project.console.register.clear')"
        size="small"
        severity="secondary"
        variant="text"
        @click="clearFilters"
      />
      <span class="flex-1" />
      <span class="text-xs text-muted-color">
        {{
          $t('project.console.register.shown', { shown: shown.length, total: inFramework.length })
        }}
      </span>
    </div>

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="n in 3" :key="n" class="h-36 rounded-xl bg-emphasis animate-pulse" />
    </div>

    <CEmptyState v-else-if="!shown.length" data-test-id="risk-empty">
      {{
        inFramework.length ? $t('project.console.register.none') : $t('project.console.risk.empty')
      }}
    </CEmptyState>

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
            class="w-9 h-9 rounded-lg grid place-items-center shrink-0"
            :class="kindTile(s.kind)"
          >
            <i
              :class="s.kind === 'benefit' ? 'pi pi-arrow-up-right' : 'pi pi-exclamation-triangle'"
            />
          </span>
          <div class="flex-1 min-w-0">
            <div class="text-base font-semibold leading-tight text-color line-clamp-2">
              {{ s.title || $t('project.console.risk.untitled') }}
            </div>
            <div class="text-xs text-muted-color mt-0.5" data-test-id="risk-card-kind">
              {{ $t(`project.console.risk.kinds.${s.kind}`) }}
            </div>
          </div>
          <StatusPill v-if="s.severity" :tone="SEVERITY_TONE[s.kind][s.severity]">
            {{ severityLabel(s.kind, s.severity) }}
          </StatusPill>
        </div>
        <p class="text-sm text-muted-color leading-relaxed line-clamp-3">
          {{ s.description || $t('project.console.risk.noDescription') }}
        </p>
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

  <div v-else-if="draft" class="flex flex-col" data-test-id="risk-record">
    <RecordHeader
      :title="draft.title || $t('project.console.risk.untitled')"
      :subtitle="`${$t(`project.console.risk.kinds.${draft.kind}`)} · ${framework.name}`"
      :back-label="$t('project.console.risk.back')"
      :delete-label="$t('project.console.risk.delete')"
      :editable="editable"
      :deletable="!!draft.id"
      :dirty="dirty"
      :valid="!!draft.title.trim()"
      :saving="saving"
      @back="close"
      @save="save"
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
              @click="draft.severity = draft.severity === sev ? '' : sev"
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
import { useRecords } from '../../composables/useRecords'
import { hue } from '../../config/palette'
import {
  blankScenario,
  frameworkFromApi,
  frameworkOptions,
  frameworkPayload,
  RIGHTS,
  scenarioFromApi,
  scenarioPayload,
  SEVERITIES,
  SEVERITY_TONE,
  withSelected,
} from '../../config/riskFrameworks'
import FilterChips from '../shared/FilterChips.vue'
import FormField from '../shared/FormField.vue'
import PartHeading from '../shared/PartHeading.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import SearchField from '../shared/SearchField.vue'
import StatusPill from '../StatusPill.vue'
import OptionPicker from './OptionPicker.vue'
import RiskFrameworkDialog from './RiskFrameworkDialog.vue'

// Risk Scenarios: the project's one register of harm and benefit scenarios,
// shown under Policies and Risk and again under Govern. Scenarios are
// grouped by the framework they are written against — the built-in
// Fundamental Rights one or a custom framework of the project — and a
// scenario picks its triggers, parties, groups, values and vectors from that
// framework's options.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
})

const { CEmptyState } = components
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open } = useOpenRecord()

const PARTS = ['drafted', 'reevaluated', 'shared']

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
  kind.value = ''
  severities.value = []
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

const kind = ref('')
const severities = ref([])
const query = ref('')

const clearFilters = () => {
  kind.value = ''
  severities.value = []
  query.value = ''
}

const inFramework = computed(() =>
  scenarios.items.value.filter(s => s.framework === frameworkHandle.value),
)

const matches = (s, { skipKind = false, skipSeverity = false } = {}) => {
  if (!skipKind && kind.value && s.kind !== kind.value) return false
  if (!skipSeverity && severities.value.length && !severities.value.includes(s.severity))
    return false
  const q = query.value.trim().toLowerCase()
  return !q || `${s.title} ${s.description}`.toLowerCase().includes(q)
}

const shown = computed(() =>
  inFramework.value
    .filter(s => matches(s))
    .sort((a, b) => SEVERITIES.indexOf(b.severity) - SEVERITIES.indexOf(a.severity)),
)

const kindOptions = computed(() => {
  const base = inFramework.value.filter(s => matches(s, { skipKind: true }))
  return [
    { key: '', label: t('project.console.register.all'), count: base.length },
    ...['harm', 'benefit'].map(key => ({
      key,
      label: t(`project.console.risk.kinds.${key}`),
      count: base.filter(s => s.kind === key).length,
    })),
  ]
})

const severityOptions = computed(() =>
  SEVERITIES.map(key => ({
    key,
    label: kind.value === 'benefit' ? severityLabel('benefit', key) : severityLabel('harm', key),
  })),
)

const severityLabel = (k, sev) => t(`project.console.risk.severity.${k}.${sev}.label`)

const kindTile = k => {
  const h = hue(k === 'benefit' ? 'green' : 'red')
  return `${h.bg} ${h.text}`
}

const close = () => {
  const { record: _r, kind: _k, ...rest } = route.query
  router.push({ query: rest })
}

const addScenario = k => {
  router.push({ query: { ...route.query, record: 'new', kind: k } })
}

// --- record -------------------------------------------------------------------

const draft = ref(null)
const saving = ref(false)
const chapter = ref('')

const original = computed(() =>
  openId.value && openId.value !== 'new' ? scenarios.byId(openId.value) : null,
)

const snapshot = s => s && JSON.stringify(scenarioPayload(s))

const dirty = computed(
  () => !!draft.value && (!draft.value.id || snapshot(draft.value) !== snapshot(original.value)),
)

const clone = v => JSON.parse(JSON.stringify(v))

watch(
  [openId, () => scenarios.loaded.value],
  () => {
    chapter.value = ''
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = blankScenario(
          String(route.query.framework || RIGHTS),
          route.query.kind === 'benefit' ? 'benefit' : 'harm',
        )
      }
      return
    }
    draft.value = original.value ? clone(original.value) : null
  },
  { immediate: true },
)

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

const save = async () => {
  if (!draft.value || saving.value) return
  saving.value = true
  try {
    const saved = await scenarios.save(draft.value)
    draft.value = clone(saved)
    if (openId.value === 'new') {
      const { kind: _k, ...query } = route.query
      router.replace({ query: { ...query, record: saved.id } })
    }
    $toast?.toastSuccess(t('project.console.record.saved'))
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.record.saveFailed'))(err)
  } finally {
    saving.value = false
  }
}

const remove = () =>
  confirmDelete({
    message: t('project.console.risk.deleteConfirm', {
      title: draft.value.title || t('project.console.risk.untitled'),
    }),
    onConfirm: async () => {
      try {
        await scenarios.destroy(draft.value.id)
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.record.deleteFailed'))(err)
      }
    },
  })
</script>
