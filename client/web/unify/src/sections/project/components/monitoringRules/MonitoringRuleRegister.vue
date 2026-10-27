<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="mr-register">
    <SectionLead :text="lead">
      <span class="text-xs text-muted-color whitespace-nowrap" data-test-id="mr-counts">
        {{ countLine }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${T}.search`)"
      test-id="mr"
    >
      <template #actions>
        <Button
          v-if="editable"
          :label="$t(`${T}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="mr-new"
          @click="open('new')"
        />
        <Button
          v-tooltip.bottom="referenceHint"
          :label="$t(`${T}.reference.title`)"
          icon="pi pi-book"
          severity="secondary"
          outlined
          size="small"
          data-test-id="mr-evr-open"
          @click="referenceOpen = true"
        />
        <span
          v-if="!loading && scenarios.length"
          class="self-center text-xs whitespace-normal break-words"
          :class="
            uncovered ? 'font-semibold text-amber-600 dark:text-amber-400' : 'text-muted-color'
          "
          data-test-id="mr-uncovered"
        >
          {{
            uncovered ? $t(`${T}.uncovered`, { count: uncovered }, uncovered) : $t(`${T}.covered`)
          }}
        </span>
      </template>
    </RegisterToolbar>

    <EventLogReference
      :visible="referenceOpen"
      :catalogue="catalogue"
      :editable="editable"
      @close="referenceOpen = false"
      @create="createFrom"
    />

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="mr-empty">
      {{
        items.length
          ? $t('project.console.register.none')
          : $t(`${T}.${editable ? 'empty' : 'emptyReadOnly'}`)
      }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
    >
      <DataTable
        :pt="LIST_PT"
        :value="shown"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="mr-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t(`${T}.columns.rule`)">
          <template #body="{ data: r }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`mr-row-${r.id}`">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ r.name || $t(`${T}.untitled`) }}
                </span>
                <StatusPill :tone="STATUS_TONE[r.status]">
                  {{ $t(`${T}.statuses.${r.status}`) }}
                </StatusPill>
              </div>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ scenarioName(r.riskScenarioID) }}
              </span>
              <span
                v-if="goneSteps(r, held).length"
                class="text-xs font-semibold text-amber-600 dark:text-amber-400 whitespace-normal break-words"
              >
                {{ goneLine(r) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.watches`)">
          <template #body="{ data: r }">
            <span class="text-sm text-color whitespace-normal break-words">{{ summary(r) }}</span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.pattern`)">
          <template #body="{ data: r }">
            <div class="flex flex-col items-start gap-1">
              <CTypeChip icon="pi pi-sitemap">
                {{ $t(`${T}.patterns.${r.pattern}.label`) }}
              </CTypeChip>
              <span class="text-xs text-muted-color">
                {{ $t(`${T}.stepCount`, { count: r.steps.length }, r.steps.length) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.fired`)">
          <template #body="{ data: r }">
            <span class="text-xs font-semibold text-color whitespace-normal break-words">
              {{ firesLine(r) }}
            </span>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid
      v-else
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      data-test-id="mr-grid"
    >
      <CCard
        v-for="r in shown"
        :key="r.id"
        :title="r.name || $t(`${T}.untitled`)"
        :subtitle="scenarioName(r.riskScenarioID)"
        :icon="RULE.icon"
        :hue="RULE.hue"
        clickable
        :data-test-id="`mr-card-${r.id}`"
        @click="open(r.id)"
      >
        <template #aside>
          <StatusPill :tone="STATUS_TONE[r.status]" :data-test-id="`mr-status-${r.id}`">
            {{ $t(`${T}.statuses.${r.status}`) }}
          </StatusPill>
        </template>

        <div
          class="rounded-lg border border-surface bg-emphasis px-3 py-2.5 text-sm text-color whitespace-normal break-words"
          :data-test-id="`mr-summary-${r.id}`"
        >
          {{ summary(r) }}
        </div>
        <div
          v-if="goneSteps(r, held).length"
          class="text-xs font-semibold text-amber-600 dark:text-amber-400 whitespace-normal break-words"
          :data-test-id="`mr-gone-${r.id}`"
        >
          {{ goneLine(r) }}
        </div>

        <template #chips>
          <CTypeChip icon="pi pi-sitemap" :data-test-id="`mr-pattern-${r.id}`">
            {{ $t(`${T}.patterns.${r.pattern}.label`) }}
          </CTypeChip>
          <span class="text-xs text-muted-color">
            {{ $t(`${T}.stepCount`, { count: r.steps.length }, r.steps.length) }}
          </span>
          <span class="text-xs font-semibold text-color" :data-test-id="`mr-fires-${r.id}`">
            {{ firesLine(r) }}
          </span>
        </template>

        <template v-if="editable" #actions>
          <Button
            :label="$t(`${T}.duplicate`)"
            icon="pi pi-copy"
            size="small"
            severity="secondary"
            outlined
            :data-test-id="`mr-duplicate-${r.id}`"
            @click="duplicate(r)"
          />
        </template>
      </CCard>
    </CCardGrid>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="mr-panel">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectMonitoringRule')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.name || $t(`${T}.untitled`)"
      :subtitle="headLine"
      :icon="RULE.icon"
      :tint="RULE.hue"
      :back-label="$t(`${T}.back`)"
      :delete-label="$t(`${T}.delete`)"
      :deletable="!!draft.id"
      :editable="editable"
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
        <StatusPill :tone="STATUS_TONE[draft.status]" data-test-id="mr-panel-status">
          {{ $t(`${T}.statuses.${draft.status}`) }}
        </StatusPill>
      </template>
      <template v-if="editable && draft.id" #actions>
        <Button
          :label="$t(`${T}.duplicate`)"
          icon="pi pi-copy"
          size="small"
          severity="secondary"
          outlined
          :disabled="dirty"
          data-test-id="mr-panel-duplicate"
          @click="duplicate(original)"
        />
      </template>
      <template #tabs>
        <PanelTabs v-model="tab" :tabs="tabs" test-id="mr-panel" />
      </template>
    </PanelHeader>

    <PanelBody v-if="tab === 'actions'" role="tabpanel" class="flex flex-col gap-4">
      <RuleActions
        v-model="draft.actions"
        :rule-name="draft.name"
        :editable="editable"
        :not-current-note="notCurrentNote"
        :members="members"
        :scenario-label="draft.riskScenarioID ? scenarioName(draft.riskScenarioID) : ''"
        :system-label="systemLabel"
      />
    </PanelBody>

    <PanelBody v-else role="tabpanel" aside-first class="flex flex-col gap-4">
      <template #aside>
        <section
          class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
          data-test-id="mr-settings"
        >
          <CFormGroup input-id="mr-name" :label="$t(`${T}.fields.name`)">
            <InputText
              id="mr-name"
              v-model="draft.name"
              :placeholder="$t(`${T}.fields.namePlaceholder`)"
              :disabled="!editable"
              data-test-id="mr-name"
            />
          </CFormGroup>

          <CFormGroup input-id="mr-scenario" :label="$t(`${T}.fields.scenario`)">
            <Select
              :model-value="draft.riskScenarioID || NONE"
              input-id="mr-scenario"
              :options="scenarioOptions"
              option-label="label"
              option-value="value"
              :pt="WRAP"
              :disabled="!editable"
              data-test-id="mr-scenario"
              @update:model-value="draft.riskScenarioID = unNone($event)"
            />
            <template #description>
              <span data-test-id="mr-scenario-siblings">{{ siblingLine }}</span>
            </template>
          </CFormGroup>

          <CFormGroup :label="$t(`${T}.fields.status`)">
            <ScopeSegment
              v-model="draft.status"
              :options="statusOptions"
              :disabled="!editable"
              fluid
              test-id="mr-state"
            />
            <template #description>{{ $t(`${T}.statusHints.${draft.status}`) }}</template>
          </CFormGroup>

          <CFormGroup input-id="mr-notes" :label="$t(`${T}.fields.notes`)">
            <Textarea
              id="mr-notes"
              v-model="draft.notes"
              rows="3"
              auto-resize
              :placeholder="$t(`${T}.fields.notesPlaceholder`)"
              :disabled="!editable"
              data-test-id="mr-notes"
            />
          </CFormGroup>

          <CFormGroup input-id="mr-owner" :label="$t(`${T}.fields.owner`)">
            <OwnerSelect
              v-model="draft.ownerID"
              input-id="mr-owner"
              :members="members"
              :disabled="!editable"
              test-id="mr-owner"
            />
          </CFormGroup>

          <div
            v-if="draft.id"
            class="border-t border-surface pt-3 text-xs text-muted-color"
            data-test-id="mr-updated"
          >
            {{ updatedLine(draft) }}
          </div>
        </section>
      </template>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
        data-test-id="mr-pattern"
      >
        <PartHeading :title="$t(`${T}.pattern.title`)" :text="$t(`${T}.pattern.hint`)" />
        <div class="flex flex-col gap-2" role="radiogroup">
          <template v-for="g in PATTERN_GROUPS" :key="g.key">
            <span
              class="pt-1 first:pt-0 text-xs font-semibold uppercase tracking-wide text-muted-color"
              :data-test-id="`mr-pattern-group-${g.key}`"
            >
              {{ $t(`${T}.pattern.groups.${g.key}`) }}
            </span>
            <div class="grid gap-2 sm:grid-cols-2">
              <button
                v-for="p in g.patterns"
                :key="p"
                type="button"
                role="radio"
                :aria-checked="draft.pattern === p"
                :disabled="!editable"
                class="w-full rounded-lg border px-3.5 py-3 text-left transition-colors disabled:cursor-default"
                :class="
                  draft.pattern === p
                    ? [
                        BLUE.bg,
                        'border-blue-300 dark:border-blue-700 ring-1 ring-blue-200 dark:ring-blue-800',
                      ]
                    : 'border-surface bg-surface enabled:hover:border-surface-hover'
                "
                :data-test-id="`mr-pattern-${p}`"
                @click="pickPattern(p)"
              >
                <span
                  class="block text-sm font-semibold"
                  :class="draft.pattern === p ? BLUE.text : 'text-color'"
                >
                  {{ $t(`${T}.patterns.${p}.label`) }}
                </span>
                <span class="block mt-0.5 text-xs text-muted-color whitespace-normal break-words">
                  {{ $t(`${T}.patterns.${p}.blurb`) }}
                </span>
              </button>
            </div>
          </template>
        </div>

        <div v-if="shape.window || shape.count" class="flex flex-wrap gap-4 pt-1">
          <CFormGroup v-if="shape.window" input-id="mr-window" :label="$t(`${T}.fields.window`)">
            <div class="flex gap-2">
              <InputNumber
                v-model="draft.windowN"
                input-id="mr-window"
                :min="1"
                :use-grouping="false"
                :disabled="!editable"
                input-class="w-20"
                data-test-id="mr-window"
              />
              <Select
                v-model="draft.windowUnit"
                :options="unitOptions"
                option-label="label"
                option-value="value"
                :disabled="!editable"
                :aria-label="$t(`${T}.fields.windowUnit`)"
                data-test-id="mr-window-unit"
              />
            </div>
            <template #description>
              <span data-test-id="mr-window-hint">
                {{ $t(`${T}.fields.windowHint.${shape.multi ? 'restart' : 'once'}`) }}
              </span>
            </template>
          </CFormGroup>
          <CFormGroup v-if="shape.count" input-id="mr-count" :label="$t(`${T}.fields.count`)">
            <InputNumber
              v-model="draft.count"
              input-id="mr-count"
              :min="2"
              :use-grouping="false"
              :disabled="!editable"
              input-class="w-20"
              data-test-id="mr-count"
            />
            <template #description>{{ $t(`${T}.fields.countHint`) }}</template>
          </CFormGroup>
        </div>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
        data-test-id="mr-steps"
      >
        <div class="flex flex-wrap items-end gap-3">
          <PartHeading
            class="flex-1 min-w-48"
            :title="$t(`${T}.steps.title.${stepsKind}`)"
            :text="$t(`${T}.steps.hint.${stepsHintKind}`)"
          />
          <Button
            v-if="editable && shape.multi"
            :label="$t(`${T}.steps.add`)"
            icon="pi pi-plus"
            size="small"
            severity="secondary"
            outlined
            data-test-id="mr-step-add"
            @click="draft.steps = addStep(draft.steps)"
          />
        </div>

        <div class="flex flex-col gap-2">
          <template v-for="(st, i) in draft.steps" :key="i">
            <div
              v-if="i > 0"
              class="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-muted-color"
            >
              <span class="h-px w-4 bg-surface-300 dark:bg-surface-600" />
              {{ $t(`${T}.steps.join.${joinKind}`) }}
            </div>
            <div
              class="rounded-lg border border-surface p-3 flex flex-col gap-2"
              :data-test-id="`mr-step-${i}`"
            >
              <div class="flex flex-wrap items-center gap-2">
                <span
                  class="grid place-items-center w-6 h-6 rounded-full text-xs font-semibold"
                  :class="[BLUE.bg, BLUE.text]"
                >
                  {{ shape.ordered ? i + 1 : '•' }}
                </span>
                <Select
                  :model-value="st.event"
                  :options="eventOptions"
                  option-label="label"
                  option-value="value"
                  option-group-label="label"
                  option-group-children="items"
                  filter
                  :filter-fields="['label', 'value', 'log', 'category']"
                  :pt="WRAP"
                  class="flex-1 min-w-56"
                  :disabled="!editable"
                  :aria-label="$t(`${T}.steps.event`)"
                  :data-test-id="`mr-step-event-${i}`"
                  @update:model-value="draft.steps[i] = pickEvent(st, $event)"
                ></Select>
                <template v-if="editable && shape.ordered && draft.steps.length > 1">
                  <Button
                    v-tooltip.top="$t(`${T}.steps.up`)"
                    icon="pi pi-arrow-up"
                    size="small"
                    severity="secondary"
                    outlined
                    :disabled="i === 0"
                    :aria-label="$t(`${T}.steps.up`)"
                    :data-test-id="`mr-step-up-${i}`"
                    @click="draft.steps = moveStep(draft.steps, i, -1)"
                  />
                  <Button
                    v-tooltip.top="$t(`${T}.steps.down`)"
                    icon="pi pi-arrow-down"
                    size="small"
                    severity="secondary"
                    outlined
                    :disabled="i === draft.steps.length - 1"
                    :aria-label="$t(`${T}.steps.down`)"
                    :data-test-id="`mr-step-down-${i}`"
                    @click="draft.steps = moveStep(draft.steps, i, 1)"
                  />
                </template>
                <Button
                  v-if="editable && draft.steps.length > minSteps"
                  v-tooltip.top="$t(`${T}.steps.remove`)"
                  icon="pi pi-times"
                  size="small"
                  severity="danger"
                  text
                  :aria-label="$t(`${T}.steps.remove`)"
                  :data-test-id="`mr-step-remove-${i}`"
                  @click="removeStep(i)"
                />
              </div>

              <div v-if="targetKind(st.event)" class="flex flex-col gap-1">
                <div class="flex flex-wrap gap-2">
                  <Select
                    :model-value="st.target || NONE"
                    :options="targetOptions(st)"
                    option-label="label"
                    option-value="value"
                    :pt="WRAP"
                    class="flex-1 min-w-48"
                    :disabled="!editable"
                    :aria-label="$t(`${T}.steps.target`)"
                    :data-test-id="`mr-step-target-${i}`"
                    @update:model-value="draft.steps[i] = pickTarget(st, unNone($event))"
                  />
                  <Select
                    v-if="fieldEvent(st)"
                    :model-value="st.field || NONE"
                    :options="fieldOptions(st)"
                    option-label="label"
                    option-value="value"
                    :pt="WRAP"
                    class="flex-1 min-w-40"
                    :disabled="!editable || !takesField(st)"
                    :aria-label="$t(`${T}.steps.field`)"
                    :data-test-id="`mr-step-field-${i}`"
                    @update:model-value="st.field = unNone($event)"
                  />
                  <InputText
                    v-if="recordEvent(st)"
                    v-model="st.recordID"
                    class="flex-1 min-w-40"
                    :placeholder="$t(`${T}.steps.recordPlaceholder`)"
                    :disabled="!editable || !takesRecord(st)"
                    :aria-label="$t(`${T}.steps.record`)"
                    :data-test-id="`mr-step-record-${i}`"
                  />
                </div>
                <span
                  class="text-xs whitespace-normal break-words"
                  :class="
                    targetGone(st)
                      ? 'font-semibold text-amber-600 dark:text-amber-400'
                      : 'text-muted-color'
                  "
                  :data-test-id="`mr-step-target-note-${i}`"
                >
                  {{ targetNote(st) }}
                </span>
              </div>

              <InputText
                v-model="st.scope"
                :placeholder="$t(`${T}.steps.notePlaceholder`)"
                :disabled="!editable"
                :aria-label="$t(`${T}.steps.note`)"
                :data-test-id="`mr-step-note-${i}`"
              />
            </div>
          </template>
        </div>
      </section>

      <section
        class="rounded-xl ring-1 p-4 flex flex-col gap-1.5"
        :class="[BLUE.bg, BLUE.ring]"
        data-test-id="mr-summary"
      >
        <span
          class="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide"
          :class="BLUE.text"
        >
          <i class="pi pi-clock text-xs" />
          {{ $t(`${T}.summary.lead.${draft.status === 'active' ? 'active' : 'inactive'}`) }}
        </span>
        <span
          class="text-sm text-color whitespace-normal break-words"
          data-test-id="mr-summary-text"
        >
          {{ summary(draft) }}
        </span>
        <div class="mt-2 pt-2 border-t border-surface flex flex-col gap-0.5 text-xs">
          <span class="text-muted-color" data-test-id="mr-logged-fires">
            {{ firesLine(draft) }}
          </span>
        </div>
      </section>

      <RuleFirings v-if="original?.id" :project-id="projectID" :rule="original" />
    </PanelBody>
  </div>

  <PanelMissing v-else-if="!loading" :back-label="$t(`${T}.back`)" @back="close" />
</template>

<script setup>
import {
  components,
  hue,
  resourceKind,
  useConfirmDelete,
  usePresence,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, provide, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  addStep,
  blankRule,
  duplicateOf,
  ENFORCEMENT_RESOURCE,
  EVENT_TITLES,
  eventGroups,
  eventLabel,
  eventTitles,
  goneSteps,
  MODULE_RESOURCE,
  moveStep,
  PATTERN_GROUPS,
  PATTERN_KEYS,
  PATTERNS,
  pickEvent,
  pickTarget,
  RULE_RESOURCE,
  ruleFromApi,
  ruleLive,
  ruleMatches,
  rulePayload,
  ruleSnapshot,
  STATUS_TONE,
  STATUSES,
  stepsForPattern,
  takesField,
  takesRecord,
  targetID,
  targetKind,
  UNITS,
} from '../../config/monitoringRules'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { scenarioFromApi } from '../../config/riskFrameworks'
import { enforcementFromApi } from '../../config/runtimeEnforcement'
import { aiSystemFromApi } from '../../config/aiSystems'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useRecords } from '../../composables/useRecords'
import { currentVersion, useConsoleStore } from '../../stores/console'
import { relativeTime } from '../../utils/time'
import ScopeSegment from '../ScopeSegment.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import PartHeading from '../shared/PartHeading.vue'
import OwnerSelect from '../shared/OwnerSelect.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import EventLogReference from './EventLogReference.vue'
import RuleActions from './RuleActions.vue'
import RuleFirings from './RuleFirings.vue'

// Govern › Monitoring Rules: the version's rules as cards, each a pattern of
// logged events that tells the project one of its risk scenarios is
// happening. One opens in a panel: its scenario and state, the pattern and
// its period, the events it is made of, and what it watches for in words;
// beside the rule, the requests it files in Manage when it fires.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const mayEdit = useAreaCapability(() => props.project, 'govern.monitoringRules', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

const { CCard, CCardGrid, CEmptyState, CSaveConflictDialog, CTypeChip } = components

const RULE = resourceKind('system:project-monitoring-rule')

const T = 'project.console.monitoringRules'
const BLUE = hue('blue')

// A select reads '' as nothing chosen, so the empty option rides on a stand-in.
const NONE = '\u0000none'
const unNone = v => (v === NONE || v == null ? '' : v)

// Long option labels wrap instead of ending in an ellipsis.
const WRAP = {
  label: { class: 'whitespace-normal break-words' },
  option: { class: 'whitespace-normal break-words' },
}

const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenPanel()

const project = toRef(props, 'project')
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
const { items, loading } = records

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
    $SystemAPI.projectFriaScenarioList({ projectID: id, limit: 500 }),
    $SystemAPI.projectAiSystemList({ projectID: id, limit: 500 }),
    $SystemAPI.projectRuntimeEnforcementList({ projectID: id, limit: 500 }),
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
  const { set = [] } = await $ComposeAPI.moduleList({ namespaceID, limit: 1000 })
  fields.value = Object.fromEntries(
    (set || []).map(m => [
      String(m.moduleID),
      (m.fields || []).map(f => ({ name: f.name, label: f.label || f.name })),
    ]),
  )
}

// The catalogue's event titles, for this panel and the Evidence modal.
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

const windowLabel = r => t(`${T}.units.${r.windowUnit}`, { count: r.windowN || 0 }, r.windowN || 0)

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

// --- list ---------------------------------------------------------------------

const query = ref('')
const filter = ref({ aiSystemID: '', riskScenarioID: '', pattern: '' })

const scenarioSystem = id => scenarioOf(id)?.aiSystemID || ''

const filters = computed(() => [
  {
    key: 'aiSystemID',
    label: t(`${T}.fields.aiSystem`),
    all: t(`${T}.allSystems`),
    options: systems.value.map(s => ({
      value: s.id,
      label: s.name || t(`${T}.untitledSystem`),
      count: items.value.filter(r => scenarioSystem(r.riskScenarioID) === s.id).length,
    })),
  },
  {
    key: 'riskScenarioID',
    label: t(`${T}.fields.scenario`),
    all: t(`${T}.allScenarios`),
    options: scenarios.value
      .filter(s => !filter.value.aiSystemID || s.aiSystemID === filter.value.aiSystemID)
      .map(s => ({
        value: s.id,
        label: scenarioLabel(s),
        count: items.value.filter(r => r.riskScenarioID === s.id).length,
      })),
  },
  {
    key: 'pattern',
    label: t(`${T}.fields.pattern`),
    all: t(`${T}.allPatterns`),
    options: PATTERN_KEYS.map(value => ({
      value,
      label: t(`${T}.patterns.${value}.label`),
      count: items.value.filter(r => r.pattern === value).length,
    })),
  },
])

// A scenario of another AI system drops out of the filter with the system.
watch(
  () => filter.value.aiSystemID,
  id => {
    const sc = filter.value.riskScenarioID
    if (id && sc && scenarioSystem(sc) !== id)
      filter.value = { ...filter.value, riskScenarioID: '' }
  },
)

const shown = computed(() =>
  items.value
    .filter(r =>
      ruleMatches(
        r,
        filter.value,
        query.value,
        scenarioSystem,
        `${summary(r)} ${scenarioName(r.riskScenarioID)}`,
      ),
    )
    .sort((a, b) => (a.name || '').localeCompare(b.name || '')),
)

const countLine = computed(() =>
  shown.value.length === items.value.length
    ? t(`${T}.count`, { count: items.value.length }, items.value.length)
    : t(`${T}.shown`, { shown: shown.value.length, count: items.value.length }),
)

// Harm scenarios of the version no live rule watches for.
const uncovered = computed(
  () =>
    scenarios.value.filter(
      s =>
        s.kind === 'harm' &&
        !items.value.some(r => ruleLive(r, held.value) && r.riskScenarioID === s.id),
    ).length,
)

const goneLine = r => {
  const steps = goneSteps(r, held.value)
  return t(`${T}.goneSteps`, { steps: steps.join(', ') }, steps.length)
}

const firesLine = r => (r.fires ? t(`${T}.fires`, { count: r.fires }, r.fires) : t(`${T}.notFired`))

const updatedLine = r => {
  const owner = props.members.find(m => m.id === r.ownerID)?.name
  const when = relativeTime(r.updatedAt || r.createdAt, locale.value)
  return owner ? t(`${T}.ownerUpdated`, { owner, when }) : t(`${T}.updated`, { when })
}

// The Event log reference, and the event a new rule started from it watches.
const referenceOpen = ref(false)
const startEvent = ref(null)

// The reference button's hint, with how many events and categories it holds
// once the catalogue is in.
const referenceHint = computed(() => {
  const card = t(`${T}.reference.card`)
  if (!catalogue.value.length) return card
  const groups = eventGroups(catalogue.value)
  const events = groups.reduce((n, g) => n + g.items.length, 0)
  const total = t(`${T}.reference.total`, {
    events: t(`${T}.reference.count`, { count: events }, events),
    categories: t(`${T}.reference.categories`, { count: groups.length }, groups.length),
  })
  return `${card} ${total}.`
})

const createFrom = event => {
  referenceOpen.value = false
  startEvent.value = event
  open('new')
}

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

// --- panel -------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

async function reloadOpen() {
  await records.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

usePresence(() => (draft.value?.id ? [`${RULE_RESOURCE}/${draft.value.id}`] : []), {
  reload: reloadOpen,
})

const saving = usePanelSave({
  draft,
  editable,
  snapshot: ruleSnapshot,
  write: (d, opts) => records.save(d, opts),
  meta: ['id', 'fires', 'createdAt', 'updatedAt'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
  reload: reloadOpen,
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

const clone = v => JSON.parse(JSON.stringify(v))

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id || startEvent.value) {
        draft.value = { ...blankRule(), riskScenarioID: filter.value.riskScenarioID || '' }
        const ev = startEvent.value
        if (ev) {
          Object.assign(draft.value, {
            name: t(`${T}.reference.ruleName`, { title: ev.label }),
            pattern: 'single',
            steps: [{ event: ev.value, target: '', scope: '' }],
            notes: t(`${T}.reference.ruleNotes`),
          })
          startEvent.value = null
        }
        saving.reset()
      }
      return
    }
    if (draft.value && draft.value.id === openId.value) return
    draft.value = original.value ? clone(original.value) : null
    saving.reset()
  },
  { immediate: true },
)

const tab = ref('rule')
watch(openId, () => (tab.value = 'rule'))

const tabs = computed(() => [
  { key: 'rule', label: t(`${T}.tabs.rule`) },
  { key: 'actions', label: t(`${T}.tabs.actions`), count: draft.value?.actions.length || 0 },
])

// A rule off the Current version files nothing when it fires.
const store = useConsoleStore()
const current = computed(() => currentVersion(store.versionsFor(props.project)))
const onCurrent = computed(() => !current.value || current.value.id === projectID.value)
const notCurrentNote = computed(() =>
  onCurrent.value
    ? ''
    : t('project.console.monitoringRules.actions.notCurrent', { version: current.value.label }),
)

const systemLabel = computed(() => {
  const id = scenarioSystem(draft.value?.riskScenarioID)
  if (!id) return ''
  return systems.value.find(s => s.id === id)?.name || t(`${T}.untitledSystem`)
})

const shape = computed(() => PATTERNS[draft.value?.pattern] || PATTERNS.single)
const minSteps = computed(() => (draft.value?.pattern === 'count' ? 1 : shape.value.multi ? 2 : 1))
const stepsKind = computed(() =>
  shape.value.ordered ? 'ordered' : shape.value.multi ? 'many' : 'one',
)
const stepsHintKind = computed(() =>
  shape.value.ordered
    ? 'ordered'
    : shape.value.count
      ? 'count'
      : shape.value.multi
        ? 'many'
        : 'one',
)
const joinKind = computed(() =>
  shape.value.ordered ? 'then' : draft.value?.pattern === 'count' ? 'or' : 'and',
)

const headLine = computed(() =>
  [t(`${T}.patterns.${draft.value.pattern}.label`), scenarioName(draft.value.riskScenarioID)].join(
    ' · ',
  ),
)

const siblingLine = computed(() => {
  const d = draft.value
  if (!d.riskScenarioID) return t(`${T}.fields.scenarioHint`)
  const n = items.value.filter(r => r.riskScenarioID === d.riskScenarioID && r.id !== d.id).length
  return n ? t(`${T}.siblings`, { count: n }, n) : t(`${T}.onlyRule`)
})

const scenarioOptions = computed(() => [
  { value: NONE, label: t(`${T}.chooseScenario`) },
  ...scenarios.value.map(s => ({ value: s.id, label: scenarioLabel(s) })),
])

const statusOptions = computed(() =>
  STATUSES.map(key => ({ key, label: t(`${T}.statuses.${key}`) })),
)

const unitOptions = computed(() =>
  UNITS.map(value => ({ value, label: t(`${T}.unitNames.${value}`) })),
)

const eventOptions = computed(() => {
  const groups = eventGroups(catalogue.value)
  // An event the catalogue no longer holds still shows as chosen.
  const known = new Set(groups.flatMap(g => g.items.map(i => i.value)))
  const missing = (draft.value?.steps || []).map(s => s.event).filter(e => e && !known.has(e))
  return missing.length
    ? [
        {
          key: 'missing',
          label: t(`${T}.steps.unknown`),
          items: [...new Set(missing)].map(value => ({
            value,
            label: eventLabel(value, titles.value),
            log: '',
            category: '',
          })),
        },
        ...groups,
      ]
    : groups
})

// Whether a step names something the version no longer holds.
const targetGone = st => !!st.target && !!held.value && !held.value.has(targetID(st.target))

const targetOptions = st => {
  const kind = targetKind(st.event)
  const noun = kind === MODULE_RESOURCE ? 'module' : 'enforcement'
  const any = { value: NONE, label: t(`${T}.steps.any.${noun}`) }
  const gone = targetGone(st) ? [{ value: st.target, label: t(`${T}.steps.gone.${noun}`) }] : []
  if (kind === MODULE_RESOURCE) {
    return [
      any,
      ...gone,
      ...modules.value.map(m => ({ value: `${kind}/${m.id}`, label: m.name || m.id })),
    ]
  }
  return [
    any,
    ...gone,
    ...enforcements.value.map(e => ({
      value: `${kind}/${e.id}`,
      label: e.title || t(`${T}.untitledEnforcement`),
    })),
  ]
}

// Which of a record event's conditions it shows: a field for one that writes
// values, a record for one about a single record.
const fieldEvent = st => takesField({ ...st, target: `${MODULE_RESOURCE}/` })
const recordEvent = st => takesRecord({ ...st, target: `${MODULE_RESOURCE}/` })

const fieldOptions = st => {
  const list = fields.value[targetID(st.target)] || []
  const gone =
    st.field && !list.some(f => f.name === st.field) ? [{ name: st.field, label: st.field }] : []
  return [
    { value: NONE, label: t(`${T}.steps.anyField`) },
    ...[...gone, ...list].map(f => ({ value: f.name, label: f.label })),
  ]
}

const targetNote = st => {
  const kind = targetKind(st.event) === MODULE_RESOURCE ? 'module' : 'enforcement'
  if (targetGone(st)) return t(`${T}.steps.goneNote.${kind}`)
  const narrows = kind === 'module' && (fieldEvent(st) || recordEvent(st))
  if (!st.target) return t(`${T}.steps.anyNote.${narrows ? 'moduleNarrowed' : kind}`)
  if (narrows && (st.field || st.recordID)) {
    const vars = { target: targetName(st.target), field: fieldLabel(st), record: st.recordID }
    const which = st.field && st.recordID ? 'recordField' : st.field ? 'field' : 'record'
    return t(`${T}.steps.conditionNote.${which}`, vars)
  }
  return t(`${T}.steps.targetNote.${narrows ? 'moduleNarrowable' : kind}`, {
    target: targetName(st.target),
  })
}

const pickPattern = p => {
  draft.value.pattern = p
  draft.value.steps = stepsForPattern(draft.value.steps, p)
  if (PATTERNS[p].window && !draft.value.windowN) draft.value.windowN = 24
  if (PATTERNS[p].count && draft.value.count < 2) draft.value.count = 2
}

const removeStep = i => {
  draft.value.steps = draft.value.steps.filter((_, n) => n !== i)
}

const remove = () =>
  confirmDelete({
    header: t(`${T}.deleteHeader`),
    message: t(`${T}.deleteConfirm`, { name: draft.value.name || t(`${T}.untitled`) }),
    onConfirm: async () => {
      try {
        await records.destroy(draft.value.id)
        saving.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })
</script>
