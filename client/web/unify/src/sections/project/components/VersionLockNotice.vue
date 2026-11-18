<template>
  <CNotice tone="attention" icon="pi pi-lock" data-test-id="read-only-note">
    {{ message }}
    <template v-if="draft || start" #action>
      <Button
        v-if="draft"
        :label="$t('project.console.readOnly.openDraft', { draft })"
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="outlined"
        data-test-id="read-only-open-draft"
        @click="$emit('open-draft')"
      />
      <Button
        v-else
        :label="$t('project.console.version.start', { version: start })"
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="outlined"
        :loading="starting"
        data-test-id="read-only-start-draft"
        @click="$emit('start-draft')"
      />
    </template>
  </CNotice>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { CNotice } = components

// The band over a version that cannot be edited: which version, that it is
// live or archived, and the draft its changes go into, opened from the button.
// A chain without a draft offers to start one instead, when `start` names it.
const props = defineProps({
  label: { type: String, required: true },
  // active or archive
  state: { type: String, required: true },
  // The draft version's label; empty when the chain has none.
  draft: { type: String, default: '' },
  // The label the next draft would take; empty when the viewer cannot start it.
  start: { type: String, default: '' },
  starting: { type: Boolean, default: false },
})

defineEmits(['open-draft', 'start-draft'])

const { t } = useI18n()

const message = computed(() =>
  [
    t(`project.console.readOnly.${props.state}`, { version: props.label }),
    props.draft ? t('project.console.readOnly.toDraft', { draft: props.draft }) : '',
  ]
    .filter(Boolean)
    .join(' '),
)
</script>
