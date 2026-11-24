<template>
  <div class="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">
    <button
      v-for="(s, i) in starters"
      :key="i"
      type="button"
      class="flex flex-col gap-0.5 rounded-lg border border-surface bg-transparent p-3 text-start text-color transition-colors hover:border-primary hover:bg-emphasis cursor-pointer"
      data-test-id="home-welcome-starter"
      @click="$emit('start', s)"
    >
      <span class="text-item-title whitespace-normal break-words">{{ label(s) }}</span>
      <span class="text-caption whitespace-normal break-words">{{ hint(s) }}</span>
    </button>
  </div>
</template>

<script setup>
import { useI18n } from 'vue-i18n'

// Places to go from Home (band.js welcomeStarters), each a button with its
// name and one line about it: the welcome and the setup guide's last page.
const props = defineProps({
  starters: { type: Array, default: () => [] },
  // (app) => the line describing an application
  describe: { type: Function, default: () => '' },
})

defineEmits(['start'])

const { t } = useI18n()

function label(s) {
  if (s.kind === 'attention')
    return t('home.welcome.starters.attention', { count: s.count }, s.count)
  if (s.kind === 'ask') return t('home.welcome.starters.ask')
  return s.app.unify?.name || s.app.name
}

function hint(s) {
  if (s.kind === 'attention') return t('home.welcome.starters.attentionHint')
  if (s.kind === 'ask') return t('home.welcome.starters.askHint')
  return props.describe(s.app)
}
</script>
