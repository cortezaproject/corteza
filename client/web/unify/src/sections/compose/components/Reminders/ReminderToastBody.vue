<template>
  <div class="flex flex-col gap-3" data-test-id="reminder-toast">
    <MarkdownText
      v-if="reminder.payload?.notes"
      :source="reminder.payload.notes"
      :html="false"
      class="text-sm text-muted-color"
      data-test-id="reminder-notes"
    />
    <div v-if="reminder.remindAt" class="text-xs text-muted-color">
      {{ locFullDateTime(reminder.remindAt) }}
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Button
        v-if="hasRecord"
        size="small"
        severity="secondary"
        outlined
        icon="pi pi-external-link"
        :label="$t('reminder.recordPageLink')"
        data-test-id="reminder-open"
        @click="emit('open')"
      />
      <Button
        size="small"
        severity="warning"
        :label="$t('reminder.dismiss')"
        data-test-id="reminder-dismiss"
        @click="emit('dismiss')"
      />
      <Button
        v-for="option in SNOOZE_OPTIONS"
        :key="option.label"
        size="small"
        severity="secondary"
        outlined
        :label="option.label"
        :data-test-id="`reminder-snooze-${option.label}`"
        @click="emit('snooze', option.duration)"
      />
    </div>
  </div>
</template>

<script setup>
import MarkdownText from '@/components/MarkdownText.vue'
import { filters } from '@planetcrust/human-vue'

// A due reminder's card body in the toast deck: its notes, when it was due,
// and the record page, dismiss and snooze choices.
defineProps({
  reminder: { type: Object, required: true },
  hasRecord: { type: Boolean, default: false },
})

const emit = defineEmits(['open', 'dismiss', 'snooze'])

const { locFullDateTime } = filters

const MINUTE = 1000 * 60
const SNOOZE_OPTIONS = [
  { label: '5m', duration: 5 * MINUTE },
  { label: '15m', duration: 15 * MINUTE },
  { label: '1h', duration: 60 * MINUTE },
  { label: '1d', duration: 24 * 60 * MINUTE },
]
</script>
