<template>
  <div class="flex flex-col gap-4">
    <CInputToggleCard
      v-model="field.options.outputPlain"
      :label="$t('field.kind.email.preventToLink')"
    />
  </div>
</template>

<script setup>
import { inject } from 'vue'

const field = inject('fieldDraft')
</script>
