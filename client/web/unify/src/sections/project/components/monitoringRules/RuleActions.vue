<template>
  <section :class="CARD" data-test-id="mr-actions">
    <PartHeading
      :title="$t(`${A}.title`)"
      :text="$t(`${A}.${actions.length ? 'lead' : 'leadNone'}`)"
    />

    <p
      v-if="notCurrentNote"
      class="text-sm text-muted-color whitespace-normal break-words"
      data-test-id="mr-actions-not-current"
    >
      {{ notCurrentNote }}
    </p>

    <div v-if="editable" class="flex flex-wrap gap-2">
      <Button
        v-for="type in ACTION_TYPES"
        :key="type"
        :label="$t(`${A}.add.${type}`)"
        :icon="sectionOf(type).icon"
        size="small"
        severity="secondary"
        outlined
        :data-test-id="`mr-action-add-${type}`"
        @click="add(type)"
      />
    </div>

    <p v-if="!actions.length" class="text-sm text-muted-color" data-test-id="mr-actions-none">
      {{ $t(`${A}.${editable ? 'none' : 'noneReadOnly'}`) }}
    </p>

    <div
      v-for="(a, i) in actions"
      :key="a.id"
      class="rounded-lg border border-surface"
      :data-test-id="`mr-action-${i}`"
    >
      <div class="flex items-start gap-2 p-3">
        <button
          type="button"
          class="flex-1 min-w-0 flex items-start gap-3 text-left"
          :aria-expanded="!!opened[a.id]"
          :title="$t(`${A}.toggle`)"
          :data-test-id="`mr-action-toggle-${i}`"
          @click="opened[a.id] = !opened[a.id]"
        >
          <span
            class="shrink-0 grid place-items-center w-8 h-8 rounded-lg ring-1"
            :class="[tint(a).bg, tint(a).ring, tint(a).text]"
          >
            <i :class="sectionOf(a.type).icon" />
          </span>
          <span class="flex-1 min-w-0 flex flex-col gap-0.5">
            <span class="text-sm font-semibold text-color whitespace-normal break-words">
              {{ a.title.trim() || $t(`${A}.untitled`) }}
            </span>
            <span class="text-xs text-muted-color">{{ indexLabel(a, i) }}</span>
            <span
              v-if="!opened[a.id]"
              class="text-xs text-muted-color whitespace-normal break-words"
              :data-test-id="`mr-action-summary-${i}`"
            >
              {{ summary(a) }}
            </span>
          </span>
          <i
            class="pi shrink-0 self-center text-xs text-muted-color"
            :class="opened[a.id] ? 'pi-chevron-up' : 'pi-chevron-down'"
          />
        </button>
        <template v-if="editable">
          <Button
            :label="$t(`${A}.duplicate`)"
            icon="pi pi-copy"
            size="small"
            severity="secondary"
            outlined
            :data-test-id="`mr-action-duplicate-${i}`"
            @click="duplicate(i)"
          />
          <Button
            v-tooltip.top="$t(`${A}.remove`)"
            icon="pi pi-times"
            size="small"
            severity="danger"
            text
            :aria-label="$t(`${A}.remove`)"
            :data-test-id="`mr-action-remove-${i}`"
            @click="remove(i)"
          />
        </template>
      </div>

      <div v-if="opened[a.id]" class="border-t border-surface p-3 flex flex-col gap-4">
        <div :class="GRID">
          <CFormGroup :label="$t(`${A}.when`)">
            <span class="text-sm font-semibold text-color">{{ $t(`${A}.whenImmediately`) }}</span>
            <template #description>{{ $t(`${A}.whenNote`) }}</template>
          </CFormGroup>
          <CFormGroup :input-id="`mr-action-${i}-priority`" :label="$t(`${A}.fields.priority`)">
            <Select
              :model-value="a.priority"
              :input-id="`mr-action-${i}-priority`"
              :options="priorityOptions"
              option-label="label"
              option-value="value"
              :disabled="!editable"
              :data-test-id="`mr-action-${i}-priority`"
              @update:model-value="set(i, { priority: $event })"
            />
          </CFormGroup>
        </div>

        <div :class="GRID">
          <div class="flex flex-col gap-1" :data-test-id="`mr-action-${i}-scenario`">
            <span :class="LABEL">{{ $t(`${A}.inherited.scenario`) }}</span>
            <span class="text-sm text-color whitespace-normal break-words">
              {{ scenarioLabel || $t(`${A}.inherited.none`) }}
            </span>
            <span class="text-xs text-muted-color">{{ $t(`${A}.inherited.scenarioNote`) }}</span>
          </div>
          <div class="flex flex-col gap-1" :data-test-id="`mr-action-${i}-system`">
            <span :class="LABEL">{{ $t(`${A}.inherited.system`) }}</span>
            <span class="text-sm text-color whitespace-normal break-words">
              {{ systemLabel || $t(`${A}.inherited.none`) }}
            </span>
            <span class="text-xs text-muted-color">{{ $t(`${A}.inherited.systemNote`) }}</span>
          </div>
        </div>

        <div class="flex flex-col gap-3">
          <CFormGroup :input-id="`mr-action-${i}-title`" :label="$t(`${A}.fields.title`)">
            <InputText
              :id="`mr-action-${i}-title`"
              :model-value="a.title"
              :placeholder="$t(`${A}.fields.titlePlaceholder`)"
              :disabled="!editable"
              :data-test-id="`mr-action-${i}-title`"
              @update:model-value="set(i, { title: $event })"
            />
          </CFormGroup>
          <CFormGroup
            :input-id="`mr-action-${i}-description`"
            :label="$t(`${A}.fields.description`)"
          >
            <Textarea
              :id="`mr-action-${i}-description`"
              :model-value="a.description"
              rows="3"
              auto-resize
              :placeholder="$t(`${A}.fields.descriptionPlaceholder`)"
              :disabled="!editable"
              :data-test-id="`mr-action-${i}-description`"
              @update:model-value="set(i, { description: $event })"
            />
          </CFormGroup>
        </div>

        <div class="flex flex-col gap-3 border-t border-surface pt-3">
          <div class="flex flex-wrap items-center gap-2">
            <span :class="LABEL" class="flex-1">{{ $t(`${A}.record`) }}</span>
            <Button
              v-if="advancedFieldCount(a.type, true)"
              :label="
                allFields[a.id]
                  ? $t(`${A}.commonOnly`)
                  : $t(`${A}.allFields`, { count: advancedFieldCount(a.type, true) })
              "
              severity="secondary"
              text
              size="small"
              :data-test-id="`mr-action-${i}-all`"
              @click="allFields[a.id] = !allFields[a.id]"
            />
          </div>
          <span class="text-xs text-muted-color">{{ $t(`${A}.recordNote`) }}</span>
          <div :class="GRID" class="gap-y-3">
            <RequestFieldGroups
              :model-value="a.fields"
              :type="a.type"
              :show-all="!!allFields[a.id]"
              :editable="editable"
              template
              :id-prefix="`mr-action-${i}`"
              @update:model-value="set(i, { fields: $event })"
            />
          </div>
        </div>

        <div :class="GRID" class="border-t border-surface pt-3">
          <CFormGroup :input-id="`mr-action-${i}-assignee`" :label="$t(`${A}.assignee`)">
            <OwnerSelect
              :model-value="a.assigneeID"
              :input-id="`mr-action-${i}-assignee`"
              :members="members"
              :placeholder="$t('project.console.requests.unassigned')"
              :disabled="!editable"
              :test-id="`mr-action-${i}-assignee`"
              @update:model-value="set(i, { assigneeID: $event })"
            />
            <template #description>{{ $t(`${A}.assigneeNote`) }}</template>
          </CFormGroup>
        </div>

        <div class="flex flex-col gap-3 border-t border-surface pt-3">
          <span :class="LABEL">{{ $t(`${A}.notify`) }}</span>
          <div :class="GRID">
            <CFormGroup :input-id="`mr-action-${i}-users`" :label="$t(`${A}.notifyUsers`)">
              <MultiSelect
                :model-value="a.notifyUserIDs"
                :input-id="`mr-action-${i}-users`"
                :options="userOptions(a)"
                option-label="label"
                option-value="value"
                display="chip"
                filter
                :placeholder="$t(`${A}.notifyUsersPlaceholder`)"
                :disabled="!editable"
                :pt="WRAP"
                :data-test-id="`mr-action-${i}-users`"
                @update:model-value="set(i, { notifyUserIDs: $event || [] })"
              />
            </CFormGroup>
            <CFormGroup :input-id="`mr-action-${i}-roles`" :label="$t(`${A}.notifyRoles`)">
              <MultiSelect
                :model-value="a.notifyRoles"
                :input-id="`mr-action-${i}-roles`"
                :options="roleOptions"
                option-label="label"
                option-value="value"
                display="chip"
                :placeholder="$t(`${A}.notifyRolesPlaceholder`)"
                :disabled="!editable"
                :pt="WRAP"
                :data-test-id="`mr-action-${i}-roles`"
                @update:model-value="set(i, { notifyRoles: $event || [] })"
              />
            </CFormGroup>
          </div>
          <CFormGroup :input-id="`mr-action-${i}-message`" :label="$t(`${A}.message`)">
            <Textarea
              :id="`mr-action-${i}-message`"
              :model-value="a.message"
              rows="2"
              auto-resize
              :placeholder="$t(`${A}.messagePlaceholder`)"
              :disabled="!editable"
              :data-test-id="`mr-action-${i}-message`"
              @update:model-value="set(i, { message: $event })"
            />
            <template #description>{{ $t(`${A}.notifyNote`) }}</template>
          </CFormGroup>
        </div>

        <div
          v-if="mayFile"
          class="flex flex-wrap items-center gap-3 border-t border-surface pt-3"
          :data-test-id="`mr-action-${i}-file`"
        >
          <Button
            :label="$t(`${A}.create`)"
            icon="pi pi-send"
            size="small"
            :disabled="!fileable(a) || filing === a.id"
            :loading="filing === a.id"
            :data-test-id="`mr-action-${i}-create`"
            @click="file(a)"
          />
          <span
            v-if="filed[a.id]"
            class="flex flex-wrap items-center gap-2 text-sm font-semibold text-color"
            :data-test-id="`mr-action-${i}-created`"
          >
            <i class="pi pi-check-circle text-green-600 dark:text-green-400" />
            {{ createdLine(a) }}
            <RouterLink
              :to="ticketRoute(a, filed[a.id].id)"
              class="font-semibold text-primary hover:underline"
              :data-test-id="`mr-action-${i}-created-open`"
            >
              {{ $t(`${A}.openCreated`) }}
            </RouterLink>
          </span>
          <span v-else class="text-xs text-muted-color whitespace-normal break-words">
            {{ $t(`${A}.${fileable(a) ? 'createHint' : 'createSaveFirst'}`) }}
          </span>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed, inject, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { advancedFieldCount, PRIORITIES, requestFromApi, typeSection } from '../../config/requests'
import {
  ACTION_TYPES,
  blankAction,
  duplicateAction,
  NOTIFY_ROLES,
  recipientCount,
} from '../../config/ruleActions'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import OwnerSelect from '../shared/OwnerSelect.vue'
import PartHeading from '../shared/PartHeading.vue'
import RequestFieldGroups from '../requests/RequestFieldGroups.vue'

// A monitoring rule's Related Actions: the Manage requests it files each time
// it fires, each a collapsible template — what it is called, the canonical
// fields of its type, who it is assigned to and who is told. The scenario and
// AI system come from the rule. Whoever may raise one in Manage files a saved
// action at once, without a firing, on the Current version only.
const props = defineProps({
  modelValue: { type: Array, default: () => [] },
  project: { type: Object, required: true },
  // The rule as saved: an action is filed from it, so only a saved one is.
  rule: { type: Object, default: null },
  ruleName: { type: String, default: '' },
  dirty: { type: Boolean, default: false },
  editable: { type: Boolean, default: false },
  mayFile: { type: Boolean, default: false },
  // Set off the Current version, where the rule files nothing.
  notCurrentNote: { type: String, default: '' },
  members: { type: Array, default: () => [] },
  scenarioLabel: { type: String, default: '' },
  systemLabel: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue'])

const A = 'project.console.monitoringRules.actions'
const CARD = 'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'
const GRID =
  'grid gap-x-4 gap-y-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,240px),1fr))]'
const WRAP = { option: { class: 'whitespace-normal break-words' } }

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const route = useRoute()
const store = useConsoleStore()

const actions = computed(() => props.modelValue || [])

const opened = reactive({})
const allFields = reactive({})
const filed = reactive({})
const filing = ref('')

// The Manage section an action's type files into, with its icon and hue.
const MANAGE = stageByKey('manage').sections
const sectionOf = type => MANAGE.find(s => s.key === typeSection(type)) || MANAGE[0]
const tint = a => hue(sectionOf(a.type).hue)
const sectionLabel = type => t(sectionOf(type).labelKey)

const indexLabel = (a, i) => t(`${A}.index`, { n: i + 1, section: sectionLabel(a.type) })

const summary = a => {
  const n = recipientCount(a)
  return [
    a.title.trim() || t(`${A}.untitled`),
    t(`${A}.immediately`),
    t(`${A}.notifies`, { count: n }, n),
  ].join(' · ')
}

const priorityOptions = computed(() =>
  PRIORITIES.map(value => ({ value, label: t(`project.console.requests.priorities.${value}`) })),
)

const roleOptions = computed(() =>
  NOTIFY_ROLES.map(value => ({ value, label: t(`project.roles.${value}.label`) })),
)

// The chain's members, and anyone the action still names who no longer is.
const userOptions = a => [
  ...props.members.map(m => ({ value: m.id, label: m.name })),
  ...a.notifyUserIDs
    .filter(id => !props.members.some(m => m.id === id))
    .map(value => ({ value, label: t(`${A}.formerMember`) })),
]

const update = list => emit('update:modelValue', list)
const set = (i, patch) => update(actions.value.map((a, n) => (n === i ? { ...a, ...patch } : a)))

const add = type => {
  const a = blankAction(type, props.ruleName.trim())
  opened[a.id] = true
  update([...actions.value, a])
}

const duplicate = i => {
  const a = duplicateAction(actions.value[i])
  opened[a.id] = true
  update([...actions.value.slice(0, i + 1), a, ...actions.value.slice(i + 1)])
}

const remove = i => update(actions.value.filter((_, n) => n !== i))

// --- filing by hand ----------------------------------------------------------

const fileable = a =>
  !props.dirty && !!props.rule?.id && (props.rule.actions || []).some(s => s.id === a.id)

async function file(a) {
  filing.value = a.id
  try {
    const raw = await $SystemAPI.projectMonitoringRuleFileAction({
      projectID: String(props.project.projectID),
      projectMonitoringRuleID: props.rule.id,
      actionID: a.id,
    })
    const req = requestFromApi(raw)
    filed[a.id] = { id: req.id, ref: req.ref }
    store.loadManageCounts(props.project)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${A}.createFailed`))(err)
  } finally {
    filing.value = ''
  }
}

const createdLine = a => t(`${A}.created`, { ref: filed[a.id].ref, section: sectionLabel(a.type) })

const ticketRoute = (a, id) => ({
  name: 'project.stage',
  params: { ...route.params, stage: 'manage', section: typeSection(a.type) },
  query: { panel: id },
})
</script>
