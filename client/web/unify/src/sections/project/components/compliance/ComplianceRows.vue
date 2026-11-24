<template>
  <CPanel flush :data-test-id="testId">
    <CEmptyState v-if="!rows.length" :data-test-id="`${testId}-empty`">
      {{ emptyText }}
    </CEmptyState>
    <div v-else class="divide-y divide-surface">
      <button
        v-for="s in rows"
        :key="s.id"
        type="button"
        class="group w-full flex flex-wrap md:flex-nowrap items-center gap-x-3 gap-y-2 px-4 py-3 text-start hover:bg-emphasis"
        :data-test-id="`compliance-row-${s.id}`"
        @click="$emit('open', s)"
      >
        <CIconTile :icon="s.regime.icon" :hue="s.regime.hue" tile="soft" lift size="sm" />
        <span class="flex-1 min-w-0 flex flex-col gap-1">
          <span class="flex flex-wrap items-center gap-2">
            <span class="text-body font-semibold whitespace-normal break-words">
              {{ s.obligationOf?.name || s.obligation }}
            </span>
            <CPill :tone="STATUS_TONE[s.status]" :data-test-id="`compliance-status-${s.id}`">
              {{ word(s.regime.key, `status.${s.status}`) }}
            </CPill>
          </span>
          <span class="text-caption whitespace-normal break-words">{{ metaLine(s) }}</span>
          <span
            v-if="coverage"
            class="flex flex-wrap items-center gap-x-3 gap-y-1"
            :data-test-id="`compliance-coverage-${s.id}`"
          >
            <span class="w-28 h-1.5 rounded-full bg-emphasis overflow-hidden">
              <span
                class="block h-full rounded-full"
                :class="coverOf(s).gaps ? 'bg-amber-500' : 'bg-green-600'"
                :style="{ width: `${coverOf(s).pct}%` }"
              />
            </span>
            <span
              class="text-xs font-semibold"
              :class="
                coverOf(s).gaps
                  ? 'text-amber-700 dark:text-amber-400'
                  : 'text-green-700 dark:text-green-400'
              "
            >
              {{ coverageLine(s) }}
            </span>
          </span>
        </span>
        <span
          class="text-sm md:text-end md:w-72 md:shrink-0 whitespace-normal break-words"
          :class="
            s.status === 'overdue'
              ? 'font-semibold text-red-600 dark:text-red-400'
              : 'text-muted-color'
          "
          :data-test-id="`compliance-date-${s.id}`"
        >
          {{ dateLine(s) }}
        </span>
        <i class="pi pi-chevron-right text-xs text-muted-color" aria-hidden="true" />
      </button>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { useComplyWordsFor } from '../../composables/useComplyWords'
import { STATUS_TONE } from '../../config/comply'
import { coverOf } from '../../config/compliance'
import { formatDay } from '../../utils/time'

const { CEmptyState, CIconTile, CPanel, CPill } = components

// Comply records as rows: what each answers and where it stands, its regime
// (unless `regimeShown` is off, on one regime's list), article, ref and
// version, how much of it is sourced when `coverage` is on, and when it is due
// or went out.
const props = defineProps({
  rows: { type: Array, required: true },
  coverage: { type: Boolean, default: false },
  regimeShown: { type: Boolean, default: true },
  emptyText: { type: String, default: '' },
  versionName: { type: Function, required: true },
  testId: { type: String, default: 'compliance-rows' },
})

defineEmits(['open'])

const { t, locale } = useI18n()
const word = useComplyWordsFor()

const day = at => formatDay(at, locale.value)

const metaLine = s =>
  [
    props.regimeShown ? t(`project.console.sections.${s.regime.key}`) : '',
    s.obligationOf?.art,
    s.ref,
    props.versionName(s.revisionID),
  ]
    .filter(Boolean)
    .join(' · ')

const coverageLine = s => {
  const { total, filled, gaps } = coverOf(s)
  return gaps
    ? word(s.regime.key, 'list.coverage', { filled, total, gaps }, gaps)
    : word(s.regime.key, 'list.coverageAll', { total })
}

const dateLine = s => {
  if (s.submittedAt) return word(s.regime.key, 'list.submittedOn', { day: day(s.submittedAt) })
  if (!s.dueAt) return word(s.regime.key, 'list.noDeadline')
  const due = word(s.regime.key, 'list.due', { day: day(s.dueAt) })
  return s.dueNote ? `${due} · ${s.dueNote}` : due
}
</script>
