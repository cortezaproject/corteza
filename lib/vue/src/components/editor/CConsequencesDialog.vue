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
        :data-test-id="`consequences-change-${c.field || 'module'}`"
      >
        <h3
          v-if="changes.length > 1 || action === 'save'"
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

          <CInputChoices
            v-if="keepable"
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
              <span class="font-medium whitespace-normal break-words">{{ u.name }}</span>
              <span v-if="u.places > 1" class="text-sm text-muted-color">
                {{ t('general.editor.consequences.places', { count: u.places }, u.places) }}
              </span>
              <CPill class="ml-auto" :tone="u.mention ? 'neutral' : 'attention'">
                {{
                  t(
                    u.mention
                      ? 'general.editor.consequences.mayUse'
                      : 'general.editor.consequences.fixByHand',
                  )
                }}
              </CPill>
            </li>
          </ul>
        </div>
      </section>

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
          :severity="going.length ? 'danger' : undefined"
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

// What a module save or delete costs, as the server's consequences report it:
// per dropped field, or for the module, the records holding values that go
// and every configuration using what goes. Each change that loses values
// needs an explicit choice; one still used asks a second time, in place,
// before it goes.
// Nothing here saves: confirm hands back the fields to keep, if any.
export interface ModuleConsequenceUse {
  resourceType: string
  resourceID: string
  name: string
  path?: string
  form: string
}

export interface ModuleConsequence {
  kind: 'fieldDeleted' | 'moduleDeleted'
  fieldID?: string
  field?: string
  label?: string
  records: number
  liveRecords: number
  uses: ModuleConsequenceUse[]
}

const props = withDefaults(
  defineProps<{
    visible: boolean
    title: string
    changes: ModuleConsequence[]
    /** Whether a field may be kept instead of dropped, the rest still saving. */
    keepable?: boolean
    /** What the confirm does: delete the field or module, or save the module. */
    action?: 'delete' | 'save'
    busy?: boolean
  }>(),
  { keepable: false, action: 'delete', busy: false },
)

const emit = defineEmits<{
  discard: []
  confirm: [kept: string[]]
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

const keyOf = (c: ModuleConsequence) => c.fieldID || 'module'

const holdsData = (c: ModuleConsequence) => c.records + c.liveRecords > 0

// The choice made for each change that loses values: drop or keep.
const choice = reactive<Record<string, '' | 'drop' | 'keep'>>({})

const keepOptions = computed(() =>
  (['drop', 'keep'] as const).map(value => ({
    value,
    label: t(`general.editor.consequences.${value}`),
    testId: `consequences-${value}`,
  })),
)

// Whether the dialog is asking once more before breaking what uses it.
const asking = ref(false)

watch(
  () => [props.visible, props.changes] as const,
  () => {
    asking.value = false
    for (const k of Object.keys(choice)) delete choice[k]
    for (const c of props.changes) choice[keyOf(c)] = ''
  },
  { immediate: true },
)

// A changed choice changes what breaks, so it asks afresh.
watch(choice, () => (asking.value = false))

const ready = computed(() => props.changes.every(c => !holdsData(c) || !!choice[keyOf(c)]))

// The changes that go ahead.
const going = computed(() => props.changes.filter(c => choice[keyOf(c)] !== 'keep'))

const brokenUses = computed(() => going.value.reduce((n, c) => n + c.uses.length, 0))

const primaryLabel = computed(() => {
  const base = going.value.length ? props.action : 'save'
  return t(`general.editor.consequences.${base}${brokenUses.value ? 'Anyway' : ''}`)
})

const changeTitle = (c: ModuleConsequence) =>
  c.kind === 'moduleDeleted'
    ? t('general.editor.consequences.module')
    : t('general.editor.consequences.field', { label: c.label || c.field })

const recordsLine = (c: ModuleConsequence, count: number, which: string) => {
  const key = `general.editor.consequences.${which}${c.kind === 'moduleDeleted' ? 'Module' : ''}`
  return t(key, { count }, count)
}

const kindLabel = (resourceType: string) => {
  const kind = resourceType.replace(/^corteza::/, '')
  return KINDS.includes(kind)
    ? t(`general.editor.consequences.kinds.${kind.replace(':', '.')}`)
    : kind
}

// The uses of a change, one per configuration, with how many places in it.
const holders = (c: ModuleConsequence) => {
  const out = new Map<
    string,
    { key: string; resourceType: string; name: string; places: number; mention: boolean }
  >()
  for (const u of c.uses) {
    const key = `${u.resourceType}/${u.resourceID}`
    const h = out.get(key) || {
      key,
      resourceType: u.resourceType,
      name: u.name,
      places: 0,
      mention: true,
    }
    h.places++
    h.mention = h.mention && u.form === 'mention'
    out.set(key, h)
  }
  return [...out.values()]
}

const kept = () => props.changes.filter(c => choice[keyOf(c)] === 'keep').map(keyOf)

function onConfirm() {
  if (brokenUses.value && !asking.value) {
    asking.value = true
    return
  }

  emit('confirm', kept())
}

// Escape or a backdrop click discards: nothing was decided.
function onVisible(v: boolean) {
  if (!v) emit('discard')
}
</script>
