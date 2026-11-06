<template>
  <section
    class="home-panel flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3"
    data-test-id="home-setup-reminder"
  >
    <svg
      class="h-9 w-9 shrink-0"
      viewBox="0 0 36 36"
      role="img"
      :aria-label="$t('home.setupReminder.progress', { done, total })"
    >
      <circle cx="18" cy="18" :r="R" fill="none" class="reminder-track" stroke-width="3.5" />
      <circle
        cx="18"
        cy="18"
        :r="R"
        fill="none"
        class="reminder-fill"
        stroke-width="3.5"
        stroke-linecap="round"
        :stroke-dasharray="`${(C * done) / (total || 1)} ${C}`"
        transform="rotate(-90 18 18)"
      />
      <text x="18" y="21.5" text-anchor="middle" class="reminder-count">
        {{ done }}/{{ total }}
      </text>
    </svg>
    <div class="flex min-w-[12rem] flex-1 flex-col">
      <span class="text-item-title">{{ $t('home.setupReminder.title') }}</span>
      <span class="text-description whitespace-normal break-words">{{ openLine }}</span>
    </div>
    <Button
      :label="$t('home.setupReminder.continue')"
      size="small"
      data-test-id="home-setup-reminder-continue"
      @click="$emit('continue')"
    />
    <Button
      icon="pi pi-times"
      variant="text"
      severity="secondary"
      size="small"
      rounded
      :aria-label="$t('home.setupReminder.notNow')"
      data-test-id="home-setup-reminder-not-now"
      @click="$emit('not-now')"
    />
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// One quiet row while an essential setup step is open after the checklist was
// hidden: how far setup is, what is still open, and the way back to the guide.
const props = defineProps({
  // every setup step the person may do (band.js setupSteps)
  steps: { type: Array, required: true },
})

defineEmits(['continue', 'not-now'])

const { t, locale } = useI18n()

const R = 15
const C = 2 * Math.PI * R

const total = computed(() => props.steps.length)
const done = computed(() => props.steps.filter(s => s.done).length)

const openLine = computed(() => {
  const open = props.steps
    .filter(s => s.essential && !s.done)
    .map(s => t(`home.setupReminder.steps.${s.key}`))
  const list = new Intl.ListFormat(locale.value, { type: 'conjunction' }).format(open)
  return t('home.setupReminder.open', { list })
})
</script>

<style scoped>
.reminder-track {
  stroke: var(--p-content-border-color);
}
.reminder-fill {
  stroke: var(--p-primary-color);
}
.reminder-count {
  fill: var(--p-text-color);
  font-size: 9.5px;
  font-weight: 600;
}
</style>
