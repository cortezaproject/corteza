<template>
  <section
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col shadow-sm"
    :data-test-id="testId"
  >
    <div class="flex items-center gap-2.5">
      <span
        class="w-7 h-7 shrink-0 grid place-items-center rounded-md ring-1"
        :class="[tone.bg, tone.text, tone.ring]"
      >
        <i :class="[icon, 'text-sm']" />
      </span>
      <div class="flex-1 min-w-0 text-base font-semibold text-color">{{ title }}</div>
      <span
        class="shrink-0 text-xs font-bold rounded-full px-2 py-0.5"
        :class="items.length ? tone.pill : 'bg-emphasis text-muted-color'"
        :data-test-id="`${testId}-count`"
      >
        {{ items.length }}
      </span>
    </div>
    <p class="mt-1 text-sm text-muted-color">{{ text }}</p>
    <p
      v-if="!items.length"
      class="mt-3 rounded-lg border border-surface bg-emphasis/40 p-3.5 text-xs text-muted-color"
    >
      {{ emptyText }}
    </p>
    <ul v-else class="mt-3 flex flex-col gap-2">
      <li
        v-for="item in items"
        :key="item.id"
        class="rounded-lg border border-surface px-3 py-2.5 transition-colors hover:bg-emphasis"
        :data-test-id="`${testId}-item-${item.id}`"
      >
        <div class="flex items-start gap-2">
          <div
            class="flex-1 min-w-0 text-sm font-semibold text-color whitespace-normal break-words"
          >
            {{ item.name }}
          </div>
          <StatusPill v-if="item.status" :tone="item.status.tone" class="shrink-0">
            {{ item.status.label }}
          </StatusPill>
        </div>
        <div v-if="item.meta" class="mt-0.5 text-xs text-muted-color">{{ item.meta }}</div>
        <div v-if="item.modules?.length" class="mt-1.5 flex flex-wrap gap-1.5">
          <CTypeChip v-for="m in item.modules" :key="m.id" icon="pi pi-database">
            {{ m.name }}
          </CTypeChip>
        </div>
      </li>
    </ul>
  </section>
</template>

<script setup>
import { components, hue as hueOf } from '@planetcrust/human-vue'
import { computed } from 'vue'
import StatusPill from '../StatusPill.vue'

// One of the governance cards beside an AI system's identity: what of a kind
// of governed data the system uses, each item with its status, a meta line
// and the modules it is reached through, with its count, or why there is
// none.
const props = defineProps({
  title: { type: String, required: true },
  text: { type: String, required: true },
  emptyText: { type: String, required: true },
  icon: { type: String, required: true },
  hue: { type: String, required: true },
  items: { type: Array, default: () => [] },
  testId: { type: String, required: true },
})

const { CTypeChip } = components

const tone = computed(() => hueOf(props.hue))
</script>
