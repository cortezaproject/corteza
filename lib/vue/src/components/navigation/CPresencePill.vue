<template>
  <div
    v-if="people.length"
    class="inline-flex items-center h-[34px] px-1.5 rounded-full border border-surface bg-emphasis"
    data-test-id="presence-pill"
  >
    <CAvatarStack :people="people" :max="3" />
  </div>
</template>

<script setup lang="ts">
import CAvatarStack from '../avatar/CAvatarStack.vue'
import type { AvatarPerson } from '../../utils/avatars'

// The topbar pill for who else has this screen's resource open: the people
// usePresence reports as avatars, three and then "+N" naming the rest on
// hover; nothing when the user is alone. A status, so a pill.
defineProps<{ people: AvatarPerson[] }>()
</script>
