<template>
  <div
    v-if="people.length"
    class="inline-flex items-center gap-2 h-[34px] pl-1.5 pr-3 rounded-full border border-surface bg-emphasis"
    :title="names"
    data-test-id="presence-pill"
  >
    <CAvatarStack :people="people" :max="3" :label="t('general.presence.label')" />
    <span class="text-sm text-muted-color whitespace-nowrap" data-test-id="presence-count">
      {{ t('general.presence.othersHere', people.length) }}
    </span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CAvatarStack from '../avatar/CAvatarStack.vue'
import type { AvatarPerson } from '../../utils/avatars'

// The topbar pill for who else has this screen's resource open: the people
// usePresence reports, nothing when the user is alone. A status, so a pill.
const props = defineProps<{ people: AvatarPerson[] }>()

const { t } = useI18n()

const names = computed(() => props.people.map(p => p.name).join(', '))
</script>
