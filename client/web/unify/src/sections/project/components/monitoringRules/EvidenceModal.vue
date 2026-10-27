<template>
  <Dialog
    :visible="!!firing"
    modal
    :style="{ width: '46rem' }"
    :breakpoints="{ '768px': '95vw' }"
    :draggable="false"
    data-test-id="mr-evidence"
    @update:visible="$event || $emit('close')"
  >
    <template #header>
      <div class="flex items-center gap-3 min-w-0">
        <span
          class="shrink-0 grid place-items-center w-9 h-9 rounded-lg ring-1"
          :class="[BLUE.bg, BLUE.ring, BLUE.text]"
        >
          <i class="pi pi-file" />
        </span>
        <div class="flex flex-col min-w-0">
          <span class="text-base font-semibold text-color">{{ $t(`${E}.title`) }}</span>
          <span class="text-sm text-muted-color whitespace-normal break-words">
            {{ rule.name || $t(`${T}.untitled`) }}
          </span>
        </div>
      </div>
    </template>

    <div v-if="failed" class="text-sm text-muted-color" data-test-id="mr-evidence-failed">
      {{ $t(`${E}.loadFailed`) }}
    </div>

    <div v-else-if="evidence" class="flex flex-col gap-4">
      <div
        class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-surface bg-emphasis px-3 py-2 text-sm"
      >
        <span class="font-semibold text-color" data-test-id="mr-evidence-matched">
          {{ $t(`${E}.matched`, { count: evidence.matched }, evidence.matched) }}
        </span>
        <span class="text-muted-color" data-test-id="mr-evidence-anchor">
          {{ $t(`${E}.anchor`, { at: formatStamp(evidence.firedAt, locale) }) }}
        </span>
      </div>

      <section
        v-for="g in evidence.groups"
        :key="g.step"
        class="rounded-xl border border-surface overflow-hidden"
        :data-test-id="`mr-evidence-group-${g.step}`"
      >
        <div
          class="flex flex-wrap items-center gap-2 px-3 py-2.5 bg-emphasis border-b border-surface"
        >
          <div class="flex flex-col min-w-0 flex-1">
            <span class="text-sm font-semibold text-color whitespace-normal break-words">
              {{ groupLabel(g) }}
            </span>
          </div>
          <span
            v-if="g.scope"
            class="text-xs text-muted-color whitespace-normal break-words max-w-xs"
          >
            {{ g.scope }}
          </span>
          <span class="text-xs font-semibold text-muted-color whitespace-nowrap">
            {{ $t(`${E}.events`, { count: g.rows.length }, g.rows.length) }}
          </span>
        </div>
        <EvidenceRow
          v-for="r in g.rows"
          :key="r.actionID"
          :row="r"
          :actors="evidence.actors"
          :test-id="`mr-evidence-row-${r.actionID}`"
        />
      </section>

      <section class="flex flex-col gap-3">
        <CInputToggleCard
          v-model="related"
          class="w-full max-w-none"
          :label="$t(`${R}.title`)"
          :description="relatedHint"
          :disabled="!evidence.aiSystemID"
          data-test-id="mr-evidence-related"
        />

        <template v-if="related && evidence.aiSystemID">
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
            <div class="flex items-center gap-2">
              <span class="text-xs font-semibold uppercase tracking-wide text-muted-color">
                {{ $t(`${E}.all.within`) }}
              </span>
              <ScopeSegment
                v-model="relatedMinutes"
                :options="windowOptions"
                test-id="mr-evidence-related-window"
              />
            </div>
            <div class="flex items-center gap-2">
              <span class="text-xs font-semibold uppercase tracking-wide text-muted-color">
                {{ $t(`${R}.show`) }}
              </span>
              <ScopeSegment
                v-model="relatedScope"
                :options="scopeOptions"
                test-id="mr-evidence-related-scope"
              />
            </div>
          </div>

          <div
            v-if="!loading && rel && !rel.system.length && !rel.runs.length"
            class="text-sm text-muted-color"
            data-test-id="mr-evidence-related-none"
          >
            {{ $t(`${R}.none`) }}
          </div>
          <template v-else-if="rel">
            <section
              v-if="rel.system.length"
              class="rounded-xl border border-surface overflow-hidden"
              data-test-id="mr-evidence-related-system"
            >
              <div
                class="flex flex-wrap items-center gap-2 px-3 py-2.5 bg-emphasis border-b border-surface"
              >
                <div class="flex flex-col min-w-0 flex-1">
                  <span class="text-sm font-semibold text-color whitespace-normal break-words">
                    {{ $t(`${R}.system.title`, { system: systemName }) }}
                  </span>
                  <span class="text-xs text-muted-color whitespace-normal break-words">
                    {{ $t(`${R}.system.hint`) }}
                  </span>
                </div>
                <span class="text-xs font-semibold text-muted-color whitespace-nowrap">
                  {{ $t(`${E}.events`, { count: rel.system.length }, rel.system.length) }}
                </span>
              </div>
              <EvidenceRow
                v-for="r in rel.system"
                :key="r.actionID"
                :row="r"
                :actors="evidence.actors"
                :details="systemDetails(r)"
                :test-id="`mr-evidence-related-system-${r.actionID}`"
              />
            </section>

            <section
              v-for="(run, i) in rel.runs"
              :key="run.traceID"
              class="rounded-xl border border-surface overflow-hidden"
              :data-test-id="`mr-evidence-related-run-${i}`"
            >
              <div
                class="flex flex-wrap items-center gap-2 px-3 py-2.5 bg-emphasis border-b border-surface"
              >
                <div class="flex flex-col min-w-0 flex-1">
                  <span
                    class="text-sm font-semibold text-color whitespace-normal break-words"
                    :data-test-id="`mr-evidence-related-run-${i}-title`"
                  >
                    {{ runLabel(run) }}
                  </span>
                  <span
                    class="text-xs text-muted-color whitespace-normal break-words"
                    :data-test-id="`mr-evidence-related-run-${i}-hint`"
                  >
                    {{ runHint(run) }}
                  </span>
                </div>
                <span class="text-xs font-semibold text-muted-color whitespace-nowrap">
                  {{ $t(`${E}.events`, { count: run.rows.length }, run.rows.length) }}
                </span>
              </div>
              <EvidenceRow
                v-for="r in run.rows"
                :key="r.actionID"
                :row="r"
                :actors="evidence.actors"
                :outside="!r.inside"
                :details="runDetails(run, r)"
                :test-id="`mr-evidence-related-run-${i}-${r.actionID}`"
              />
            </section>

            <span v-if="rel.truncated" class="text-xs text-muted-color">
              {{ $t(`${R}.truncated`) }}
            </span>
          </template>
        </template>
      </section>

      <section class="flex flex-col gap-3">
        <CInputToggleCard
          v-model="all"
          class="w-full max-w-none"
          :label="$t(`${E}.all.title`)"
          :description="$t(`${E}.all.${all ? 'hintOn' : 'hintOff'}`)"
          data-test-id="mr-evidence-all"
        />

        <template v-if="all">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <span class="text-xs font-semibold uppercase tracking-wide text-muted-color">
                {{ $t(`${E}.all.within`) }}
              </span>
              <ScopeSegment
                v-model="minutes"
                :options="windowOptions"
                test-id="mr-evidence-window"
              />
            </div>
            <span
              v-if="!loading"
              class="text-xs text-muted-color"
              data-test-id="mr-evidence-all-count"
            >
              {{
                $t(
                  `${E}.all.count`,
                  { count: evidence.around.length, minutes },
                  evidence.around.length,
                )
              }}
            </span>
          </div>

          <div
            v-if="!loading && !evidence.around.length"
            class="text-sm text-muted-color"
            data-test-id="mr-evidence-all-none"
          >
            {{ $t(`${E}.all.none`) }}
          </div>
          <div v-else class="rounded-lg border border-surface overflow-hidden">
            <EvidenceRow
              v-for="r in evidence.around"
              :key="r.actionID"
              :row="r"
              :actors="evidence.actors"
              :tag="r.matched ? 'rule' : 'project'"
              :test-id="`mr-evidence-around-${r.actionID}`"
            />
          </div>
          <span v-if="evidence.truncated" class="text-xs text-muted-color">
            {{ $t(`${E}.all.truncated`) }}
          </span>
        </template>
      </section>
    </div>

    <template #footer>
      <Button
        size="small"
        :label="$t(`${E}.close`)"
        data-test-id="mr-evidence-close"
        @click="$emit('close')"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { parseEntry } from '../../config/aiSystems'
import {
  EVENT_TITLES,
  EVIDENCE_WINDOWS,
  RELATED_SCOPES,
  eventLabel,
  evidenceFromApi,
} from '../../config/monitoringRules'
import { formatStamp } from '../../utils/time'
import ScopeSegment from '../ScopeSegment.vue'
import EvidenceRow from './EvidenceRow.vue'

// The evidence behind one firing of a rule: the events that completed its
// pattern, by the step each filled; on request what the AI system of its
// scenario did around it, and everything the project logged within a few
// minutes of it.
const props = defineProps({
  projectId: { type: String, required: true },
  rule: { type: Object, required: true },
  firing: { type: Object, default: null },
})

defineEmits(['close'])

const { CInputToggleCard } = components

const T = 'project.console.monitoringRules'
const E = `${T}.evidence`
const R = `${E}.related`
const BLUE = hue('blue')

const $SystemAPI = inject('$SystemAPI')
const titles = inject(EVENT_TITLES, ref(null))
const { t, locale } = useI18n()

const evidence = ref(null)
const failed = ref(false)
const loading = ref(false)
const all = ref(false)
const minutes = ref('5')
const related = ref(false)
const relatedMinutes = ref('5')
const relatedScope = ref('both')

const windowOptions = computed(() =>
  EVIDENCE_WINDOWS.map(n => ({ key: String(n), label: t(`${E}.all.minutes`, { count: n }, n) })),
)

const load = async () => {
  if (!props.firing) return
  loading.value = true
  failed.value = false
  try {
    const raw = await $SystemAPI.projectMonitoringRuleEvidence({
      projectID: props.projectId,
      projectMonitoringRuleID: props.rule.id,
      firingID: props.firing.id,
      around: all.value ? Number(minutes.value) : 0,
      related: related.value ? Number(relatedMinutes.value) : 0,
      scope: relatedScope.value,
    })
    evidence.value = evidenceFromApi(raw, props.rule)
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

watch(
  () => props.firing?.id,
  () => {
    evidence.value = null
    all.value = false
    related.value = false
    load()
  },
  { immediate: true },
)
watch([all, minutes, related, relatedMinutes, relatedScope], load)

const scopeOptions = computed(() =>
  RELATED_SCOPES.map(key => ({ key, label: t(`${R}.scopes.${key}`) })),
)

const rel = computed(() => (related.value ? evidence.value?.related : null))
const systemName = computed(() => evidence.value?.aiSystem || t(`${R}.untitledSystem`))

const relatedHint = computed(() => {
  if (!evidence.value?.aiSystemID) return t(`${R}.noAiSystem`)
  if (!related.value) return t(`${R}.hintOff`)
  return t(`${R}.hint.${relatedScope.value}`, {
    system: systemName.value,
    minutes: relatedMinutes.value,
  })
})

const componentName = entry => {
  const c = rel.value?.components[entry]
  const kind = parseEntry(entry)?.kind
  const name = c?.name || entry
  return kind ? `${name} · ${t(`project.console.graph.kind.${kind}`)}` : name
}

// A run is named after the automations that finished in it, and numbered by
// its one session or execution, else by its trace.
const runLabel = run => {
  const aa = run.automations
  const name = aa.length
    ? aa.map(a => a.name || t(`${R}.run.kinds.${a.kind}`)).join(', ')
    : t(`${R}.run.kinds.unknown`)
  return aa.length === 1 && aa[0].runID
    ? t(`${R}.run.title`, { name, run: aa[0].runID })
    : t(`${R}.run.trace`, { name, trace: run.traceID })
}

const runHint = run =>
  t(
    `${R}.run.hint`,
    {
      components: run.touches.map(r => rel.value?.components[r]?.name || r).join(', '),
      system: systemName.value,
      count: run.outside,
      minutes: rel.value?.minutes,
    },
    run.outside,
  )

const systemDetails = r => [
  { label: t(`${R}.details.component`), value: componentName(r.component) },
  {
    label: t(`${R}.details.because`),
    value: t(`${R}.because.system`, { minutes: rel.value?.minutes }),
  },
  { label: t(`${R}.details.aiSystem`), value: systemName.value },
]

const runDetails = (run, r) => [
  { label: t(`${R}.details.run`), value: runLabel(run) },
  ...(r.component
    ? [{ label: t(`${R}.details.component`), value: componentName(r.component) }]
    : []),
  {
    label: t(`${R}.details.because`),
    value: r.component
      ? t(`${R}.because.component`, {
          component: componentName(r.component),
          system: systemName.value,
        })
      : t(`${R}.because.run`, {
          components: run.touches.map(c => rel.value?.components[c]?.name || c).join(', '),
          system: systemName.value,
        }),
  },
  {
    label: t(`${R}.details.inside`, { minutes: rel.value?.minutes }),
    value: t(`${R}.${r.inside ? 'insideYes' : 'insideNo'}`),
  },
]

const groupLabel = g =>
  g.step < 0
    ? t(`${E}.noStep`)
    : props.rule.steps.length > 1
      ? t(`${E}.step`, { n: g.step + 1, event: eventLabel(g.event, titles.value) })
      : eventLabel(g.event, titles.value)
</script>
