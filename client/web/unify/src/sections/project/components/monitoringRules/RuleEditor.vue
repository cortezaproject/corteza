<template>
  <div v-if="draft" class="flex flex-col" data-test-id="mr-panel">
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
      :icon="ownOver(draft, RULE).icon"
      :tint="ownOver(draft, RULE).hue"
      :back-label="$t(`${T}.back`)"
      :delete-label="$t(`${T}.delete`)"
      :deletable="!!draft.id && itemDeletable"
      :editable="itemEditable"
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
      <template v-if="itemEditable && draft.id" #actions>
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

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{
        $t(`project.console.panel.readOnlyItem.monitoringRule${itemDeletable ? '' : 'NoDelete'}`)
      }}
    </ReadOnlyNotice>

    <PanelBody v-if="tab === 'actions'" role="tabpanel" class="flex flex-col gap-4">
      <RuleActions
        v-model="draft.actions"
        :rule-name="draft.name"
        :editable="itemEditable"
        :not-current-note="notCurrentNote"
        :members="members"
        :scenario-label="draft.riskScenarioID ? scenarioName(draft.riskScenarioID) : ''"
        :system-label="systemLabel"
      />
    </PanelBody>

    <PanelBody v-else role="tabpanel" aside-first class="flex flex-col gap-4">
      <template #aside>
        <CPanel data-test-id="mr-settings">
          <CFormGroup input-id="mr-name" :label="$t(`${T}.fields.name`)">
            <InputText
              id="mr-name"
              v-model="draft.name"
              :placeholder="$t(`${T}.fields.namePlaceholder`)"
              :disabled="!itemEditable"
              data-test-id="mr-name"
            />
          </CFormGroup>
          <ItemTileInput
            :icon="draft.icon"
            :color="draft.color"
            :disabled="!itemEditable"
            test-id="mr"
            @update:icon="draft.icon = $event || ''"
            @update:color="draft.color = $event || ''"
          />

          <CFormGroup input-id="mr-scenario" :label="$t(`${T}.fields.scenario`)">
            <CInputSelect
              :model-value="draft.riskScenarioID || NONE"
              input-id="mr-scenario"
              :options="scenarioOptions"
              option-label="label"
              option-value="value"
              :disabled="!itemEditable"
              data-test-id="mr-scenario"
              @update:model-value="draft.riskScenarioID = unNone($event)"
            />
            <template #description>
              <span data-test-id="mr-scenario-siblings">{{ siblingLine }}</span>
            </template>
          </CFormGroup>

          <CFormGroup :label="$t(`${T}.fields.status`)">
            <CSegmented
              option-value="key"
              v-model="draft.status"
              :options="statusOptions"
              :disabled="!itemEditable"
              fluid
              test-id="mr-state"
            />
            <template #description>{{ $t(`${T}.statusHints.${draft.status}`) }}</template>
          </CFormGroup>

          <CFormGroup input-id="mr-notes" :label="$t(`${T}.fields.notes`)">
            <MarkdownTextarea
              id="mr-notes"
              v-model="draft.notes"
              rows="3"
              auto-resize
              :placeholder="$t(`${T}.fields.notesPlaceholder`)"
              :disabled="!itemEditable"
              data-test-id="mr-notes"
            />
          </CFormGroup>

          <CFormGroup input-id="mr-owner" :label="$t(`${T}.fields.owner`)">
            <CInputUser
              :placeholder="$t('project.console.panel.noOwner')"
              v-model="draft.ownerID"
              input-id="mr-owner"
              :users="members.map(m => m.id)"
              :disabled="!itemEditable"
              data-test-id="mr-owner"
            />
          </CFormGroup>

          <div
            v-if="draft.id"
            class="border-t border-surface pt-3 text-xs text-muted-color"
            data-test-id="mr-updated"
          >
            {{ updatedLine(draft) }}
          </div>
        </CPanel>
      </template>

      <CPanel
        :title="$t(`${T}.pattern.title`)"
        :description="$t(`${T}.pattern.hint`)"
        data-test-id="mr-pattern"
      >
        <div class="flex flex-col gap-2" role="radiogroup">
          <template v-for="g in PATTERN_GROUPS" :key="g.key">
            <span
              class="pt-1 first:pt-0 text-item-title"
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
                :disabled="!itemEditable"
                class="w-full rounded-lg border px-3.5 py-3 text-start transition-colors disabled:cursor-default"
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
                <span class="block mt-0.5 text-caption">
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
                :disabled="!itemEditable"
                input-class="w-20"
                data-test-id="mr-window"
              />
              <CInputSelect
                v-model="draft.windowUnit"
                :options="unitOptions"
                option-label="label"
                option-value="value"
                :disabled="!itemEditable"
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
              :disabled="!itemEditable"
              input-class="w-20"
              data-test-id="mr-count"
            />
            <template #description>{{ $t(`${T}.fields.countHint`) }}</template>
          </CFormGroup>
        </div>
      </CPanel>

      <RuleSteps v-model="draft.steps" :pattern="draft.pattern" />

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
        <span class="text-body" data-test-id="mr-summary-text">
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
import ItemTileInput from '@/components/ItemTileInput.vue'
import { ownOver } from '@/utils/itemNav'
import { components, hue, resourceKind, usePresence } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  blankRule,
  PATTERN_GROUPS,
  PATTERNS,
  RULE_RESOURCE,
  ruleSnapshot,
  STATUS_TONE,
  STATUSES,
  stepsForPattern,
  UNITS,
} from '../../config/monitoringRules'
import { usePanelSave } from '../../composables/usePanelSave'
import { useConsoleStore } from '../../stores/console'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import StatusPill from '../StatusPill.vue'
import RuleActions from './RuleActions.vue'
import RuleFirings from './RuleFirings.vue'
import RuleSteps from './RuleSteps.vue'
import { NONE, T, unNone, useRuleRegisterContext } from './useRuleRegister'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

// One monitoring rule in a panel: its scenario and state, the pattern and its
// period, the events it is made of, and what it watches for in words; beside
// the rule, the requests it files in Manage when it fires.
const { CInputSelect, CInputUser, CPanel, CSaveConflictDialog, CSegmented } = components

const RULE = resourceKind('system:project-monitoring-rule')
const BLUE = hue('blue')

const { t } = useI18n()
const $toast = inject('$toast', null)
const {
  project,
  projectID,
  members,
  editable,
  records,
  items,
  loading,
  scenarios,
  systems,
  openId,
  replace,
  close,
  filter,
  startEvent,
  duplicate,
  remove: removeRule,
  scenarioLabel,
  scenarioName,
  scenarioSystems,
  summary,
  firesLine,
  updatedLine,
} = useRuleRegisterContext()

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

// The open rule changes, and goes, only as far as the server lets the person:
// its own canUpdate and canDelete; a new one is the register's to create.
const itemEditable = computed(() => editable.value && (!original.value || original.value.canUpdate))
const itemDeletable = computed(() => editable.value && !!original.value?.canDelete)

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
  editable: itemEditable,
  snapshot: ruleSnapshot,
  write: (d, opts) => records.save(d, opts),
  // The actions come back with the IDs the server gave the new ones.
  meta: ['id', 'fires', 'createdAt', 'updatedAt', 'actions'],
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

// The live version's rule files live requests, the draft's test ones; an
// archived version's files nothing when it fires.
const store = useConsoleStore()
const shownState = computed(
  () => store.versionsFor(project.value).find(v => v.id === projectID.value)?.state || '',
)
const notCurrentNote = computed(() =>
  shownState.value === 'draft' || shownState.value === 'archive'
    ? t(`project.console.monitoringRules.actions.files.${shownState.value}`)
    : '',
)

// The AI system a filed request inherits: the scenario's, when it is linked
// to exactly one.
const systemLabel = computed(() => {
  const ids = scenarioSystems(draft.value?.riskScenarioID)
  if (ids.length > 1)
    return t('project.console.monitoringRules.actions.inherited.several', { count: ids.length })
  if (!ids.length) return ''
  return systems.value.find(s => s.id === ids[0])?.name || t(`${T}.untitledSystem`)
})

const shape = computed(() => PATTERNS[draft.value?.pattern] || PATTERNS.single)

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

const pickPattern = p => {
  draft.value.pattern = p
  draft.value.steps = stepsForPattern(draft.value.steps, p)
  if (PATTERNS[p].window && !draft.value.windowN) draft.value.windowN = 24
  if (PATTERNS[p].count && draft.value.count < 2) draft.value.count = 2
}

const remove = () =>
  removeRule(draft.value, () => {
    saving.reset()
    close()
  })
</script>
