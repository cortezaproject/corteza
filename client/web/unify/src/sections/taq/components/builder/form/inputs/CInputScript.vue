<template>
  <div class="flex flex-col gap-2 min-w-0 w-full" data-test-id="taq-script-input">
    <div v-if="preview.lines.length" class="flex flex-col gap-1 min-w-0">
      <pre
        class="m-0 p-2 rounded-border border border-surface font-mono text-xs whitespace-pre-wrap break-words min-w-0"
        data-test-id="taq-script-input-preview"
      ><span v-for="(line, i) in preview.lines" :key="i" class="block min-h-4">{{ line }}</span></pre>
      <span v-if="preview.more" class="text-xs text-muted-color">
        {{ $t('builder.script.input.moreLines', { count: hiddenLines }, hiddenLines) }}
      </span>
    </div>
    <p v-else class="m-0 text-sm text-muted-color" data-test-id="taq-script-input-empty">
      {{ $t('builder.script.input.empty') }}
    </p>

    <Button
      :label="$t('builder.script.input.edit')"
      icon="pi pi-code"
      size="small"
      outlined
      class="self-start"
      :disabled="disabled"
      data-test-id="taq-script-edit"
      @click="open = true"
    />

    <ScriptEditorDialog
      v-model:visible="open"
      :source="source"
      :timeout="timeout"
      :projectID="project.projectID"
      :namespaceID="project.namespaceID"
      :read-only="readOnly"
      @apply="emit('update:modelValue', $event)"
    />
  </div>
</template>

<script setup>
// The Script argument of a step: the first lines of its source and the button
// that opens the script editor
import { computed, inject, ref } from 'vue'
import ScriptEditorDialog from './ScriptEditorDialog.vue'
import { previewLines } from './script-source'

defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
})

// `click` and `focus` are declared so the form's own listeners for them, which
// open the reference panel, stay off this field.
const emit = defineEmits(['update:modelValue', 'click', 'focus'])

const args = inject('taq-arguments', ref([]))
const projectRef = inject('taq-project', ref({ projectID: '', namespaceID: '' }))
const readOnlyRef = inject('taq-read-only', ref(false))

const open = ref(false)

const source = computed(() => (typeof props.modelValue === 'string' ? props.modelValue : ''))
const preview = computed(() => previewLines(source.value))
const hiddenLines = computed(
  () => source.value.replace(/\s+$/, '').split(/\r?\n/).length - preview.value.lines.length,
)

// The step's own timeout, when it is set as a value
const timeout = computed(() => {
  const arg = (args.value || []).find(a => a.argumentName === 'timeout')
  return arg && !arg.scope ? (arg.value ?? null) : null
})

const project = computed(() => projectRef.value || { projectID: '', namespaceID: '' })
const readOnly = computed(() => !!readOnlyRef.value)
</script>
