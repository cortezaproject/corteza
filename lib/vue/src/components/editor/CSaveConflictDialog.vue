<template>
  <Dialog
    :visible="visible"
    modal
    :closable="false"
    :draggable="false"
    :style="{ width: '34rem', maxWidth: '95vw' }"
    data-test-id="save-conflict-dialog"
    @update:visible="onVisible"
  >
    <template #header>
      <div class="flex items-center gap-3">
        <i class="pi pi-exclamation-triangle text-xl text-orange-600" aria-hidden="true" />
        <span class="text-lg font-semibold">
          {{ t('general.editor.conflict.title', { subject }) }}
        </span>
      </div>
    </template>

    <p class="m-0 leading-relaxed whitespace-normal break-words" data-test-id="save-conflict-body">
      {{ body }}
    </p>
    <p class="mt-3 mb-0 text-sm text-muted-color leading-relaxed">
      {{ t('general.editor.conflict.hint') }}
    </p>

    <template #footer>
      <div class="flex flex-wrap justify-end gap-2 w-full">
        <Button
          size="small"
          :label="t('general.editor.conflict.keep')"
          severity="secondary"
          text
          :disabled="busy"
          data-test-id="save-conflict-keep"
          @click="emit('keep')"
        />
        <Button
          size="small"
          :label="t('general.editor.conflict.overwrite')"
          severity="warn"
          outlined
          :loading="busy"
          data-test-id="save-conflict-overwrite"
          @click="emit('overwrite')"
        />
        <Button
          size="small"
          :label="t('general.editor.conflict.reload')"
          severity="warn"
          :loading="busy"
          data-test-id="save-conflict-reload"
          @click="emit('reload')"
        />
      </div>
    </template>
  </Dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Dialog from 'primevue/dialog'
import Button from 'primevue/button'
import { locDateTime } from '../../filters/date'
import type { SaveConflictInfo } from '../../composables/useSaveConflict'

// The screen's save hit a newer version. Nothing here saves or loads: the
// three buttons hand the decision back to the screen's useSaveConflict.
const props = withDefaults(
  defineProps<{
    visible: boolean
    /** What is being edited, in the user's words: "module", "workflow", "role". */
    subject: string
    conflict?: SaveConflictInfo | null
    busy?: boolean
  }>(),
  { conflict: null, busy: false },
)

const emit = defineEmits<{
  keep: []
  overwrite: []
  reload: []
}>()

const { t } = useI18n()

const body = computed(() => {
  const c = props.conflict ?? {}
  const time = c.updatedAt ? locDateTime(c.updatedAt) : ''
  if (time && c.updatedBy) {
    return t('general.editor.conflict.bodyBy', { subject: props.subject, time, who: c.updatedBy })
  }
  if (time) {
    return t('general.editor.conflict.bodyAt', { subject: props.subject, time })
  }
  return t('general.editor.conflict.body', { subject: props.subject })
})

// Escape or a backdrop click means "keep editing": the draft is still the
// user's and nothing was decided.
function onVisible(v: boolean) {
  if (!v) emit('keep')
}
</script>
