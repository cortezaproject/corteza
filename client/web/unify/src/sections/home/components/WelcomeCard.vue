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
      <StarterButtons :starters="starters" :describe="describe" @start="$emit('start', $event)" />
    </template>
  </section>
</template>

<script setup>
import StarterButtons from './StarterButtons.vue'

// The once-only welcome: places to start, or, for someone who can open
// nothing yet, what that means and who can change it.
defineProps({
  starters: { type: Array, default: () => [] },
  noAccess: { type: Boolean, default: false },
  // (app) => the line describing an application
  describe: { type: Function, default: () => '' },
})

defineEmits(['start', 'dismiss'])
</script>
