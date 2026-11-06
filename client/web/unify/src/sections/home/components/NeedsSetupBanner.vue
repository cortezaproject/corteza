<template>
  <CNotice tone="attention" data-test-id="home-needs-setup">
    <div class="flex flex-col gap-2">
      <span class="text-item-title">{{ $t('home.needsSetup.title') }}</span>
      <ul class="m-0 flex list-none flex-col gap-1.5 p-0">
        <li
          v-for="step in steps"
          :key="step.key"
          class="flex flex-wrap items-center gap-x-3 gap-y-1"
        >
          <span class="flex-1">{{ $t(`home.needsSetup.steps.${step.key}`) }}</span>
          <Button
            :label="$t(`home.setup.steps.${step.key}.action`)"
            size="small"
            variant="outlined"
            @click="$emit('go', step.key)"
          />
        </li>
      </ul>
      <div>
        <Button
          :label="$t('home.needsSetup.notNow')"
          variant="link"
          size="small"
          class="!p-0"
          data-test-id="home-needs-setup-not-now"
          @click="$emit('not-now')"
        />
      </div>
    </div>
  </CNotice>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

const { CNotice } = components

// The essential setup steps still open after the checklist was hidden.
defineProps({
  steps: { type: Array, required: true },
})

defineEmits(['go', 'not-now'])
</script>
