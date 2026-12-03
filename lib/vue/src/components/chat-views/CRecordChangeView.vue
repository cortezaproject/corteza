<template>
  <div class="flex flex-col gap-2" data-test-id="chat-view-change">
    <div
      v-if="change.fields.length"
      class="rounded-lg border border-surface overflow-x-auto bg-surface-0 dark:bg-surface-900"
    >
      <table class="w-full text-sm border-collapse">
        <thead>
          <tr>
            <th
              v-for="h in headers"
              :key="h"
              :class="[LIST_HEADER_CELL_SMALL, 'text-start px-2.5 py-1.5']"
            >
              {{ t(`mcpApp.recordChange.${h}`) }}
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="f in shown"
            :key="f.name"
            class="border-t border-surface align-top"
            data-test-id="chat-view-change-row"
          >
            <td class="px-2.5 py-1.5 text-muted-color whitespace-nowrap">
              {{ f.label || f.name }}
            </td>
            <td class="px-2.5 py-1.5 text-muted-color whitespace-normal break-words">
              <span
                v-if="holds(change.now, f)"
                class="change-now line-through"
                data-test-id="chat-view-change-now"
              >
                <CRecordValue
                  :field="f"
                  :row="change.now"
                  :refs="change.refs"
                  :references="change.references"
                  chip="compact"
                  @open="emit('open', $event)"
                />
              </span>
              <span v-else>—</span>
            </td>
            <td class="px-2.5 py-1.5 whitespace-normal break-words">
              <span
                v-if="holds(change.after, f)"
                class="change-after font-medium text-green-600 dark:text-green-400"
                data-test-id="chat-view-change-after"
              >
                <CRecordValue
                  :field="f"
                  :row="change.after"
                  :refs="change.refs"
                  :references="change.references"
                  chip="compact"
                  @open="emit('open', $event)"
                />
              </span>
              <span v-else class="text-muted-color">—</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <p class="m-0 text-xs text-muted-color" data-test-id="chat-view-change-summary">
      <template v-if="change.fields.length">
        {{ t('mcpApp.recordChange.changes', { n: change.fields.length }, change.fields.length) }}
        <template v-if="change.unchanged">
          {{ t('mcpApp.recordChange.rest', { n: change.unchanged }, change.unchanged) }}
        </template>
      </template>
      <template v-else>{{ t('mcpApp.recordChange.none') }}</template>
      <button
        v-if="hidden"
        type="button"
        class="ms-1 p-0 bg-transparent border-0 text-xs font-medium text-primary cursor-pointer hover:underline"
        data-test-id="chat-view-change-more"
        @click="open = true"
      >
        {{ t('mcpApp.recordChange.showMore', { n: hidden }, hidden) }}
      </button>
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { LIST_HEADER_CELL_SMALL } from '../resource-list/listHeader'
import CRecordValue from './CRecordValue.vue'
import { CHANGE_ROWS_SHOWN, type RecordChange, holds } from './recordChange'

// What a record update would change, field by field: the value now, struck
// through, and the value after. Past CHANGE_ROWS_SHOWN rows the rest fold
// under "Show n more". A Record or User value is a compact link chip whose
// name is struck or green like the values beside it; opening one goes through
// `open`.
defineOptions({ name: 'CRecordChangeView' })

const props = defineProps<{ change: RecordChange }>()

const emit = defineEmits<{ open: [url: string] }>()

const { t } = useI18n()

const headers = ['field', 'now', 'after']

const open = ref(false)

const shown = computed(() =>
  open.value ? props.change.fields : props.change.fields.slice(0, CHANGE_ROWS_SHOWN),
)

const hidden = computed(() => props.change.fields.length - shown.value.length)
</script>

<style scoped>
.change-now :deep(.link-chip),
.change-after :deep(.link-chip-muted) {
  color: var(--p-text-muted-color);
}

.change-now :deep(.link-chip-label) {
  text-decoration: line-through;
}

.change-after :deep(.link-chip:not(.link-chip-muted)) {
  color: inherit;
}

.change-after :deep(.link-chip:not(.link-chip-muted) .link-chip-label) {
  font-weight: 500;
}
</style>
