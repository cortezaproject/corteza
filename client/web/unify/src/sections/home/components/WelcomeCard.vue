<template>
  <section class="home-band flex flex-col gap-3 p-5" data-test-id="home-welcome">
    <div class="flex items-start gap-3">
      <h2 class="m-0 flex-1 text-xl font-semibold text-color">
        {{ $t('home.welcome.title') }}
      </h2>
      <Button
        v-if="!noAccess"
        icon="pi pi-times"
        variant="text"
        severity="secondary"
        size="small"
        :aria-label="$t('home.welcome.dismiss')"
        data-test-id="home-welcome-dismiss"
        @click="$emit('dismiss')"
      />
    </div>

    <template v-if="noAccess">
      <p class="m-0 text-body">{{ $t('home.welcome.noAccess') }}</p>
      <p class="m-0 text-description">{{ $t('home.welcome.noAccessWho') }}</p>
    </template>

    <template v-else>
      <p class="m-0 text-description">{{ $t('home.welcome.lead') }}</p>
      <div class="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">
        <button
          v-for="(s, i) in starters"
          :key="i"
          type="button"
          class="flex flex-col gap-0.5 rounded-lg border border-surface bg-transparent p-3 text-left text-color transition-colors hover:border-primary hover:bg-emphasis cursor-pointer"
          data-test-id="home-welcome-starter"
          @click="$emit('start', s)"
        >
          <span class="text-item-title whitespace-normal break-words">{{ label(s) }}</span>
          <span class="text-caption whitespace-normal break-words">{{ hint(s) }}</span>
        </button>
      </div>
    </template>
  </section>
</template>

<script setup>
import { useI18n } from 'vue-i18n'

// The once-only welcome: places to start, or, for someone who can open
// nothing yet, what that means and who can change it.
const props = defineProps({
  starters: { type: Array, default: () => [] },
  noAccess: { type: Boolean, default: false },
  // (app) => the line describing an application
  describe: { type: Function, default: () => '' },
})

defineEmits(['start', 'dismiss'])

const { t } = useI18n()

function label(s) {
  if (s.kind === 'attention') return t('home.welcome.starters.attention', { count: s.count })
  if (s.kind === 'ask') return t('home.welcome.starters.ask')
  return s.app.unify?.name || s.app.name
}

function hint(s) {
  if (s.kind === 'attention') return t('home.welcome.starters.attentionHint')
  if (s.kind === 'ask') return t('home.welcome.starters.askHint')
  return props.describe(s.app)
}
</script>
