<template>
  <div v-if="isPdf" class="flex flex-col gap-3">
    <div
      v-for="(row, index) in rows"
      :key="index"
      class="rounded-lg border bg-[--p-content-background] p-3 flex flex-col gap-2"
    >
      <Select
        v-model="row.key"
        :options="availableKeys(index)"
        option-label="label"
        option-value="value"
        :placeholder="t('builder.renderOptions.option')"
        :disabled="disabled"
        class="w-full"
        @update:model-value="emitValue"
      />
      <InputText
        v-model="row.value"
        :placeholder="t('builder.renderOptions.value')"
        :disabled="disabled || !row.key"
        class="w-full"
        @update:model-value="emitValue"
      />
      <div class="flex justify-end">
        <Button
          :label="t('builder.renderOptions.remove')"
          icon="pi pi-times"
          text
          size="small"
          :disabled="disabled"
          @click="removeRow(index)"
        />
      </div>
    </div>
    <Button
      :label="t('builder.renderOptions.add')"
      icon="pi pi-plus"
      text
      size="small"
      :disabled="disabled"
      @click="addRow"
    />
  </div>
  <p v-else class="text-xs text-muted-color m-0 italic">
    {{ t('builder.renderOptions.pdfOnly') }}
  </p>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  // Resolved from the Document Type field via the step's dependsOn context.
  documentType: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue'])

const { t } = useI18n()

const isPdf = computed(() => props.documentType === 'application/pdf')

// The Gotenberg PDF renderer's recognised option keys.
const keyOptions = computed(() => [
  { value: 'documentSize', label: t('builder.renderOptions.documentSize') },
  { value: 'orientation', label: t('builder.renderOptions.orientation') },
  { value: 'documentWidth', label: t('builder.renderOptions.documentWidth') },
  { value: 'documentHeight', label: t('builder.renderOptions.documentHeight') },
  { value: 'margin', label: t('builder.renderOptions.margin') },
  { value: 'marginX', label: t('builder.renderOptions.marginX') },
  { value: 'marginY', label: t('builder.renderOptions.marginY') },
  { value: 'marginTop', label: t('builder.renderOptions.marginTop') },
  { value: 'marginBottom', label: t('builder.renderOptions.marginBottom') },
  { value: 'marginLeft', label: t('builder.renderOptions.marginLeft') },
  { value: 'marginRight', label: t('builder.renderOptions.marginRight') },
  { value: 'contentScale', label: t('builder.renderOptions.contentScale') },
])

const rows = ref([])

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

// Don't offer a key already chosen in another row (except this row's own).
function availableKeys(index) {
  const taken = rows.value.filter((_, i) => i !== index).map(r => r.key)
  return keyOptions.value.filter(o => !taken.includes(o.value) || o.value === rows.value[index].key)
}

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
