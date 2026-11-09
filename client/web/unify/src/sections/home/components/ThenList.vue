<template>
  <section class="home-panel flex min-w-0 flex-col overflow-hidden" data-test-id="home-then">
    <div class="flex h-10 items-center gap-2 px-4">
      <span class="text-xs font-semibold uppercase tracking-widest text-muted-color">
        {{ $t('home.today.then') }}
      </span>
      <span class="flex-1" />
      <span class="text-caption">{{ $t('home.today.thenHint') }}</span>
    </div>

    <ThenRow
      v-for="item in items"
      :key="item.key"
      :item="item"
      :names="names"
      :projects="projects"
      @go="$emit('go', $event)"
    />

    <!-- What waits on someone else, folded away; unfolded, the same rows -->
    <div
      v-if="waiting.length"
      class="flex flex-col border-t border-surface bg-emphasis/50"
      data-test-id="home-then-waiting"
    >
      <div class="flex items-center gap-2 px-4 py-2.5 text-caption">
        <span class="flex-1">
          {{ $t('home.today.waiting', { count: waiting.length }, waiting.length) }}
        </span>
        <Button
          :label="showWaiting ? $t('home.today.waitingHide') : $t('home.today.waitingShow')"
          variant="link"
          size="small"
          class="!p-0"
          data-test-id="home-then-waiting-toggle"
          @click="showWaiting = !showWaiting"
        />
      </div>
      <template v-if="showWaiting">
        <ThenRow
          v-for="item in waiting"
          :key="item.key"
          :item="item"
          :names="names"
          :projects="projects"
          test-id="home-then-waiting-item"
          @go="$emit('go', $event)"
        />
      </template>
    </div>
  </section>
</template>

<script setup>
import { ref } from 'vue'
import ThenRow from './ThenRow.vue'

// What comes after Now, in Home's order, and what waits on someone else
// under it, folded.
defineProps({
  items: { type: Array, default: () => [] },
  waiting: { type: Array, default: () => [] },
  names: { type: Object, default: () => ({}) },
  projects: { type: Object, default: () => ({}) },
})

defineEmits(['go'])

const showWaiting = ref(false)
</script>
