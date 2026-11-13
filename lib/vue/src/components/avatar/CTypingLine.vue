<template>
  <span
    class="inline-flex items-center gap-2 min-w-0 min-h-[22px] text-xs text-muted-color"
    aria-live="polite"
    data-test-id="typing-line"
  >
    <template v-if="shown.length">
      <CAvatarStack :people="shown" :max="3" size="sm" />
      <span class="whitespace-normal break-words" data-typing-part="text">{{ text }}</span>
      <span class="flex gap-[3px] shrink-0" aria-hidden="true">
        <span v-for="i in 3" :key="i" class="typing-dot" />
      </span>
    </template>
  </span>
</template>

<script setup lang="ts">
import { computed, inject, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CAvatarStack from './CAvatarStack.vue'
import { useUserResolver } from '../../composables/useUserResolver'
import { userAvatarPerson, type AvatarPerson } from '../../utils/avatars'
import type { TypingPerson } from '../../stores/usePresenceStore'

// Who else is writing here right now, as small avatars and a line saying so:
// "Ana is typing", "Ana and Bo are typing", "Ana, Bo and 2 others are typing",
// with three pulsing dots. It keeps its height when nobody is, so what sits
// around it does not move.
defineOptions({ name: 'CTypingLine' })

const props = withDefaults(defineProps<{ people?: TypingPerson[] }>(), { people: () => [] })

const { t } = useI18n()
const { resolveUsers, findCached } = useUserResolver()
const $SystemAPI = inject<any>('$SystemAPI', null)

watch(
  () => props.people.map(p => p.id),
  ids => void (ids.length && resolveUsers(ids).catch(() => {})),
  { immediate: true },
)

const shown = computed<AvatarPerson[]>(() =>
  props.people.map(p => {
    const u = findCached(p.id)
    return u ? userAvatarPerson($SystemAPI?.baseURL || '', u) : { id: p.id, name: p.name || p.id }
  }),
)

const text = computed(() => {
  const [first, second] = shown.value.map(p => p.name)
  const count = shown.value.length
  if (count === 1) return t('general.typing.one', { name: first })
  if (count === 2) return t('general.typing.two', { first, second })
  return t('general.typing.more', { first, second, count: count - 2 }, count - 2)
})
</script>

<style scoped>
.typing-dot {
  width: 4px;
  height: 4px;
  border-radius: 9999px;
  background: currentColor;
  animation: typing-blink 1.2s infinite;
}

.typing-dot:nth-child(2) {
  animation-delay: 0.2s;
}

.typing-dot:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes typing-blink {
  0%,
  80%,
  100% {
    opacity: 0.25;
  }

  40% {
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .typing-dot {
    animation: none;
    opacity: 0.6;
  }
}
</style>
