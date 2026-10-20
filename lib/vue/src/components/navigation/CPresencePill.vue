<template>
  <div
    v-if="people.length"
    class="inline-flex items-center gap-2 h-[34px] pl-1.5 pr-3 rounded-full border border-surface bg-emphasis"
    data-test-id="presence-pill"
  >
    <CAvatarStack :people="people" :max="3" />
    <span class="text-sm text-muted-color whitespace-nowrap" data-test-id="presence-count">
      {{ t('general.presence.here') }}
    </span>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import CAvatarStack from '../avatar/CAvatarStack.vue'
import type { AvatarPerson } from '../../utils/avatars'

// The topbar pill for who else has this screen's resource open: the people
// usePresence reports as avatars (three, then "+N" naming the rest on hover)
// and the word "here"; nothing when the user is alone. A status, so a pill.
defineProps<{ people: AvatarPerson[] }>()

const { t } = useI18n()
</script>
