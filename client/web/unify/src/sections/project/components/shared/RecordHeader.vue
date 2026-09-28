<template>
  <div class="flex items-center gap-3 px-5 py-3 border-b border-surface flex-wrap">
    <Button
      :label="backLabel"
      icon="pi pi-arrow-left"
      size="small"
      severity="secondary"
      variant="text"
      data-test-id="record-back"
      @click="$emit('back')"
    />
    <div class="flex-1 min-w-0">
      <div class="text-base font-semibold text-color truncate" data-test-id="record-title">
        {{ title }}
      </div>
      <div v-if="subtitle" class="text-xs text-muted-color truncate">{{ subtitle }}</div>
    </div>
    <slot name="tags" />
    <template v-if="editable">
      <Button
        v-if="deletable"
        v-tooltip.bottom="deleteLabel"
        icon="pi pi-trash"
        size="small"
        severity="danger"
        variant="text"
        rounded
        data-test-id="record-delete"
        @click="$emit('delete')"
      />
      <Button
        :label="$t('project.console.record.save')"
        icon="pi pi-check"
        size="small"
        :disabled="!dirty || !valid"
        :loading="saving"
        data-test-id="record-save"
        @click="$emit('save')"
      />
    </template>
  </div>
</template>

<script setup>
// Top bar of an open register record: back to the list, what is open, its
// tags, and delete / save while the version is editable.
defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  backLabel: { type: String, required: true },
  deleteLabel: { type: String, default: '' },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  dirty: { type: Boolean, default: false },
  valid: { type: Boolean, default: true },
  saving: { type: Boolean, default: false },
})

defineEmits(['back', 'save', 'delete'])
</script>
