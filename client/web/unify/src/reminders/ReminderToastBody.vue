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

    <div class="flex flex-wrap items-center gap-2 text-sm">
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
        icon="pi pi-check"
        :label="$t('reminder.done')"
        data-test-id="reminder-toast-done"
        @click="emit('dismiss')"
      />
      <div class="inline-flex">
        <Button
          size="small"
          severity="secondary"
          outlined
          icon="pi pi-clock"
          class="!rounded-e-none"
          :label="$t('reminder.snooze.default')"
          data-test-id="reminder-snooze"
          @click="emit('snooze', SNOOZE_DEFAULT)"
        />
        <Button
          size="small"
          severity="secondary"
          outlined
          icon="pi pi-chevron-down"
          class="!rounded-s-none !border-s-0 after:!hidden"
          :aria-label="$t('reminder.snooze.more')"
          aria-haspopup="true"
          data-test-id="reminder-snooze-more"
          @click="snoozeMenu?.toggle($event)"
        />
      </div>
      <Menu ref="snoozeMenu" :model="snoozeItems" popup :base-z-index="300">
        <template #item="{ item, props }">
          <a v-bind="props.action" :data-test-id="`reminder-snooze-${item.key}`">
            <span>{{ item.label }}</span>
          </a>
        </template>
      </Menu>
    </div>
  </div>
</template>

<script setup>
import MarkdownText from '@/components/MarkdownText.vue'
import { filters } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { SNOOZE_DEFAULT, SNOOZE_TIMES } from './reminderTime'

// A due reminder's card body in the toast deck: its notes, when it was due,
// and the record page, done and snooze choices. Snooze is 15 minutes in one
// click; its menu, above the deck, holds the other times.
defineProps({
  reminder: { type: Object, required: true },
  hasRecord: { type: Boolean, default: false },
})

const emit = defineEmits(['open', 'dismiss', 'snooze'])

const { locFullDateTime } = filters

const { t } = useI18n()

const snoozeMenu = ref()
const snoozeItems = computed(() =>
  SNOOZE_TIMES.filter(({ ms }) => ms !== SNOOZE_DEFAULT).map(({ key, ms }) => ({
    key,
    label: t(`reminder.snooze.${key}`),
    command: () => emit('snooze', ms),
  })),
)
</script>
