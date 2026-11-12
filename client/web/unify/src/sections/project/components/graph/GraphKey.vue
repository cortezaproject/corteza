<template>
  <CPanel
    flush
    class="w-[21rem] max-w-[calc(100vw-4rem)] shadow-xl"
    role="dialog"
    :aria-label="t(`${K}.title`)"
    data-test-id="dependency-key"
  >
    <div class="flex flex-col gap-2 px-4 py-3.5">
      <div class="flex items-center justify-between gap-2">
        <span class="text-sm font-semibold text-color">{{ t(`${K}.title`) }}</span>
        <Button
          icon="pi pi-times"
          :aria-label="t('general.label.close')"
          severity="secondary"
          text
          rounded
          size="small"
          data-test-id="dependency-key-close"
          @click="$emit('close')"
        />
      </div>
      <div
        v-for="r in rows"
        :key="r.key"
        class="flex items-center gap-2.5 text-xs leading-snug text-color"
        :data-test-id="`dependency-key-${r.key}`"
      >
        <span class="shrink-0 w-9 flex justify-center">
          <svg
            v-if="r.line"
            width="34"
            height="10"
            aria-hidden="true"
            :style="{ opacity: r.faded ? 0.5 : 1 }"
          >
            <path
              d="M2 5 H26"
              fill="none"
              :stroke="r.line"
              :stroke-width="r.bold ? 2 : 1.5"
              :stroke-dasharray="r.dashed ? '5 4' : undefined"
            />
            <path d="M25 1.5 L32 5 L25 8.5 z" :fill="r.line" />
          </svg>
          <span
            v-else-if="r.key === 'every'"
            class="w-7 h-3.5 rounded border border-dashed border-surface-400"
          />
          <span
            v-else-if="r.key === 'counts'"
            class="flex items-center gap-1 text-[0.6rem] font-semibold text-muted-color tabular-nums"
          >
            <span class="w-4 h-4 grid place-items-center rounded-full border border-surface">
              2
            </span>
            <span class="w-4 h-4 grid place-items-center rounded-full border border-surface">
              7
            </span>
          </span>
          <span
            v-else
            class="rounded-full px-1.5 text-[0.65rem] font-bold bg-red-100 text-red-700 dark:bg-red-950 dark:text-red-300"
          >
            2
          </span>
        </span>
        <span class="whitespace-normal break-words">{{ t(`${K}.${r.key}`) }}</span>
      </div>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// What the dependency map's lines, boxes and counts mean, for the ones it
// draws: `has` says which of wildcard links, "every one of a kind" nodes,
// problems and access links are on the map; `colors` are the map's own.
// `quiet` explains the link counts in place of faded links.
const props = defineProps({
  has: { type: Object, required: true },
  colors: { type: Object, required: true },
  quiet: { type: Boolean, default: false },
})

defineEmits(['close'])

const { CPanel } = components
const { t } = useI18n()
const K = 'project.console.graph.key'

const rows = computed(() =>
  [
    { key: 'uses', line: props.colors.off },
    props.has.wildcard && { key: 'wholeKind', line: props.colors.off, dashed: true },
    props.has.every && { key: 'every' },
    { key: 'selected', line: props.colors.on, bold: true },
    props.quiet ? { key: 'counts' } : { key: 'faded', line: props.colors.off, faded: true },
    props.has.access && { key: 'access', line: props.colors.access, bold: true },
    props.has.problems && { key: 'problems' },
  ].filter(Boolean),
)
</script>
