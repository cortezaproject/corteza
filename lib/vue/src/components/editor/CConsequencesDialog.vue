<template>
  <CDialog
    :visible="visible"
    :title="title"
    :closable="false"
    :draggable="false"
    size="md"
    data-test-id="consequences-dialog"
    @update:visible="onVisible"
  >
    <div class="flex flex-col gap-5">
      <section
        v-for="c in changes"
        :key="keyOf(c)"
        class="flex flex-col gap-3"
        :data-test-id="`consequences-change-${[c.field || 'module', c.option].filter(Boolean).join('-')}`"
      >
        <h3
          v-if="changes.length > 1 || action === 'save' || c.kind === 'optionRemoved'"
          class="m-0 text-base font-semibold whitespace-normal break-words"
        >
          {{ changeTitle(c) }}
        </h3>

        <div v-if="holdsData(c)" class="flex flex-col gap-2">
          <span class="text-xs font-semibold uppercase text-muted-color">
            {{ t('general.editor.consequences.data') }}
          </span>
          <p
            v-if="c.records"
            class="m-0 whitespace-normal break-words"
            data-test-id="consequences-records"
          >
            {{ recordsLine(c, c.records, 'records') }}
          </p>
          <p
            v-if="c.liveRecords"
            class="m-0 whitespace-normal break-words"
            data-test-id="consequences-live-records"
          >
            {{ recordsLine(c, c.liveRecords, 'liveRecords') }}
          </p>

          <template v-if="c.kind === 'optionRemoved'">
            <CInputChoices
              v-model="choice[keyOf(c)]"
              :options="optionChoices(c)"
              :input-id="`consequences-${keyOf(c)}`"
            />
            <CInputSelect
              v-if="choice[keyOf(c)] === 'move'"
              v-model="target[keyOf(c)]"
              :options="c.remaining || []"
              option-label="text"
              option-value="value"
              :aria-label="t('general.editor.consequences.moveTo')"
              data-test-id="consequences-move-to"
            />
          </template>
          <CInputChoices
            v-else-if="keepable"
            v-model="choice[keyOf(c)]"
            :options="keepOptions"
            :input-id="`consequences-${keyOf(c)}`"
          />
          <CCheckbox
            v-else
            :model-value="choice[keyOf(c)] === 'drop'"
            :label="t('general.editor.consequences.drop')"
            data-test-id="consequences-drop"
            @update:model-value="v => (choice[keyOf(c)] = v ? 'drop' : '')"
          />
        </div>

        <div v-if="c.uses.length" class="flex flex-col gap-2">
          <span class="text-xs font-semibold uppercase text-muted-color">
            {{ t('general.editor.consequences.usedBy', { count: holders(c).length }) }}
          </span>
          <ul class="m-0 p-0 list-none flex flex-col gap-2">
            <li
              v-for="u in holders(c)"
              :key="u.key"
              class="flex flex-wrap items-center gap-2"
              data-test-id="consequences-use"
            >
              <CTypeChip :resource="u.resourceType" :label="kindLabel(u.resourceType)" />
              <a
                v-if="u.href"
                :href="u.href"
                target="_blank"
                rel="noopener"
                class="group inline-flex items-baseline gap-1 min-w-0 text-primary font-medium"
                data-test-id="consequences-use-link"
              >
                <span class="group-hover:underline whitespace-normal break-words">
                  {{ u.name }}
                </span>
                <i class="pi pi-external-link text-xs" aria-hidden="true" />
              </a>
              <span v-else class="font-medium whitespace-normal break-words">{{ u.name }}</span>
              <span v-if="u.places > 1" class="text-sm text-muted-color">
                {{ t('general.editor.consequences.places', { count: u.places }, u.places) }}
              </span>
              <CPill
                class="ml-auto"
                :tone="u.fixed ? 'positive' : u.mention ? 'neutral' : 'attention'"
                data-test-id="consequences-use-state"
              >
                {{
                  t(
                    u.fixed
                      ? 'general.editor.consequences.fixed'
                      : u.mention
                        ? 'general.editor.consequences.mayUse'
                        : 'general.editor.consequences.fixByHand',
                  )
                }}
              </CPill>
            </li>
          </ul>
        </div>
      </section>

      <CCheckbox
        v-if="fixableUses"
        v-model="fix"
        :label="t('general.editor.consequences.fixUses', { count: fixableUses }, fixableUses)"
        data-test-id="consequences-fix"
      />

      <CNotice v-if="asking" tone="attention" data-test-id="consequences-still-broken">
        {{ t('general.editor.consequences.stillBroken', { count: brokenUses }, brokenUses) }}
      </CNotice>
    </div>

    <template #footer>
      <div class="flex flex-wrap justify-end gap-2 w-full">
        <Button
          v-if="asking"
          size="small"
          :label="t('general.editor.consequences.back')"
          severity="secondary"
          text
          :disabled="busy"
          data-test-id="consequences-back"
          @click="asking = false"
        />
        <Button
          v-else
          size="small"
          :label="t('general.editor.consequences.discard')"
          severity="secondary"
          text
          :disabled="busy"
          data-test-id="consequences-discard"
          @click="emit('discard')"
        />
        <Button
          size="small"
          :label="primaryLabel"
          :severity="costly ? 'danger' : undefined"
          :disabled="!ready"
          :loading="busy"
          data-test-id="consequences-confirm"
          @click="onConfirm"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import CDialog from '../dialog/CDialog.vue'
import CNotice from '../CNotice.vue'
import CPill from '../chip/CPill.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import CCheckbox from '../input/CCheckbox.vue'
import CInputChoices from '../input/CInputChoices.vue'
import CInputSelect from '../input/CInputSelect.vue'

// What a module save or delete costs, as the server's consequences report it:
// per dropped field, removed Select option, or for the module, the records
// holding values that go and every configuration using what goes. Each change
// that loses values needs an explicit choice: a field's values dropped or the
// field kept, an option's records moved to a kept option, cleared or the
// option kept. One still used asks a second time, in place, before it goes.
// The lists naming a dropped field, where the person may update them, can
// opt in to lose it, which fixes those uses.
// Each configuration's name links to where it is edited, in a new tab, when
// the screen says where that is.
// Nothing here saves: confirm hands back what to keep, where values move and
// whether to fix the lists.
export interface ModuleConsequenceUse {
  resourceType: string
  resourceID: string
  name: string
  path?: string
  form: string
  /** A list entry the save takes out when it fixes uses. */
  fixable?: boolean
  /** What the configuration is edited in: a layout's page, a trigger's workflow. */
  parentID?: string
}

export interface ModuleConsequence {
  kind: 'fieldDeleted' | 'moduleDeleted' | 'optionRemoved'
  fieldID?: string
  field?: string
  label?: string
  option?: string
  optionLabel?: string
  remaining?: { value: string; text: string }[]
  movedTo?: string
  records: number
  liveRecords: number
  uses: ModuleConsequenceUse[]
}

export interface ConsequencesChoice {
  /** The IDs of fields kept instead of dropped. */
  kept: string[]
  /** Removed options kept instead, by field ID. */
  keptOptions: Record<string, string[]>
  /** Where each field's removed options' values go, by field ID then option: another option, or "" to clear them. */
  moves: Record<string, Record<string, string>>
  /** Whether the save takes the dropped fields out of the lists naming them; left out when no list can. */
  fix?: boolean
}

const props = withDefaults(
  defineProps<{
    visible: boolean
    title: string
    changes: ModuleConsequence[]
    /** Whether a field may be kept instead of dropped, the rest still saving. */
    keepable?: boolean
    /** What the confirm does: delete the field or module, save the module, or apply a field's edit. */
    action?: 'delete' | 'save' | 'apply'
    busy?: boolean
    /** Where a use's configuration is edited, as a link; none leaves its name plain. */
    linkOf?: (use: ModuleConsequenceUse) => string | undefined
  }>(),
  { keepable: false, action: 'delete', busy: false },
)

const emit = defineEmits<{
  discard: []
  confirm: [choice: ConsequencesChoice]
}>()

const { t } = useI18n()

const KINDS = [
  'compose:page',
  'compose:page-layout',
  'compose:chart',
  'compose:module',
  'automation:ng-automation',
  'automation:workflow',
  'automation:trigger',
  'system:agent',
  'system:project-monitoring-rule',
  'system:project-sensitive-data',
]

const keyOf = (c: ModuleConsequence) =>
  c.kind === 'optionRemoved' ? `${c.fieldID}:${c.option}` : c.fieldID || 'module'

const holdsData = (c: ModuleConsequence) => c.records + c.liveRecords > 0

type Choice = '' | 'drop' | 'keep' | 'move' | 'clear'

// The choice made for each change that loses values, and for a removed
// option moved, the option it moves to.
const choice = reactive<Record<string, Choice>>({})
const target = reactive<Record<string, string>>({})

const optionChoices = (c: ModuleConsequence) =>
  [
    ...(c.remaining?.length ? ['move'] : []),
    'clear',
    ...(props.keepable ? ['keepOption'] : []),
  ].map(value => ({
    value: value === 'keepOption' ? 'keep' : value,
    label: t(`general.editor.consequences.${value}`),
    testId: `consequences-${value}`,
  }))

const keepOptions = computed(() =>
  (['drop', 'keep'] as const).map(value => ({
    value,
    label: t(`general.editor.consequences.${value}`),
    testId: `consequences-${value}`,
  })),
)

// Whether the dialog is asking once more before breaking what uses it.
const asking = ref(false)

// Whether the lists naming a dropped field lose it.
const fix = ref(false)

watch(
  () => [props.visible, props.changes] as const,
  () => {
    asking.value = false
    fix.value = false
    for (const k of Object.keys(choice)) delete choice[k]
    for (const k of Object.keys(target)) delete target[k]
    for (const c of props.changes) {
      const k = keyOf(c)
      choice[k] = ''
      if (c.kind !== 'optionRemoved') continue
      target[k] = c.movedTo || c.remaining?.[0]?.value || ''
      if (c.movedTo !== undefined) choice[k] = c.movedTo ? 'move' : 'clear'
    }
  },
  { immediate: true },
)

// A changed choice changes what breaks, so it asks afresh.
watch([choice, fix], () => (asking.value = false))

const ready = computed(() =>
  props.changes.every(c => {
    const k = keyOf(c)
    return !holdsData(c) || (!!choice[k] && (choice[k] !== 'move' || !!target[k]))
  }),
)

// The changes that go ahead.
const going = computed(() => props.changes.filter(c => choice[keyOf(c)] !== 'keep'))

// Whether a use is fixed by this save.
const fixed = (u: ModuleConsequenceUse) => fix.value && !!u.fixable

const fixableUses = computed(() =>
  going.value.reduce((n, c) => n + c.uses.filter(u => u.fixable).length, 0),
)

const brokenUses = computed(() =>
  going.value.reduce((n, c) => n + c.uses.filter(u => !fixed(u)).length, 0),
)

// Whether what goes ahead loses values or breaks a use; moving records to a
// kept option loses nothing.
const costly = computed(
  () => brokenUses.value > 0 || going.value.some(c => holdsData(c) && choice[keyOf(c)] !== 'move'),
)

const primaryLabel = computed(() => {
  const base = going.value.length || props.action === 'apply' ? props.action : 'save'
  return t(`general.editor.consequences.${base}${brokenUses.value ? 'Anyway' : ''}`)
})

const changeTitle = (c: ModuleConsequence) => {
  const label = c.label || c.field
  if (c.kind === 'moduleDeleted') return t('general.editor.consequences.module')
  if (c.kind === 'optionRemoved')
    return t('general.editor.consequences.option', { option: c.optionLabel || c.option, label })
  return t('general.editor.consequences.field', { label })
}

const RECORDS_SUFFIX = { moduleDeleted: 'Module', optionRemoved: 'Option', fieldDeleted: '' }

const recordsLine = (c: ModuleConsequence, count: number, which: string) =>
  t(`general.editor.consequences.${which}${RECORDS_SUFFIX[c.kind]}`, { count }, count)

const kindLabel = (resourceType: string) => {
  const kind = resourceType.replace(/^corteza::/, '')
  return KINDS.includes(kind)
    ? t(`general.editor.consequences.kinds.${kind.replace(':', '.')}`)
    : kind
}

// The uses of a change, one per configuration, with how many places in it;
// one is fixed when this save fixes every place.
const holders = (c: ModuleConsequence) => {
  const out = new Map<
    string,
    {
      key: string
      resourceType: string
      name: string
      places: number
      mention: boolean
      fixed: boolean
      href?: string
    }
  >()
  for (const u of c.uses) {
    const key = `${u.resourceType}/${u.resourceID}`
    const h = out.get(key) || {
      key,
      resourceType: u.resourceType,
      name: u.name,
      places: 0,
      mention: true,
      fixed: true,
      href: props.linkOf?.(u),
    }
    h.places++
    h.mention = h.mention && u.form === 'mention'
    h.fixed = h.fixed && fixed(u)
    out.set(key, h)
  }
  return [...out.values()]
}

function decided(): ConsequencesChoice {
  const out: ConsequencesChoice = {
    kept: [],
    keptOptions: {},
    moves: {},
    fix: fixableUses.value > 0 ? fix.value : undefined,
  }
  for (const c of props.changes) {
    const k = keyOf(c)
    const id = c.fieldID || ''
    if (c.kind === 'fieldDeleted' && choice[k] === 'keep') out.kept.push(id)
    if (c.kind !== 'optionRemoved' || !c.option) continue
    if (choice[k] === 'keep') {
      ;(out.keptOptions[id] ||= []).push(c.option)
    } else if (choice[k] === 'move' || choice[k] === 'clear') {
      ;(out.moves[id] ||= {})[c.option] = choice[k] === 'move' ? target[k] : ''
    }
  }
  return out
}

function onConfirm() {
  if (brokenUses.value && !asking.value) {
    asking.value = true
    return
  }

  emit('confirm', decided())
}

// Escape or a backdrop click discards: nothing was decided.
function onVisible(v: boolean) {
  if (!v) emit('discard')
}
</script>
