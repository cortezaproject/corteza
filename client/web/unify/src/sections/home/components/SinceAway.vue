<template>
  <section class="home-panel flex min-w-0 flex-col overflow-hidden" data-test-id="home-since">
    <div class="flex h-10 items-center gap-2 border-b border-surface px-4">
      <span
        class="text-xs font-semibold uppercase tracking-widest text-muted-color"
        data-test-id="home-since-label"
      >
        {{ heading }}
      </span>
      <span class="flex-1" />
      <Button
        :label="$t('home.today.sinceAll')"
        variant="link"
        size="small"
        class="!p-0"
        data-test-id="home-since-all"
        @click="$emit('see-all')"
      />
    </div>
    <CNotificationsDigest
      :notifications="notifications"
      :limit="3"
      grouped
      bare
      :empty-text="$t('home.today.sinceEmpty')"
      :places="places"
      :now="now"
      @open="(n, members) => $emit('open', n, members)"
    />
  </section>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { sinceLabel } from '../today'

const { CNotificationsDigest } = components

// What changed while the person was away: their unread notifications, one
// row per thing they are about, headed by how far back they go.
const props = defineProps({
  notifications: { type: Array, default: () => [] },
  // Each project's name by ID, for a row's source line.
  places: { type: Object, default: () => ({}) },
  now: { type: Number, required: true },
})

defineEmits(['open', 'see-all'])

const { t, locale } = useI18n()

const heading = computed(() => {
  const unread = props.notifications.filter(n => !n.readAt)
  const oldest = unread.reduce(
    (min, n) =>
      n.createdAt && (!min || new Date(n.createdAt) < min) ? new Date(n.createdAt) : min,
    null,
  )
  const since = sinceLabel(oldest, props.now) || { key: 'today' }
  if (since.key === 'weekday')
    return t('home.today.since.weekday', {
      day: since.at.toLocaleDateString(locale.value, { weekday: 'long' }),
    })
  if (since.key === 'date')
    return t('home.today.since.date', {
      date: since.at.toLocaleDateString(locale.value, { day: 'numeric', month: 'long' }),
    })
  return t(`home.today.since.${since.key}`)
})
</script>
