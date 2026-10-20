<template>
  <CAvatarStack
    v-if="named.length"
    :people="named"
    :max="3"
    size="md"
    data-test-id="presence-pill"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CAvatarStack from '../avatar/CAvatarStack.vue'
import type { AvatarPerson } from '../../utils/avatars'

// Who else has this screen's resource open, in the topbar: the people
// usePresence reports as avatars the height of the other topbar controls,
// three and then "+N" naming the rest on hover; nothing when the user is alone.
const props = defineProps<{ people: AvatarPerson[] }>()

const { t } = useI18n()

// Each avatar's hover says the person is here, not just who they are.
const named = computed<AvatarPerson[]>(() =>
  props.people.map(p => ({ ...p, tooltip: t('general.presence.alsoHere', { name: p.name }) })),
)
</script>
