<template>
  <div
    class="flex items-center gap-3 px-5 py-4 border-b border-surface bg-emphasis flex-wrap"
    data-test-id="record-header"
  >
    <Button
      v-tooltip.bottom="backLabel"
      :aria-label="backLabel"
      icon="pi pi-arrow-left"
      severity="secondary"
      variant="text"
      rounded
      :data-test-id="backTestId"
      @click="back"
    />
    <span
      class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
      :class="hue(tileTint).solid"
    >
      <i :class="tileIcon" />
    </span>
    <div class="flex-1 min-w-0">
      <div
        class="text-lg font-semibold leading-tight text-color whitespace-normal break-words"
        data-test-id="record-title"
      >
        <slot name="title">{{ title }}</slot>
      </div>
      <div
        v-if="subline"
        class="text-sm text-muted-color whitespace-normal break-words"
        data-test-id="record-subtitle"
      >
        {{ subline }}
      </div>
    </div>
    <slot name="tags" />
    <template v-if="editable">
      <span
        v-if="status === 'saving'"
        class="flex items-center gap-2 text-sm text-muted-color"
        data-test-id="record-status"
        data-status="saving"
      >
        <i class="pi pi-spin pi-spinner text-xs" />
        {{ $t('project.console.record.saving') }}
      </span>
      <span
        v-else-if="status === 'saved'"
        class="flex items-center gap-2 text-sm text-muted-color"
        data-test-id="record-status"
        data-status="saved"
      >
        <i class="pi pi-check text-xs" />
        {{ $t('project.console.record.savedAt', { time: savedTime }) }}
      </span>
      <span
        v-else-if="status === 'error'"
        class="flex items-center gap-1 text-sm text-red-600 dark:text-red-400"
        data-test-id="record-status"
        data-status="error"
      >
        <span v-tooltip.bottom="errorText" class="flex items-center gap-2">
          <i class="pi pi-exclamation-circle text-xs" />
          {{ $t('project.console.record.saveError') }}
        </span>
        <span aria-hidden="true">—</span>
        <Button
          :label="$t('project.console.record.retry')"
          size="small"
          variant="link"
          class="p-0"
          data-test-id="record-retry"
          @click="$emit('retry')"
        />
      </span>
      <slot name="actions" />
      <Button
        v-if="deletable"
        v-tooltip.bottom="deleteLabel"
        :aria-label="deleteLabel"
        icon="pi pi-trash"
        size="small"
        severity="danger"
        variant="outlined"
        data-test-id="record-delete"
        @click="$emit('delete')"
      />
    </template>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { useConfirm } from 'primevue/useconfirm'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'

// Header band of an item open in a project section pane, standing in for the
// section's own: an arrow back to the section's overview, the item's solid hue
// tile (the section's when it names none), what is open with the section
// under it, its tags, and while the version is editable the autosave status
// (saving, saved at, or failed with a retry), extra actions and delete. The
// `title` slot stands in for the plain title. With `dirty`, back asks before
// dropping unsaved changes.
const props = defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  icon: { type: String, default: '' },
  tint: { type: String, default: 'gray' },
  backLabel: { type: String, required: true },
  backTestId: { type: String, default: 'record-back' },
  dirty: { type: Boolean, default: false },
  deleteLabel: { type: String, default: '' },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  status: { type: String, default: 'idle' },
  savedAt: { type: Date, default: null },
  error: { type: [Error, Object], default: null },
})

const emit = defineEmits(['back', 'retry', 'delete'])

const { t, locale } = useI18n()
const confirm = useConfirm()
const section = inject('projectPaneSection', null)

const tileIcon = computed(() => props.icon || section?.value?.icon || 'pi pi-circle')
const tileTint = computed(() => (props.icon ? props.tint : section?.value?.hue || props.tint))

// "Policies · Data protection": the section, then what the item adds.
const subline = computed(() => [section?.value?.label, props.subtitle].filter(Boolean).join(' · '))

const back = () => {
  if (!props.dirty) return emit('back')
  confirm.require({
    header: t('project.console.record.discardHeader'),
    message: t('project.console.record.discardMessage'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('project.console.record.keepEditing'),
      severity: 'secondary',
      variant: 'text',
    },
    acceptProps: {
      label: t('project.console.record.discard'),
      severity: 'danger',
      'data-test-id': 'record-discard-confirm',
    },
    accept: () => emit('back'),
  })
}

const savedTime = computed(
  () =>
    props.savedAt?.toLocaleTimeString(locale.value, { hour: '2-digit', minute: '2-digit' }) || '',
)

const errorText = computed(() => props.error?.message || String(props.error || ''))
</script>
