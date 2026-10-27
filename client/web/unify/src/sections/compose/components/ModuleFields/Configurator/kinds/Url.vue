<template>
  <div class="flex flex-col gap-4">
    <CInputChoices
      :model-value="field.options"
      flags
      :label="$t('field.kind.url.optionsLabel')"
      input-id="urlOptions"
      :options="[
        { value: 'trimPath', label: $t('field.kind.url.trimToDomain') },
        { value: 'trimFragment', label: $t('field.kind.url.trimHash') },
        { value: 'trimQuery', label: $t('field.kind.url.trimQuestionMark') },
        { value: 'onlySecure', label: $t('field.kind.url.sshOnly') },
        { value: 'outputPlain', label: $t('field.kind.url.preventToLink') },
      ]"
    />
  </div>
</template>

<script setup>
import { inject } from 'vue'

const field = inject('fieldDraft')
</script>
