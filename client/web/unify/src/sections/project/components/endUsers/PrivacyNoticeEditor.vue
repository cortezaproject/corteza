<template>
  <Dialog
    :visible="visible"
    modal
    :header="$t(`${BASE}.title`, { number })"
    :style="{ width: '44rem' }"
    data-test-id="pn-editor"
    @update:visible="$emit('update:visible', $event)"
  >
    <div class="flex flex-col gap-4">
      <p class="text-sm text-muted-color">{{ $t(`${BASE}.subtitle`, { number }) }}</p>

      <FormField id="pn-title" :label="`${$t(`${BASE}.noticeTitle`)} *`">
        <InputText id="pn-title" v-model="form.title" data-test-id="pn-editor-title" />
      </FormField>

      <FormField id="pn-body" :label="$t(`${BASE}.body`)" :hint="$t(`${BASE}.bodyHint`)">
        <Textarea
          id="pn-body"
          v-model="form.body"
          rows="14"
          auto-resize
          class="text-sm leading-relaxed"
          :placeholder="$t(`${BASE}.bodyPlaceholder`)"
          data-test-id="pn-editor-body"
        />
      </FormField>
    </div>

    <template #footer>
      <Button
        :label="$t(`${BASE}.cancel`)"
        severity="secondary"
        variant="text"
        data-test-id="pn-editor-cancel"
        @click="$emit('update:visible', false)"
      />
      <Button
        :label="$t(`${BASE}.save`)"
        :disabled="!ready"
        :loading="saving"
        data-test-id="pn-editor-save"
        @click="submit"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { computed, reactive, watch } from 'vue'
import { noticeChanged } from '../../config/endUsers'
import FormField from '../shared/FormField.vue'

// Edits the title and text of a project's privacy notice. What is saved is
// the draft of the next version, `number`; it opens on the draft when there
// is one, else on the current version, else on a blank notice.
const props = defineProps({
  visible: { type: Boolean, default: false },
  // The text the editor opens with: { title, body }.
  from: { type: Object, default: null },
  number: { type: Number, default: 1 },
  saving: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'submit'])

const BASE = 'project.console.endUsers.notice.editor'

const form = reactive({ title: '', body: '' })

watch(
  () => props.visible,
  open => {
    if (!open) return
    Object.assign(form, { title: props.from?.title || '', body: props.from?.body || '' })
  },
  { immediate: true },
)

// A blank notice has nothing to compare with, so it saves once it has a title.
const ready = computed(
  () => !!form.title.trim() && (!props.from?.title || noticeChanged(form, props.from)),
)

const submit = () => {
  if (!ready.value || props.saving) return
  emit('submit', { title: form.title.trim(), body: form.body })
}
</script>
