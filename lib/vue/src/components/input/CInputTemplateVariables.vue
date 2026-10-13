<template>
  <div class="flex flex-col gap-3">
    <div
      v-for="(row, index) in rows"
      :key="index"
      class="rounded-lg border bg-[--p-content-background] p-3 flex flex-col gap-2"
    >
      <AutoComplete
        :model-value="row.key"
        :suggestions="filtered"
        complete-on-focus
        dropdown
        :placeholder="t('builder.templateVariables.name')"
        :disabled="disabled"
        fluid
        class="w-full"
        @complete="onSearch"
        @update:model-value="v => onKey(index, v)"
      />
      <InputText
        v-model="row.value"
        :placeholder="t('builder.templateVariables.value')"
        :disabled="disabled || !row.key"
        class="w-full"
        @update:model-value="emitValue"
      />
      <div class="flex justify-end">
        <Button
          :label="t('builder.templateVariables.remove')"
          icon="pi pi-times"
          text
          size="small"
          :disabled="disabled"
          @click="removeRow(index)"
        />
      </div>
    </div>
    <Button
      :label="t('builder.templateVariables.add')"
      icon="pi pi-plus"
      text
      size="small"
      :disabled="disabled"
      @click="addRow"
    />
  </div>
</template>

<script setup>
import { inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({ inheritAttrs: false })

const { t } = useI18n()

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  // The selected template's ID, resolved from the step's template field.
  templateId: {
    type: [String, Number],
    default: null,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue'])

const $SystemAPI = inject('$SystemAPI')

const rows = ref([])
const suggestions = ref([])
const filtered = ref([])

// complete-on-focus fires with an empty query on focus → offer them all.
function onSearch(event) {
  const q = (event?.query || '').trim().toLowerCase()
  filtered.value = q
    ? suggestions.value.filter(n => n.toLowerCase().includes(q))
    : [...suggestions.value]
}

function onKey(index, value) {
  rows.value[index].key = typeof value === 'string' ? value : (value ?? '')
  emitValue()
}

// Pull the `{{ .name }}` placeholders out of a Go template so the Name field can
// suggest exactly the variables the chosen template reads.
function extractVars(content) {
  const names = new Set()
  const actions = content.match(/\{\{[^}]*\}\}/g) || []
  for (const action of actions) {
    const re = /\.([a-zA-Z_][a-zA-Z0-9_]*)/g
    let m
    while ((m = re.exec(action))) names.add(m[1])
  }
  return [...names].sort()
}

async function loadSuggestions(id) {
  suggestions.value = []
  if (!id || id === '0' || !$SystemAPI) return
  try {
    const tpl = await $SystemAPI.templateRead({ templateID: String(id) })
    suggestions.value = extractVars(tpl?.template || '')
  } catch {
    // Template not readable — fall back to free entry with no suggestions.
  }
}

watch(() => props.templateId, loadSuggestions, { immediate: true })

// The last value we emitted, so our own echo through modelValue does not rebuild
// the rows mid-edit.
let lastEmitted = null

watch(
  () => props.modelValue,
  m => {
    if (JSON.stringify(m || {}) === lastEmitted) return
    rows.value = Object.keys(m || {}).map(k => ({ key: k, value: m[k] }))
  },
  { immediate: true },
)

function addRow() {
  rows.value.push({ key: '', value: '' })
}

function removeRow(index) {
  rows.value.splice(index, 1)
  emitValue()
}

function emitValue() {
  const out = {}
  for (const r of rows.value) {
    if (r.key) out[r.key] = r.value
  }
  lastEmitted = JSON.stringify(out)
  emit('update:modelValue', out)
}
</script>
