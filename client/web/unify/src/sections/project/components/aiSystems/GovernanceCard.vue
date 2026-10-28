<template>
  <CPanel :icon="icon" :hue="hue" :title="title" :description="text" :data-test-id="testId">
    <template #actions>
      <span
        class="text-xs font-bold rounded-full px-2 py-0.5"
        :class="items.length ? tone.pill : 'bg-emphasis text-muted-color'"
        :data-test-id="`${testId}-count`"
      >
        {{ count ?? items.length }}
      </span>
    </template>
    <p
      v-if="!items.length"
      class="rounded-lg border border-surface bg-emphasis/40 p-3.5 text-xs text-muted-color"
    >
      {{ emptyText }}
    </p>
    <ul v-else class="flex flex-col gap-2">
      <li
        v-for="item in items"
        :key="item.id"
        class="rounded-lg border border-surface px-3 py-2.5 transition-colors hover:bg-emphasis"
        :data-test-id="`${testId}-item-${item.id}`"
      >
        <slot name="item" :item="item">
          <div class="flex items-start gap-2">
            <div class="flex-1 min-w-0 text-item-title">
              {{ item.name }}
            </div>
            <StatusPill v-if="item.status" :tone="item.status.tone" class="shrink-0">
              {{ item.status.label }}
            </StatusPill>
          </div>
          <div v-if="item.meta" class="mt-0.5 text-caption">
            {{ item.meta }}
          </div>
          <div v-if="item.detail" class="mt-0.5 text-xs text-color whitespace-normal break-words">
            {{ item.detail }}
          </div>
          <div v-if="item.modules?.length" class="mt-1.5 flex flex-wrap gap-1.5">
            <ModuleChip v-for="m in item.modules" :key="m.id" :module="m" />
          </div>
        </slot>
      </li>
    </ul>
  </CPanel>
</template>

<script setup>
import { components, hue as hueOf } from '@planetcrust/human-vue'
import { computed } from 'vue'
import ModuleChip from '../shared/ModuleChip.vue'
import StatusPill from '../StatusPill.vue'

const { CPanel } = components

// One of the governance cards beside an AI system's identity: what of a kind
// of governed data the system uses, each item with its status, a meta line
// and the modules it is reached through (or as the `item` slot draws it),
// with its count, or why there is none.
const props = defineProps({
  title: { type: String, required: true },
  text: { type: String, required: true },
  emptyText: { type: String, required: true },
  icon: { type: String, required: true },
  hue: { type: String, required: true },
  items: { type: Array, default: () => [] },
  // What the badge counts, when not the items themselves.
  count: { type: Number, default: null },
  testId: { type: String, required: true },
})

const tone = computed(() => hueOf(props.hue))
</script>
