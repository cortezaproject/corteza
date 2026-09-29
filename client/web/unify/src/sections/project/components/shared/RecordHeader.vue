<template>
  <div class="flex items-center gap-3 px-5 py-3 border-b border-surface flex-wrap">
    <Button
      v-if="compactBack"
      v-tooltip.bottom="backLabel"
      :aria-label="backLabel"
      icon="pi pi-arrow-left"
      size="small"
      severity="secondary"
      variant="text"
      rounded
      data-test-id="record-back"
      @click="$emit('back')"
    />
    <Button
      v-else
      :label="backLabel"
      icon="pi pi-arrow-left"
      size="small"
      severity="secondary"
      variant="outlined"
      data-test-id="record-back"
      @click="$emit('back')"
    />
    <span
      v-if="icon"
      class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
      :class="hue(tint).solid"
    >
      <i :class="icon" />
    </span>
    <div class="flex-1 min-w-0">
      <div
        class="text-lg font-semibold leading-tight text-color truncate"
        data-test-id="record-title"
      >
        {{ title }}
      </div>
      <div v-if="subtitle" class="text-sm text-muted-color truncate">{{ subtitle }}</div>
    </div>
    <slot name="tags" />
    <template v-if="editable">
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
import { hue } from '../../config/palette'

// Top bar of an open register record: back to the list (a labelled button,
// or an arrow when `compactBack`), an optional solid hue tile, what is open,
// its tags, and delete / save while the version is editable.
defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  icon: { type: String, default: '' },
  tint: { type: String, default: 'gray' },
  backLabel: { type: String, required: true },
  compactBack: { type: Boolean, default: false },
  deleteLabel: { type: String, default: '' },
  editable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: false },
  dirty: { type: Boolean, default: false },
  valid: { type: Boolean, default: true },
  saving: { type: Boolean, default: false },
})

defineEmits(['back', 'save', 'delete'])
</script>
