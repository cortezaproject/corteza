<template>
  <div class="flex flex-col gap-3">
    <div
      v-for="(row, index) in rows"
      :key="index"
      class="rounded-lg border bg-[--p-content-background] p-3 flex flex-col gap-2"
    >
      <InputText
        v-model="row.key"
        :placeholder="keyPlaceholder || t('builder.keyValueMap.name')"
        :disabled="disabled"
        class="w-full"
        @update:model-value="emitValue"
      />
      <InputText
        v-model="row.value"
        :placeholder="valuePlaceholder || t('builder.keyValueMap.value')"
        :disabled="disabled || !row.key"
        class="w-full"
        @update:model-value="emitValue"
      />
      <div class="flex justify-end">
        <Button
          :label="t('builder.keyValueMap.remove')"
          icon="pi pi-times"
          text
          size="small"
          :disabled="disabled"
          @click="removeRow(index)"
        />
      </div>
    </div>
    <Button
      :label="addLabel || t('builder.keyValueMap.add')"
      icon="pi pi-plus"
      text
      size="small"
      :disabled="disabled"
      @click="addRow"
    />
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({ inheritAttrs: false })

const { t } = useI18n()

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  keyPlaceholder: {
    type: String,
    default: '',
  },
  valuePlaceholder: {
    type: String,
    default: '',
  },
  addLabel: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['update:modelValue'])

const rows = ref([])

// The last value we emitted, so our own echo through modelValue does not rebuild
// the rows mid-keystroke (which would drop focus and reorder what you type).
let lastEmitted = null

function rebuild(m) {
  rows.value = Object.keys(m || {}).map(k => ({ key: k, value: m[k] }))
}

watch(
  () => props.modelValue,
  m => {
    if (JSON.stringify(m || {}) === lastEmitted) return
    rebuild(m)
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
