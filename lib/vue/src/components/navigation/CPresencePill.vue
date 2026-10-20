<template>
  <CAvatarStack
    v-if="people.length"
    :people="people"
    :max="3"
    size="md"
    data-test-id="presence-pill"
  />
</template>

<script setup lang="ts">
import CAvatarStack from '../avatar/CAvatarStack.vue'
import type { AvatarPerson } from '../../utils/avatars'

// Who else has this screen's resource open, in the topbar: the people
// usePresence reports as avatars the height of the other topbar controls,
// three and then "+N" naming the rest on hover; nothing when the user is alone.
defineProps<{ people: AvatarPerson[] }>()
</script>
