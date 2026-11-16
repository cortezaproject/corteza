<template>
  <div class="flex flex-col gap-4" data-test-id="compliance-overview">
    <section class="flex flex-col gap-2">
      <h2 class="text-xs font-bold tracking-widest uppercase text-muted-color">
        {{ $t(`${C}.overview.regimes`) }}
      </h2>
      <div class="grid gap-3 grid-cols-[repeat(auto-fit,minmax(13rem,1fr))]">
        <CCard
          v-for="r in cards"
          :key="r.key"
          :title="r.name"
          :icon="r.icon"
          :hue="r.hue"
          clickable
          :data-test-id="`compliance-card-${r.key}`"
          @click="$emit('open-section', r.key)"
        >
          <div class="flex flex-col gap-3">
            <span
              class="self-center grid place-items-center w-24 h-24 rounded-full"
              :style="r.ring"
            >
              <span
                class="w-[4.25rem] h-[4.25rem] rounded-full bg-surface flex flex-col items-center justify-center leading-none"
              >
                <span
                  class="text-2xl font-semibold tabular-nums"
                  :class="r.todo ? 'text-color' : 'text-muted-color'"
                  :data-test-id="`compliance-card-${r.key}-todo`"
                >
                  {{ r.total ? r.todo : '—' }}
                </span>
                <span
                  class="mt-1 text-[0.6rem] font-bold tracking-widest uppercase text-muted-color"
                >
                  {{ $t(`${C}.overview.${r.total ? 'todo' : 'none'}`) }}
                </span>
              </span>
            </span>
            <span class="flex flex-col gap-1">
              <span
                v-for="p in r.legend"
                :key="p.key"
                class="flex items-center gap-2 text-xs"
                :data-test-id="`compliance-card-${r.key}-${p.key}`"
              >
                <span class="w-2 h-2 rounded-full shrink-0" :style="{ background: p.color }" />
                <span class="flex-1 min-w-0 text-muted-color whitespace-normal break-words">
                  {{ p.label }}
                </span>
                <span class="font-semibold tabular-nums text-color">{{ p.count }}</span>
              </span>
            </span>
          </div>
        </CCard>
      </div>
    </section>

    <section class="flex flex-col gap-2">
      <h2 class="text-xs font-bold tracking-widest uppercase text-muted-color">
        {{ $t(`${C}.overview.obligations`) }}
      </h2>
      <div class="grid gap-3 grid-cols-[repeat(auto-fit,minmax(20rem,1fr))]">
        <CPanel data-test-id="compliance-obligations">
          <div class="flex flex-wrap gap-x-7 gap-y-3">
            <div v-for="s in stats" :key="s.key">
              <div
                class="text-2xl font-semibold tabular-nums"
                :class="s.tone"
                :data-test-id="`compliance-stat-${s.key}`"
              >
                {{ s.value }}
              </div>
              <div class="text-caption">{{ $t(`${C}.overview.stats.${s.key}`) }}</div>
            </div>
          </div>
          <h3 class="mt-5 mb-2.5 text-xs font-bold tracking-widest uppercase text-muted-color">
            {{ $t(`${C}.overview.sourcedHeading`) }}
          </h3>
          <div class="flex flex-col gap-2.5">
            <div
              v-for="b in bars"
              :key="b.key"
              class="flex items-center gap-2.5 text-sm"
              :data-test-id="`compliance-bar-${b.key}`"
            >
              <span class="w-2 h-2 rounded-full shrink-0" :style="{ background: b.color }" />
              <span class="w-28 shrink-0 whitespace-normal break-words">{{ b.name }}</span>
              <span class="flex-1 min-w-0 h-2.5 rounded-full bg-emphasis overflow-hidden">
                <span
                  class="block h-full rounded-full"
                  :style="{ width: `${b.pct}%`, background: b.color }"
                />
              </span>
              <span class="shrink-0 text-xs font-semibold tabular-nums text-muted-color">
                {{ b.value }}
              </span>
            </div>
          </div>
        </CPanel>

        <CPanel flush data-test-id="compliance-activity">
          <div class="px-4 pt-3 pb-2 border-b border-surface">
            <span class="text-item-title">{{ $t(`${C}.overview.activity`) }}</span>
          </div>
          <CEmptyState v-if="!activity.length" data-test-id="compliance-activity-empty">
            {{ $t(`${C}.overview.noActivity`) }}
          </CEmptyState>
          <div v-else class="divide-y divide-surface">
            <button
              v-for="(a, i) in activity"
              :key="`${a.sub.id}-${a.kind}`"
              type="button"
              class="group w-full flex items-start gap-3 px-4 py-3 text-start hover:bg-emphasis"
              :data-test-id="`compliance-activity-${i}`"
              @click="$emit('open', a.sub)"
            >
              <CIconTile
                :icon="a.sub.regime.icon"
                :hue="a.sub.regime.hue"
                tile="soft"
                lift
                size="sm"
              />
              <span class="flex-1 min-w-0">
                <span class="block text-sm whitespace-normal break-words">
                  {{ a.verb }}
                  <strong class="font-semibold">{{ a.what }}</strong>
                </span>
                <span class="block mt-1 text-caption">{{ a.when }}</span>
              </span>
            </button>
          </div>
        </CPanel>
      </div>
    </section>

    <section class="flex flex-col gap-2">
      <div class="flex items-center gap-2">
        <h2 class="flex-1 text-xs font-bold tracking-widest uppercase text-muted-color">
          {{ $t(`${C}.overview.deadlines`) }}
        </h2>
        <Button
          v-if="deadlines.length > DEADLINES_SHOWN"
          :label="$t(`${C}.overview.allDeadlines`, { count: deadlines.length })"
          size="small"
          severity="secondary"
          variant="text"
          data-test-id="compliance-deadlines-all"
          @click="$emit('open-section', 'deadlines')"
        />
      </div>
      <ComplianceRows
        :rows="deadlines.slice(0, DEADLINES_SHOWN)"
        :empty-text="$t(`${C}.empty.deadlines`)"
        :version-name="versionName"
        test-id="compliance-deadlines"
        @open="$emit('open', $event)"
      />
    </section>
  </div>
</template>

<script setup>
import { components, HUES } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useComplyWordsFor } from '../../composables/useComplyWords'
import {
  activityOf,
  deadlinesOf,
  ringParts,
  ringStops,
  todoCount,
  totalsOf,
} from '../../config/compliance'
import { useConsoleStore } from '../../stores/console'
import { formatDay } from '../../utils/time'
import ComplianceRows from './ComplianceRows.vue'

const { CCard, CEmptyState, CIconTile, CPanel } = components

// The Compliance overview of one project: a ring per regime by record
// status with what is still to do at its centre, the items the project
// sourced and those needing a person, the latest compliance activity, and
// the deadlines, overdue first.
const props = defineProps({
  regimes: { type: Array, required: true },
  records: { type: Array, required: true },
  versionName: { type: Function, required: true },
})

defineEmits(['open', 'open-section'])

const C = 'project.console.compliance'
const DEADLINES_SHOWN = 6

const { t, locale } = useI18n()
const word = useComplyWordsFor()
const store = useConsoleStore()

const regimeName = r => t(`project.console.sections.${r.key}`)
const legendLabel = (r, part) =>
  part === 'drafted' ? t(`${C}.ring.drafted`) : word(r.key, `status.${part}`)

const cards = computed(() =>
  props.regimes.map(r => {
    const total = r.subs.length
    const todo = todoCount(r.subs)
    return {
      key: r.key,
      icon: r.icon,
      hue: r.hue,
      name: regimeName(r),
      total,
      todo,
      ring: { background: `conic-gradient(${ringStops(r.subs)})` },
      legend: ringParts(r.subs).map(p => ({
        key: p.key,
        count: p.count,
        color: p.color,
        label: legendLabel(r, p.key),
      })),
    }
  }),
)

const stats = computed(() => {
  const { records, sourced, human } = totalsOf(props.records)
  return [
    { key: 'records', value: records, tone: 'text-color' },
    { key: 'sourced', value: sourced, tone: 'text-color' },
    {
      key: 'human',
      value: human,
      tone: human ? 'text-amber-700 dark:text-amber-400' : 'text-green-700 dark:text-green-400',
    },
  ]
})

const bars = computed(() =>
  props.regimes.map(r => {
    const { items, sourced } = totalsOf(r.subs)
    return {
      key: r.key,
      name: regimeName(r),
      color: HUES[r.hue].stroke,
      pct: items ? Math.round((sourced / items) * 100) : 0,
      value: items ? `${sourced} / ${items}` : t(`${C}.overview.noItems`),
    }
  }),
)

const nameOf = id =>
  Number(id) ? store.userById(id)?.name || t(`${C}.activity.someone`) : t(`${C}.activity.human`)

const activity = computed(() =>
  activityOf(props.records).map(e => {
    const s = e.sub
    const o = s.obligationOf
    return {
      ...e,
      verb:
        e.kind === 'generated'
          ? t(`${C}.activity.generated`, { who: nameOf(e.actorID) })
          : t(`${C}.activity.marked`, { status: word(s.regime.key, `status.${e.kind}`) }),
      what: [o?.art, o?.name || s.obligation].filter(Boolean).join(' — '),
      when: [formatDay(e.at, locale.value), regimeName(s.regime), s.ref].join(' · '),
    }
  }),
)

const deadlines = computed(() => deadlinesOf(props.records))
</script>
