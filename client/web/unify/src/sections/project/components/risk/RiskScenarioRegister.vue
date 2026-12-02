<template>
  <RiskFrameworkPanel
    v-if="frameworkPanel && (frameworkPanel === 'new' || openFramework)"
    :framework="openFramework"
    :editable="editable"
    :write="(f, opts) => frameworks.save(f, opts)"
    :reload="() => frameworks.load()"
    @back="closeFramework"
    @created="openCreatedFramework"
    @delete="removeFramework"
  />
  <PanelMissing
    v-else-if="frameworkPanel"
    :back-label="$t('project.console.risk.framework.back')"
    back-test-id="fw-back"
    @back="closeFramework"
  />

  <div v-else-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="risk-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !scenarios.failed.value"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="risk-counts"
      >
        {{ $t('project.console.risk.count', { count: inFramework.length }, inFramework.length) }}
      </span>
    </SectionLead>
    <ExplainerSteps v-if="inContext" :parts="explainer" test-id="risk-explainer" />

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t('project.console.risk.search')"
      test-id="risk"
    >
      <template #actions>
        <Button
          v-if="editable"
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
        <Menu v-if="editable" id="risk-add-menu" ref="addMenu" :model="addItems" popup>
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
        <Divider v-if="editable" layout="vertical" class="!mx-1 !my-0 h-6 self-center" />
        <div class="flex items-center gap-2 flex-wrap" data-test-id="framework-tabs">
          <button
            v-for="f in frameworkTabs"
            :key="f.handle"
            type="button"
            class="inline-flex items-center gap-2 h-8 px-3 rounded-full border text-sm font-semibold transition-colors"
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
              :class="tile(frameworkHue(f))"
              data-test-id="framework-tab-icon"
            >
              <i :class="frameworkIcon(f)" class="text-xs" />
            </span>
            <i v-else :class="frameworkIcon(f)" class="text-xs" data-test-id="framework-tab-icon" />
            {{ f.short || f.name }}
            <span
              class="text-xs font-semibold rounded-full px-1.5"
              :class="
                f.handle === frameworkHandle
                  ? 'bg-surface text-color'
                  : 'bg-emphasis text-muted-color'
              "
            >
              {{ f.count }}
            </span>
          </button>
          <button
            v-if="editable"
            type="button"
            class="inline-flex items-center gap-2 h-8 px-3 rounded-full border border-dashed border-surface text-sm font-semibold text-muted-color hover:text-color hover:bg-emphasis transition-colors"
            data-test-id="framework-new"
            @click="editFramework(null)"
          >
            <i class="pi pi-plus text-xs" />
            {{ $t('project.console.risk.framework.new') }}
          </button>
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
      </template>
    </RegisterToolbar>

    <CPanel flush v-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="risk-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.risk.columns.scenario')">
          <template #body="{ data: s }">
            <CEntityLabel
              lift
              size="sm"
              :icon="scenarioTile(s).icon"
              :hue="scenarioTile(s).hue"
              :title="s.title || $t('project.console.risk.untitled')"
              :subtitle="metaLine(s)"
              :data-test-id="`risk-row-${s.id}`"
            />
          </template>
        </Column>
        <Column :header="$t('project.console.risk.columns.kind')">
          <template #body="{ data: s }">
            <CTypeChip :icon="scenarioKindIcon(s.kind)" :hue="kindHue(s.kind)">
              {{ $t(`project.console.risk.kinds.${s.kind}`) }}
            </CTypeChip>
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
            <MarkdownText
              v-if="s.description"
              :source="s.description"
              class="text-sm text-muted-color"
            />
            <span v-else class="text-sm text-muted-color">
              {{ $t('project.console.risk.noDescription') }}
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: s }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(s)"
                :label="menuLabel(s)"
                :test-id="`risk-row-menu-${s.id}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="risk-grid"
    >
      <CCard
        v-for="s in paged"
        :key="s.id"
        :items="menuOf(s)"
        :menu-label="menuLabel(s)"
        :menu-test-id="`risk-menu-${s.id}`"
        :title="s.title || $t('project.console.risk.untitled')"
        :icon="scenarioTile(s).icon"
        :hue="scenarioTile(s).hue"
        :meta="updatedLine(s)"
        clickable
        :data-test-id="`risk-card-${s.id}`"
        @click="open(s.id)"
      >
        <template #subtitle>
          <span data-test-id="risk-card-meta">{{ metaLine(s) }}</span>
        </template>
        <MarkdownText v-if="s.description" :source="s.description" />
        <template v-else>{{ $t('project.console.risk.noDescription') }}</template>
        <template #chips>
          <CTypeChip
            :icon="scenarioKindIcon(s.kind)"
            :hue="kindHue(s.kind)"
            data-test-id="risk-card-kind"
          >
            {{ $t(`project.console.risk.kinds.${s.kind}`) }}
          </CTypeChip>
          <StatusPill
            v-if="s.severity"
            :tone="SEVERITY_TONE[s.kind][s.severity]"
            data-test-id="risk-card-severity"
          >
            {{ severityLabel(s.kind, s.severity) }}
          </StatusPill>
          <CTypeChip
            v-if="readsAiSystems"
            :icon="AI_SYSTEM.icon"
            :hue="AI_SYSTEM.hue"
            data-test-id="risk-card-systems"
          >
            {{ systemsLine(s) }}
          </CTypeChip>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="risk" />
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="risk-panel">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectFriaScenario')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.title || $t('project.console.risk.untitled')"
      :subtitle="`${$t(`project.console.risk.kinds.${draft.kind}`)} · ${framework.name}`"
      :icon="scenarioTile(draft).icon"
      :tint="scenarioTile(draft).hue"
      :back-label="$t('project.console.risk.back')"
      :delete-label="$t('project.console.risk.delete')"
      :editable="itemEditable"
      :deletable="!!draft.id && itemDeletable"
      savable
      :save-label="draft.id ? '' : $t('project.console.panel.create')"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @save="saving.save"
      @delete="remove"
    >
      <template #tags>
        <StatusPill v-if="draft.severity" :tone="SEVERITY_TONE[draft.kind][draft.severity]">
          {{ severityLabel(draft.kind, draft.severity) }}
        </StatusPill>
      </template>
    </PanelHeader>

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{ $t(`project.console.panel.readOnlyItem.riskScenario${itemDeletable ? '' : 'NoDelete'}`) }}
    </ReadOnlyNotice>

    <PanelBody class="flex flex-col gap-4">
      <CPanel :description="sectionText('description')">
        <template #title>
          <span class="inline-flex items-center gap-2">
            <CStepNumber :n="1" />
            {{ sectionTitle('description') }}
          </span>
        </template>
        <blockquote
          v-if="framing"
          class="border-s-2 border-primary ps-3 text-sm italic text-muted-color"
          data-test-id="risk-framing"
        >
          {{ framing }}
        </blockquote>
        <CFormGroup input-id="risk-title" :label="$t('project.console.risk.fields.title')">
          <InputText
            id="risk-title"
            v-model="draft.title"
            :disabled="!itemEditable"
            data-test-id="risk-title"
          />
        </CFormGroup>
        <ItemTileInput
          :icon="draft.icon"
          :color="draft.color"
          :disabled="!itemEditable"
          test-id="risk"
          @update:icon="draft.icon = $event || ''"
          @update:color="draft.color = $event || ''"
        />
        <CFormGroup
          input-id="risk-description"
          :label="$t('project.console.risk.fields.description')"
        >
          <MarkdownTextarea
            id="risk-description"
            v-model="draft.description"
            rows="3"
            auto-resize
            :disabled="!itemEditable"
            data-test-id="risk-description"
          />
        </CFormGroup>
        <CFormGroup :label="$t('project.console.risk.fields.aiSystems')">
          <p
            v-if="!readsAiSystems"
            class="text-sm text-muted-color flex items-center gap-2"
            data-test-id="risk-ai-system-restricted"
          >
            <i class="pi pi-lock" />
            {{ $t('project.console.restricted.inline') }}
          </p>
          <template v-else>
            <CInputChoices
              v-if="aiSystemChoices.length"
              v-model="draft.aiSystemIDs"
              :options="aiSystemChoices"
              buttons
              multiple
              layout="grid"
              :columns="3"
              option-hint="hint"
              :disabled="!itemEditable"
              data-test-id="risk-ai-system"
            />
            <p
              class="text-xs text-muted-color flex items-start gap-2"
              data-test-id="risk-ai-system-hint"
            >
              <i class="pi pi-info-circle mt-0.5" />
              {{
                $t(
                  aiSystemChoices.length
                    ? 'project.console.risk.fields.aiSystemsNone'
                    : 'project.console.risk.fields.aiSystemsEmpty',
                )
              }}
            </p>
          </template>
        </CFormGroup>
        <CInputChoices
          :label="$t(`project.console.risk.fields.severity.${draft.kind}`)"
          :model-value="draft.severity || null"
          :options="severityOptions"
          buttons
          clearable
          layout="grid"
          :columns="4"
          :disabled="!itemEditable"
          data-test-id="risk-severity-pick"
          @update:model-value="draft.severity = $event || ''"
        />
      </CPanel>

      <CPanel :description="sectionText('trigger')">
        <template #title>
          <span class="inline-flex items-center gap-2">
            <CStepNumber :n="2" />
            {{ sectionTitle('trigger') }}
          </span>
        </template>
        <CInputChoices
          v-model="draft.triggerTypes"
          :options="withSelected(options.triggers, draft.triggerTypes)"
          buttons
          multiple
          layout="grid"
          :columns="3"
          option-hint="blurb"
          option-value="key"
          :disabled="!itemEditable"
          data-test-id="risk-triggers"
        >
          <template #option="{ option }">
            {{ option.label }}
            <i
              v-if="option.unknown"
              v-tooltip.bottom="$t('project.console.risk.unknownOption')"
              class="pi pi-question-circle text-xs"
            />
          </template>
        </CInputChoices>
        <span
          v-if="!options.triggers.length && !draft.triggerTypes?.length"
          class="text-sm text-muted-color"
        >
          {{ $t('project.console.risk.noOptions') }}
        </span>
        <CFormGroup
          input-id="risk-trigger-desc"
          :label="$t(`project.console.risk.fields.triggerDescription.${draft.kind}`)"
        >
          <MarkdownTextarea
            id="risk-trigger-desc"
            v-model="draft.triggerDescription"
            rows="2"
            auto-resize
            :disabled="!itemEditable"
            data-test-id="risk-trigger-description"
          />
        </CFormGroup>
      </CPanel>

      <CPanel :description="sectionText('parties')">
        <template #title>
          <span class="inline-flex items-center gap-2">
            <CStepNumber :n="3" />
            {{ sectionTitle('parties') }}
          </span>
        </template>
        <CInputChoices
          v-model="draft.impactedParties"
          :options="withSelected(options.parties, draft.impactedParties)"
          :label="$t(`project.console.risk.fields.parties.${draft.kind}`)"
          buttons
          multiple
          option-value="key"
          :disabled="!itemEditable"
          data-test-id="risk-parties"
        >
          <template #option="{ option }">
            {{ option.label }}
            <i
              v-if="option.unknown"
              v-tooltip.bottom="$t('project.console.risk.unknownOption')"
              class="pi pi-question-circle text-xs"
            />
          </template>
        </CInputChoices>
        <span
          v-if="!options.parties.length && !draft.impactedParties?.length"
          class="text-sm text-muted-color"
        >
          {{ $t('project.console.risk.noOptions') }}
        </span>
        <CInputChoices
          v-model="draft.vulnerableGroups"
          :options="withSelected(options.groups, draft.vulnerableGroups)"
          :label="$t('project.console.risk.fields.groups')"
          buttons
          multiple
          layout="grid"
          :columns="3"
          option-hint="blurb"
          option-value="key"
          :disabled="!itemEditable"
          data-test-id="risk-groups"
        >
          <template #option="{ option }">
            {{ option.label }}
            <i
              v-if="option.unknown"
              v-tooltip.bottom="$t('project.console.risk.unknownOption')"
              class="pi pi-question-circle text-xs"
            />
          </template>
        </CInputChoices>
        <span
          v-if="!options.groups.length && !draft.vulnerableGroups?.length"
          class="text-sm text-muted-color"
        >
          {{ $t('project.console.risk.noOptions') }}
        </span>
        <CFormGroup
          input-id="risk-groups-notes"
          :label="$t('project.console.risk.fields.groupsNotes')"
        >
          <MarkdownTextarea
            id="risk-groups-notes"
            v-model="draft.vulnerableGroupsNotes"
            rows="2"
            auto-resize
            :disabled="!itemEditable"
            data-test-id="risk-groups-notes"
          />
        </CFormGroup>
      </CPanel>

      <CPanel :description="sectionText('values')">
        <template #title>
          <span class="inline-flex items-center gap-2">
            <CStepNumber :n="4" />
            {{ sectionTitle('values') }}
            <CCount :value="draft.rights.length" />
          </span>
        </template>
        <CFilterChips
          v-if="options.chapters.length > 1"
          v-model="chapter"
          :options="chapterOptions"
          test-id="risk-chapter"
        />
        <CInputChoices
          v-model="draft.rights"
          :options="valueOptions"
          buttons
          multiple
          layout="grid"
          :columns="3"
          option-hint="blurb"
          option-value="key"
          :disabled="!itemEditable"
          data-test-id="risk-values"
        >
          <template #option="{ option }">
            {{ option.label }}
            <i
              v-if="option.unknown"
              v-tooltip.bottom="$t('project.console.risk.unknownOption')"
              class="pi pi-question-circle text-xs"
            />
          </template>
        </CInputChoices>
        <span v-if="!valueOptions.length" class="text-sm text-muted-color">
          {{ $t('project.console.risk.noOptions') }}
        </span>
      </CPanel>

      <CPanel :description="sectionText('vectors')">
        <template #title>
          <span class="inline-flex items-center gap-2">
            <CStepNumber :n="5" />
            {{ sectionTitle('vectors') }}
          </span>
        </template>
        <CInputChoices
          v-model="draft.harmVectors"
          :options="withSelected(options.vectors, draft.harmVectors)"
          buttons
          multiple
          layout="grid"
          :columns="3"
          option-hint="blurb"
          option-value="key"
          :disabled="!itemEditable"
          data-test-id="risk-vectors"
        >
          <template #option="{ option }">
            {{ option.label }}
            <i
              v-if="option.unknown"
              v-tooltip.bottom="$t('project.console.risk.unknownOption')"
              class="pi pi-question-circle text-xs"
            />
          </template>
        </CInputChoices>
        <span
          v-if="!options.vectors.length && !draft.harmVectors?.length"
          class="text-sm text-muted-color"
        >
          {{ $t('project.console.risk.noOptions') }}
        </span>
        <CFormGroup
          input-id="risk-vectors-desc"
          :label="$t('project.console.risk.fields.vectorsDescription')"
        >
          <MarkdownTextarea
            id="risk-vectors-desc"
            v-model="draft.harmVectorsDescription"
            rows="2"
            auto-resize
            :disabled="!itemEditable"
            data-test-id="risk-vectors-description"
          />
        </CFormGroup>
      </CPanel>
    </PanelBody>
  </div>

  <PanelMissing v-else-if="!loading" :back-label="$t('project.console.risk.back')" @back="close" />
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import { ownOver } from '@/utils/itemNav'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import {
  components,
  resourceKind,
  tile,
  useConfirmDelete,
  usePresence,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { relativeTime } from '../../utils/time'
import { useRoute, useRouter } from 'vue-router'
import { useAreaCapability, useSectionRead } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useItemMenu } from '../../composables/useItemMenu'
import { useRecords } from '../../composables/useRecords'
import { classify } from '../../config/aiClassification'
import { aiSystemFromApi, componentCount } from '../../config/aiSystems'
import { REGISTER_SECTIONS } from '../../config/projectRoles'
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
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import ExplainerSteps from '../shared/ExplainerSteps.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import SectionLead from '../shared/SectionLead.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import StatusPill from '../StatusPill.vue'
import RiskFrameworkPanel from './RiskFrameworkPanel.vue'
import { listAll } from '@/utils/listAll'

// Risk Scenarios: the project's one register of harm and benefit scenarios,
// shown under Policies and Risk and again under Govern. Scenarios are
// grouped by the framework they are written against — the built-in
// Fundamental Rights one or a custom framework of the project — and a
// scenario picks its triggers, parties, groups, values and vectors from that
// framework's options. Under Policies and Risk an explainer stands in for the
// section's lead.
// A scenario's tile: its own icon and colour over its kind's.
const scenarioTile = s =>
  ownOver(s, { icon: scenarioKindIcon(s.kind), hue: scenarioKindHue(s.kind) })

const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// Writable on a draft by a role whose matrix allows edit on either section the
// register is shown in.
const mayEditContext = useAreaCapability(() => props.project, 'context.riskScenarios', 'edit')
const mayEditGovern = useAreaCapability(() => props.project, 'govern.riskScenarios', 'edit')
// The AI systems a scenario is attributed to, hidden when the viewer's
// project roles do not read them.
const readsAiSystems = useSectionRead(() => props.project, REGISTER_SECTIONS.aiSystems)
const editable = computed(() => props.editable && (mayEditContext.value || mayEditGovern.value))

// The open item changes, and goes, only as far as the server lets the person:
// its own canUpdate and canDelete; a new one is the register's to create.
const itemEditable = computed(() => editable.value && (!original.value || original.value.canUpdate))
const itemDeletable = computed(() => editable.value && !!original.value?.canDelete)

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CCount,
  CEmptyState,
  CEntityLabel,
  CFilterChips,
  CInputChoices,
  CPanel,
  CSaveConflictDialog,
  CStepNumber,
  CTableSkeleton,
  CTypeChip,
} = components
const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open } = useOpenPanel()

const PARTS = ['drafted', 'reevaluated', 'shared']
const AI_SYSTEM = resourceKind('system:project-ai-system')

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
const pending = useHeldLoading(loading)

// The project's AI systems, any of which a scenario is linked to.
const aiSystems = ref([])
const loadAiSystems = async () => {
  const { set = [] } = await listAll($SystemAPI, 'projectAiSystemList', {
    projectID: String(props.project?.projectID || ''),
    limit: 500,
  })
  aiSystems.value = (set || []).map(aiSystemFromApi)
}

// Each system as a toggle card: its name, then its risk class once
// classified and how many components it includes.
const aiSystemChoices = computed(() =>
  aiSystems.value.map(s => {
    const { riskClass } = classify(s.classification)
    const count = componentCount(s.entries)
    return {
      value: s.id,
      label: s.name || t('project.console.aiSystems.untitled'),
      hint: [
        riskClass && t(`project.console.aiSystems.classification.short.${riskClass}`),
        t('project.console.aiSystems.componentsIncluded', { count }, count),
      ]
        .filter(Boolean)
        .join(' · '),
      testId: `risk-ai-system-${s.id}`,
    }
  }),
)

// "2 AI systems" on a card, or "Every AI system" for one linked to none.
const systemsLine = s =>
  s.aiSystemIDs.length
    ? t('project.console.risk.systemsCount', { count: s.aiSystemIDs.length }, s.aiSystemIDs.length)
    : t('project.console.risk.systemsEvery')

onMounted(() =>
  Promise.all([scenarios.load(), frameworks.load(), loadAiSystems()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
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

// The scenario open in the pane: its framework picks the tab behind it.
const draft = ref(null)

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
  const { framework: _f, panel: _p, kind: _k, ...rest } = route.query
  router.replace({ query: handle === RIGHTS ? rest : { ...rest, framework: handle } })
  filter.value = { kind: '', severity: [] }
  query.value = ''
}

// The custom framework open in the pane, by handle, or `new` for a blank one.
const frameworkPanel = computed(() => String(route.query.frameworkPanel || ''))
const openFramework = computed(() =>
  frameworkPanel.value && frameworkPanel.value !== 'new'
    ? frameworks.items.value.find(f => f.handle === frameworkPanel.value) || null
    : null,
)

const withFramework = handle => {
  const { frameworkPanel: _fr, panel: _p, kind: _k, ...rest } = route.query
  return handle ? { ...rest, frameworkPanel: handle } : rest
}

const editFramework = f => router.push({ query: withFramework(f ? f.handle : 'new') })
const closeFramework = () => router.push({ query: withFramework(null) })

// A framework just made opens in the pane by its handle, and its tab is the
// one shown behind it.
const openCreatedFramework = saved => {
  const { framework: _f, ...rest } = withFramework(saved.handle)
  router.replace({ query: { ...rest, framework: saved.handle } })
}

const removeFramework = f =>
  confirmDelete({
    message: t('project.console.risk.framework.deleteConfirm', { name: f.name }),
    onConfirm: async () => {
      try {
        await frameworks.destroy(f.id)
        const { framework: _f, ...rest } = withFramework(null)
        router.push({ query: rest })
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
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

const pages = useClientPages(shown, {
  resetOn: () => [frameworkHandle.value, query.value, filter.value],
})
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (scenarios.failed.value)
    return { id: 'risk-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'risk-empty',
      text: inFramework.value.length
        ? t('project.console.register.none')
        : t(`project.console.risk.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

// A scenario's kind tints its chip's glyph: a harm red, a benefit green.
const kindHue = kind => (kind === 'benefit' ? 'green' : 'red')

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
      quick: true,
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
  const { panel: _p, kind: _k, ...rest } = route.query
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
  router.push({ query: { ...route.query, panel: 'new', kind: k } })
}

// --- panel -------------------------------------------------------------------

const chapter = ref('')

const original = computed(() =>
  openId.value && openId.value !== 'new' ? scenarios.byId(openId.value) : null,
)

// "Updated 2 hours ago", or nothing for one never saved.
const updatedLine = s =>
  s.updatedAt
    ? t('project.console.card.updated', { when: relativeTime(s.updatedAt, locale.value) })
    : ''

const clone = v => JSON.parse(JSON.stringify(v))

// What a scenario's Save compares: every written field but the
// stale-data guard, and nothing while it has no title.
const snapshot = s => {
  if (!s.title.trim()) return null
  const { updatedAt: _u, ...fields } = scenarioPayload(s)
  return JSON.stringify(fields)
}

// The stored item again: for the conflict dialog's Reload and the shell's
// live-change strip.
async function reloadOpen() {
  await scenarios.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

// Who else has the open item open, for the topbar pill.
usePresence(
  () => (draft.value?.id ? [`corteza::system:project-fria-scenario/${draft.value.id}`] : []),
  { reload: reloadOpen },
)

const saving = usePanelSave({
  draft,
  editable: itemEditable,
  snapshot,
  write: scenarios.save,
  meta: ['id', 'createdAt', 'updatedAt'],
  onCreated: saved => {
    const { kind: _k, ...query } = route.query
    router.replace({ query: { ...query, panel: saved.id } })
  },
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
  reload: reloadOpen,
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

watch(
  [openId, () => scenarios.loaded.value],
  () => {
    if (draft.value && openId.value && draft.value.id === openId.value) return
    chapter.value = ''
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = {
          ...blankScenario(
            String(route.query.framework || RIGHTS),
            route.query.kind === 'benefit' ? 'benefit' : 'harm',
          ),
          aiSystemIDs: route.query.aiSystem ? [String(route.query.aiSystem)] : [],
        }
        saving.reset()
      }
      return
    }
    draft.value = original.value ? clone(original.value) : null
    saving.reset()
  },
  { immediate: true },
)

// The severity scale as answers, worded for the scenario's kind.
const severityOptions = computed(() =>
  SEVERITIES.map(sev => ({
    value: sev,
    label: severityLabel(draft.value.kind, sev),
    hint: t(`project.console.risk.severity.${draft.value.kind}.${sev}.blurb`),
    testId: `risk-severity-${sev}`,
  })),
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

const remove = () =>
  confirmDelete({
    message: t('project.console.risk.deleteConfirm', {
      title: draft.value.title || t('project.console.risk.untitled'),
    }),
    onConfirm: async () => {
      try {
        await scenarios.destroy(draft.value.id)
        saving.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })

// A risk scenario's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const nameOf = s => s.title || t('project.console.risk.untitled')
const menuLabel = s => itemMenu.label(nameOf(s))
const menuOf = itemMenu.recordsMenu(scenarios, {
  type: 'corteza::system:project-fria-scenario',
  nameOf,
  editable,
  message: title => t('project.console.risk.deleteConfirm', { title }),
})
</script>
