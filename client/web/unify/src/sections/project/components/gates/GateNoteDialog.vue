<template>
  <Dialog
    :visible="visible"
    modal
    :header="title"
    :style="{ width: '48rem', maxWidth: '95vw' }"
    data-test-id="gate-note-dialog"
    @update:visible="$emit('update:visible', $event)"
  >
    <form class="flex flex-col gap-4" @submit.prevent="confirm">
      <p v-if="lead" class="text-sm text-muted-color">{{ lead }}</p>
      <CFormGroup
        input-id="gate-note"
        :label="
          required ? noteLabel : $t('project.console.gates.dialog.optional', { label: noteLabel })
        "
      >
        <MarkdownTextarea
          v-model="note"
          rows="6"
          :invalid="required && !note.trim()"
          data-test-id="gate-note-input"
        />
      </CFormGroup>
    </form>
    <template #footer>
      <Button
        size="small"
        :label="$t('project.console.gates.dialog.cancel')"
        severity="secondary"
        variant="text"
        data-test-id="gate-note-cancel"
        @click="$emit('update:visible', false)"
      />
      <Button
        size="small"
        :label="confirmLabel"
        :icon="icon"
        :severity="danger ? 'danger' : undefined"
        :disabled="required && !note.trim()"
        :loading="busy"
        data-test-id="gate-note-confirm"
        @click="confirm"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { ref, watch } from 'vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

// The note a gate action is taken with, written in Markdown: why a request
// is raised, what a signer recorded, or what has to change when it is sent
// back. `initial` is the note an edit starts from.
const props = defineProps({
  visible: { type: Boolean, default: false },
  title: { type: String, required: true },
  lead: { type: String, default: '' },
  noteLabel: { type: String, required: true },
  initial: { type: String, default: '' },
  confirmLabel: { type: String, required: true },
  icon: { type: String, default: '' },
  required: { type: Boolean, default: false },
  danger: { type: Boolean, default: false },
  busy: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'confirm'])

const note = ref('')

watch(
  () => props.visible,
  open => {
    if (open) note.value = props.initial
  },
  { immediate: true },
)

const confirm = () => {
  if ((props.required && !note.value.trim()) || props.busy) return
  emit('confirm', note.value.trim())
}
</script>
