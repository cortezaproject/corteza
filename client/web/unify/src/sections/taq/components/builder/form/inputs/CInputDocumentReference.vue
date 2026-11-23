<template>
  <div
    v-if="typed"
    class="flex items-center gap-2 px-3 py-2 border border-surface rounded-border"
    data-test-id="taq-document-reference-typed"
  >
    <i class="pi pi-file text-muted-color" aria-hidden="true" />
    <span class="flex-1 min-w-0 text-sm whitespace-normal break-words">{{ typedLabel }}</span>
    <Button
      icon="pi pi-times"
      text
      rounded
      size="small"
      :disabled="disabled"
      :title="t('builder.documentReference.remove')"
      :aria-label="t('builder.documentReference.remove')"
      data-test-id="taq-document-reference-remove"
      @click.stop="$emit('update:modelValue', null)"
    />
  </div>
  <button
    v-else
    type="button"
    class="flex items-center gap-2 w-full px-3 py-2 text-start text-sm text-muted-color border border-dashed border-surface rounded-border hover:border-primary"
    :disabled="disabled"
    data-test-id="taq-document-reference-pick"
  >
    <i class="pi pi-paperclip" aria-hidden="true" />
    <span class="min-w-0 whitespace-normal break-words">
      {{ t('builder.documentReference.pick') }}
    </span>
  </button>
</template>

<script setup>
// Attaches a document made by an earlier step. A document is picked from the
// reference panel, which the field's own wrapper opens on click; this input is
// what shows while none is picked. Typed content saved on an older step shows
// as a summary that can be removed.
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'

defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: { type: [String, Number, Object], default: null },
  disabled: { type: Boolean, default: false },
})

defineEmits(['update:modelValue'])

const { t } = useI18n()

// The step's arguments, for the name an older step typed beside its content.
const stepArguments = inject('taq-arguments', ref([]))

const typed = computed(() => typeof props.modelValue === 'string' && props.modelValue !== '')

const typedName = computed(() => {
  const arg = (stepArguments.value || []).find(a => a.argumentName === 'attachName')
  return typeof arg?.value === 'string' ? arg.value : ''
})

const typedLabel = computed(() => {
  const count = String(props.modelValue).length
  return typedName.value
    ? t('builder.documentReference.typedNamed', { name: typedName.value, count })
    : t('builder.documentReference.typed', { count })
})
</script>
