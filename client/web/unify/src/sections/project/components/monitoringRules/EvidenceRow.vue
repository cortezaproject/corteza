<template>
  <div class="border-b border-surface last:border-b-0" :data-test-id="testId">
    <div class="flex items-center gap-3 px-3 py-2">
      <span class="shrink-0 font-mono text-xs text-muted-color">
        {{ formatClock(row.at, locale) }}
      </span>
      <span class="flex-1 min-w-0 text-sm text-color whitespace-normal break-words">
        {{ row.description || eventLabel(row.event, titles) }}
      </span>
      <CTypeChip
        v-if="tag"
        class="shrink-0"
        :icon="tag === 'rule' ? 'pi pi-wave-pulse' : 'pi pi-folder'"
        :data-test-id="`${testId}-tag`"
      >
        {{ $t(`${E}.tags.${tag}`) }}
      </CTypeChip>
      <CPill v-if="outside" class="shrink-0" :data-test-id="`${testId}-outside`">
        {{ $t(`${E}.related.outside`) }}
      </CPill>
      <span class="shrink-0 text-xs text-muted-color whitespace-nowrap">{{ offsetLabel }}</span>
      <Button
        :icon="open ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
        size="small"
        severity="secondary"
        variant="text"
        rounded
        :aria-label="$t(`${E}.showMeta`)"
        :aria-expanded="open"
        :data-test-id="`${testId}-toggle`"
        @click="open = !open"
      />
    </div>
    <dl
      v-if="open"
      class="grid gap-x-4 gap-y-2 px-3 pb-3 pt-1 sm:grid-cols-2"
      :data-test-id="`${testId}-meta`"
    >
      <div v-for="d in details" :key="d.label" class="min-w-0">
        <dt class="text-xs font-semibold uppercase tracking-wide text-muted-color">
          {{ d.label }}
        </dt>
        <dd class="text-xs text-color whitespace-normal break-words">{{ d.value }}</dd>
      </div>
      <div v-for="m in meta" :key="m.key" class="min-w-0">
        <dt class="text-xs font-semibold uppercase tracking-wide text-muted-color">
          {{ $t(`${E}.meta.${m.key}`) }}
        </dt>
        <dd class="font-mono text-xs text-color break-all">{{ m.value }}</dd>
      </div>
    </dl>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { EVENT_TITLES, eventLabel, offsetWords } from '../../config/monitoringRules'
import { formatClock } from '../../utils/time'

// One logged event in the Evidence modal: when, what, how far from the
// firing, and on request what was logged about it.
const props = defineProps({
  row: { type: Object, required: true },
  actors: { type: Object, default: () => ({}) },
  // 'rule' or 'project' marks whose event it is in the all-activity list.
  tag: { type: String, default: '' },
  // Labelled lines shown above what was logged, e.g. why a related event is
  // listed.
  details: { type: Array, default: () => [] },
  // Marks a related run's event that fell outside the window.
  outside: { type: Boolean, default: false },
  testId: { type: String, default: 'mr-evidence-row' },
})

const { CPill, CTypeChip } = components

const E = 'project.console.monitoringRules.evidence'
const { t, locale } = useI18n()

const open = ref(false)
const titleMap = inject(EVENT_TITLES, ref(null))
const titles = computed(() => titleMap.value)

const offsetLabel = computed(() => {
  const { key, count } = offsetWords(props.row.offset)
  return t(`${E}.offset.${key}`, { count }, count)
})

const meta = computed(() =>
  [
    ['event', eventLabel(props.row.event, titles.value)],
    ['description', props.row.description],
    ['severity', props.row.severity],
    ['resource', props.row.resource],
    ['actor', props.row.actorID ? props.actors[props.row.actorID] || props.row.actorID : ''],
    ['trace', props.row.traceID],
  ]
    .filter(([, value]) => value)
    .map(([key, value]) => ({ key, value })),
)
</script>
