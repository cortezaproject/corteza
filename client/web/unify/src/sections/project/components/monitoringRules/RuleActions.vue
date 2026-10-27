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
        :class="addClass(type)"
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

        <CFormGroup :label="$t(`${A}.repeat`)">
          <SelectButton
            :model-value="a.everyFiring"
            :options="repeatOptions"
            option-label="label"
            option-value="value"
            :allow-empty="false"
            :disabled="!editable"
            :aria-label="$t(`${A}.repeat`)"
            :data-test-id="`mr-action-${i}-repeat`"
            @update:model-value="set(i, { everyFiring: $event })"
          />
          <template #description>
            {{ $t(`${A}.repeatNote.${a.everyFiring ? 'every' : 'fold'}`) }}
          </template>
        </CFormGroup>

        <div :class="GRID">
          <CFormGroup :input-id="`mr-action-${i}-due`" :label="$t(`${A}.due`)">
            <div class="flex flex-wrap gap-2">
              <div class="w-28 shrink-0">
                <InputNumber
                  :model-value="a.dueN"
                  :input-id="`mr-action-${i}-due`"
                  :min="1"
                  :max="DUE_MAX"
                  :placeholder="$t(`${A}.dueNone`)"
                  :disabled="!editable"
                  fluid
                  :data-test-id="`mr-action-${i}-due`"
                  @update:model-value="set(i, { dueN: $event || null })"
                />
              </div>
              <Select
                :model-value="a.dueUnit"
                :options="dueUnitOptions"
                option-label="label"
                option-value="value"
                :disabled="!editable || !a.dueN"
                :aria-label="$t(`${A}.dueUnit`)"
                class="flex-1 min-w-40"
                :data-test-id="`mr-action-${i}-due-unit`"
                @update:model-value="set(i, { dueUnit: $event })"
              />
            </div>
            <template #description>{{ $t(`${A}.dueNote`) }}</template>
          </CFormGroup>
          <CFormGroup :input-id="`mr-action-${i}-tags`" :label="$t(`${A}.tags`)">
            <TagInput
              :model-value="a.tags"
              :placeholder="$t(`${A}.tagsPlaceholder`)"
              :disabled="!editable"
              :test-id="`mr-action-${i}-tags`"
              @update:model-value="set(i, { tags: $event || [] })"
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
          <div class="flex flex-col gap-1">
            <span :class="LABEL">{{ $t(`${A}.notifyBy`) }}</span>
            <div class="flex flex-wrap gap-x-6 gap-y-2">
              <label
                v-for="channel in NOTIFY_CHANNELS"
                :key="channel"
                class="inline-flex items-center gap-2 text-sm text-color"
              >
                <Checkbox
                  :model-value="a.notifyBy"
                  :value="channel"
                  :disabled="!editable || (a.notifyBy.length === 1 && a.notifyBy[0] === channel)"
                  :data-test-id="`mr-action-${i}-by-${channel}`"
                  @update:model-value="set(i, { notifyBy: $event || [] })"
                />
                {{ $t(`${A}.channels.${channel}`) }}
              </label>
            </div>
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
            <template #description>{{ notifyNote(a) }}</template>
          </CFormGroup>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { advancedFieldCount, PRIORITIES, typeSection } from '../../config/requests'
import {
  ACTION_TYPES,
  blankAction,
  DUE_MAX,
  DUE_UNITS,
  duplicateAction,
  NOTIFY_CHANNELS,
  NOTIFY_ROLES,
  recipientCount,
} from '../../config/ruleActions'
import { stageByKey } from '../../config/stages'
import OwnerSelect from '../shared/OwnerSelect.vue'
import PartHeading from '../shared/PartHeading.vue'
import RequestFieldGroups from '../requests/RequestFieldGroups.vue'
import TagInput from '../shared/TagInput.vue'

// A monitoring rule's Related Actions: the Manage requests it files when it
// fires, each a collapsible template — what it is called, the canonical
// fields of its type, who it is assigned to and who is told. The scenario and
// AI system come from the rule.
const props = defineProps({
  modelValue: { type: Array, default: () => [] },
  ruleName: { type: String, default: '' },
  editable: { type: Boolean, default: false },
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

const actions = computed(() => props.modelValue || [])

const opened = reactive({})
const allFields = reactive({})

// A save gives a new action the server's ID; it stays open under that one.
watch(
  () => actions.value.map(a => a.id),
  (ids, before) => {
    if (!before || ids.length !== before.length) return
    ids.forEach((id, i) => {
      const was = before[i]
      if (id === was) return
      for (const state of [opened, allFields]) {
        if (state[was]) state[id] = state[was]
        delete state[was]
      }
    })
  },
)

// The Manage section an action's type files into, with its icon and hue.
const MANAGE = stageByKey('manage').sections
const sectionOf = type => MANAGE.find(s => s.key === typeSection(type)) || MANAGE[0]
const tint = a => hue(sectionOf(a.type).hue)
// An add button in its section's hue, like the icon tile of the action it adds.
const addClass = type => {
  const h = hue(sectionOf(type).hue)
  return [h.bg, h.text, h.border]
}
const sectionLabel = type => t(sectionOf(type).labelKey)

const indexLabel = (a, i) => t(`${A}.index`, { n: i + 1, section: sectionLabel(a.type) })

const dueLabel = a => t(`${A}.dueUnits.${a.dueUnit}`, { count: a.dueN }, a.dueN)

const summary = a => {
  const n = recipientCount(a)
  return [
    a.title.trim() || t(`${A}.untitled`),
    t(`${A}.immediately`),
    a.dueN ? t(`${A}.dueIn`, { due: dueLabel(a) }) : '',
    a.everyFiring ? t(`${A}.everyFiring`) : '',
    t(`${A}.notifies`, { count: n }, n),
  ]
    .filter(Boolean)
    .join(' · ')
}

const repeatOptions = computed(() => [
  { value: false, label: t(`${A}.repeats.fold`) },
  { value: true, label: t(`${A}.repeats.every`) },
])

const dueUnitOptions = computed(() =>
  DUE_UNITS.map(value => ({ value, label: t(`${A}.dueUnitAfter.${value}`) })),
)

// What the note under the message says of how the people are told.
const notifyNote = a => {
  const channels = NOTIFY_CHANNELS.filter(c => a.notifyBy.includes(c))
  return t(`${A}.notifyNote.${channels.join('_')}`)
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
</script>
