<template>
  <div class="flex flex-wrap items-center gap-1.5" data-input-label v-bind="$attrs">
    <CLabel
      v-for="d in selected"
      :key="d.key"
      :name="d.name"
      :color="d.color"
      :icon="d.icon"
      :removable="!disabled"
      :remove-label="t('general.resourceLabels.remove', { name: d.name })"
      @remove="toggle(d.key)"
    />
    <button
      v-if="!disabled"
      type="button"
      class="inline-flex items-center gap-1 rounded-full border border-dashed border-surface px-2.5 py-1 text-sm text-muted-color hover:text-color hover:border-primary focus-visible:outline-2"
      data-input-label-add
      @click="open"
    >
      <i class="pi pi-plus text-xs" aria-hidden="true" />
      {{ t('general.resourceLabels.add') }}
    </button>
    <span v-else-if="!selected.length" class="text-sm text-muted-color">
      {{ t('general.resourceLabels.none') }}
    </span>

    <Popover ref="popover" @show="focusSearch" @hide="reset">
      <div class="w-72 flex flex-col gap-2" data-input-label-popover>
        <template v-if="!creating">
          <IconField>
            <InputIcon class="pi pi-search" />
            <InputText
              v-model="query"
              :placeholder="t('general.resourceLabels.search')"
              size="small"
              fluid
              data-input-label-search
              @keydown.enter.prevent="onEnter"
            />
          </IconField>

          <ul
            class="flex flex-col max-h-64 overflow-y-auto"
            role="listbox"
            aria-multiselectable="true"
          >
            <li
              v-for="d in matches"
              :key="d.key"
              role="option"
              :aria-selected="isOn(d.key)"
              tabindex="0"
              class="flex items-center gap-2 rounded-md px-2 py-1.5 cursor-pointer hover:bg-emphasis focus-visible:outline-2"
              :class="{ 'bg-primary/10': isOn(d.key) }"
              :data-input-label-option="d.key"
              @click="toggle(d.key)"
              @keydown.enter.prevent="toggle(d.key)"
              @keydown.space.prevent="toggle(d.key)"
            >
              <i
                class="pi text-xs w-3"
                :class="isOn(d.key) ? 'pi-check text-primary' : ''"
                aria-hidden="true"
              />
              <CLabel :name="d.name" :color="d.color" :icon="d.icon" small />
              <span v-if="projectID" class="ms-auto text-xs text-muted-color whitespace-nowrap">
                {{
                  d.projectID && d.projectID !== '0'
                    ? t('general.resourceLabels.scope.project')
                    : t('general.resourceLabels.scope.global')
                }}
              </span>
            </li>
            <li v-if="!matches.length && !loading" class="px-2 py-1.5 text-sm text-muted-color">
              {{ query ? t('general.resourceLabels.noMatch') : t('general.resourceLabels.empty') }}
            </li>
          </ul>

          <button
            type="button"
            class="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm text-primary font-medium border-t border-surface pt-2 hover:bg-emphasis focus-visible:outline-2"
            data-input-label-create
            @click="startCreate"
          >
            <i class="pi pi-plus text-xs" aria-hidden="true" />
            <span class="whitespace-normal break-words text-start">
              {{
                query.trim()
                  ? t('general.resourceLabels.createNamed', { name: query.trim() })
                  : t('general.resourceLabels.create')
              }}
            </span>
          </button>
        </template>

        <template v-else>
          <CLabelForm v-model="draft" :error="error" compact @submit="saveDraft" />
          <div class="flex justify-end gap-2">
            <Button
              :label="t('general.label.cancel')"
              severity="secondary"
              text
              size="small"
              @click="creating = false"
            />
            <Button
              :label="t('general.resourceLabels.createAndAdd')"
              size="small"
              :loading="saving"
              data-input-label-save
              @click="saveDraft"
            />
          </div>
        </template>
      </div>
    </Popover>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import CLabel from '../label/CLabel.vue'
import CLabelForm, { type LabelDraft } from '../label/CLabelForm.vue'
import { useLabelCatalogue } from '../../composables/useLabelCatalogue'
import { LABEL_HUE_DEFAULT, LABEL_ICON_DEFAULT } from '../label/labels'

// The labels a resource carries, edited as pills: remove one with its ×, add
// one from the catalogue through "Add label", or create one there. Only
// catalogue labels are shown; any other key the resource carries (bookkeeping
// such as human/connection-id) is kept as it is. `projectID` is the
// resource's project, whose labels are offered next to the global ones.
defineOptions({ name: 'CInputLabel', inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    modelValue?: Record<string, unknown> | null
    projectID?: string | number | null
    disabled?: boolean
  }>(),
  { modelValue: () => ({}), projectID: null, disabled: false },
)

const emit = defineEmits<{ 'update:modelValue': [Record<string, unknown>] }>()

const { t } = useI18n()
const { definitions, loading, resolve, create } = useLabelCatalogue(toRef(props, 'projectID'))

const popover = ref<{ toggle: (e: Event) => void; hide: () => void } | null>(null)
const query = ref('')
const creating = ref(false)
const saving = ref(false)
const error = ref('')
const draft = ref<LabelDraft>(blankDraft())

function blankDraft(name = ''): LabelDraft {
  return { name, color: LABEL_HUE_DEFAULT, icon: LABEL_ICON_DEFAULT }
}

const current = computed(() => props.modelValue || {})
const selected = computed(() => resolve(current.value))
const isOn = (key: string) => Object.prototype.hasOwnProperty.call(current.value, key)

const matches = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return definitions.value
  return definitions.value.filter(
    d => d.name.toLowerCase().includes(q) || d.key.toLowerCase().includes(q),
  )
})

function toggle(key: string) {
  const next = { ...current.value }
  if (isOn(key)) delete next[key]
  else next[key] = ''
  emit('update:modelValue', next)
}

function open(e: Event) {
  popover.value?.toggle(e)
}

// Focus without scrolling: the popover closes when its page scrolls.
function focusSearch() {
  nextTick(() =>
    document
      .querySelector<HTMLInputElement>('[data-input-label-search]')
      ?.focus({ preventScroll: true }),
  )
}

function reset() {
  query.value = ''
  creating.value = false
  error.value = ''
}

function onEnter() {
  if (matches.value.length === 1) toggle(matches.value[0].key)
  else if (!matches.value.length && query.value.trim()) startCreate()
}

function startCreate() {
  draft.value = blankDraft(query.value.trim())
  error.value = ''
  creating.value = true
}

async function saveDraft() {
  if (!draft.value.name.trim()) {
    error.value = t('general.resourceLabels.form.nameRequired')
    return
  }
  saving.value = true
  error.value = ''
  try {
    const d = await create({ ...draft.value, name: draft.value.name.trim() })
    emit('update:modelValue', { ...current.value, [d.key]: '' })
    creating.value = false
    query.value = ''
  } catch (e: unknown) {
    error.value = (e as { message?: string })?.message || t('general.resourceLabels.form.failed')
  } finally {
    saving.value = false
  }
}
</script>
