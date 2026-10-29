<template>
  <div class="flex flex-col gap-4">
    <div class="flex flex-col gap-3">
      <CInputToggleCard
        v-model="field.options.multiLine"
        :label="$t('field.kind.string.multiLine')"
      />

      <!-- Rich Text Editor option is commonly tied to multiLine or stands alone -->
      <CInputToggleCard
        v-model="field.options.useRichTextEditor"
        :label="$t('field.kind.string.richText')"
      />

      <!-- Rich text is always sanitized; the opt-out only applies to plain text -->
      <div v-if="!field.options.useRichTextEditor" class="flex flex-col gap-1">
        <CInputToggleCard
          v-model="field.options.sanitizeXSS"
          :label="$t('field.kind.string.sanitizeXSS.label')"
          :description="$t('field.kind.string.sanitizeXSS.description')"
        />
        <small v-if="!field.options.sanitizeXSS" class="text-orange-600">
          {{ $t('field.kind.string.sanitizeXSS.warning') }}
        </small>
      </div>
    </div>
  </div>
</template>

<script setup>
import { inject } from 'vue'

const field = inject('fieldDraft')
</script>
