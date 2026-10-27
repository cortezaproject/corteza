<template>
  <div
    class="flex flex-col items-center gap-2 p-4 text-center text-sm"
    :class="bare ? '' : 'border rounded-lg border-red-200 dark:border-red-900'"
    role="alert"
  >
    <span class="font-semibold text-red-700 dark:text-red-300 whitespace-normal break-words">
      {{ message || t('general.loadFailed') }}
    </span>
    <span
      v-if="detail"
      class="text-xs text-muted-color whitespace-normal break-words"
      data-error-part="detail"
    >
      {{ detail }}
    </span>
    <Button
      v-if="retry"
      :label="t('general.tryAgain')"
      icon="pi pi-refresh"
      severity="secondary"
      size="small"
      outlined
      data-test-id="error-retry"
      @click="emit('retry')"
    />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

// Shown in place of content that failed to load, so a failure never looks like
// "nothing here": what failed and why, when known. `retry` adds Try again,
// which emits `retry`; `bare` drops the border inside a card or block.
defineOptions({ name: 'CErrorState' })

withDefaults(
  defineProps<{ message?: string; detail?: string; retry?: boolean; bare?: boolean }>(),
  { message: '', detail: '', retry: false, bare: false },
)

const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
</script>
