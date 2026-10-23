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

      <section class="rounded-xl border border-surface p-3 flex flex-col gap-3">
        <div class="flex items-start gap-3">
          <ToggleSwitch
            v-model="all"
            input-id="mr-evidence-all"
            :aria-label="$t(`${E}.all.title`)"
            data-test-id="mr-evidence-all"
          />
          <label for="mr-evidence-all" class="flex flex-col gap-0.5 cursor-pointer min-w-0">
            <span class="text-sm font-semibold text-color">{{ $t(`${E}.all.title`) }}</span>
            <span class="text-xs text-muted-color whitespace-normal break-words">
              {{ $t(`${E}.all.${all ? 'hintOn' : 'hintOff'}`) }}
            </span>
          </label>
        </div>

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
import { hue } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  EVENT_TITLES,
  EVIDENCE_WINDOWS,
  eventLabel,
  evidenceFromApi,
} from '../../config/monitoringRules'
import { formatStamp } from '../../utils/time'
import ScopeSegment from '../ScopeSegment.vue'
import EvidenceRow from './EvidenceRow.vue'

// The evidence behind one firing of a rule: the events that completed its
// pattern, by the step each filled, and on request everything the project
// logged within a few minutes of it.
const props = defineProps({
  projectId: { type: String, required: true },
  rule: { type: Object, required: true },
  firing: { type: Object, default: null },
})

defineEmits(['close'])

const T = 'project.console.monitoringRules'
const E = `${T}.evidence`
const BLUE = hue('blue')

const $SystemAPI = inject('$SystemAPI')
const titles = inject(EVENT_TITLES, ref(null))
const { t, locale } = useI18n()

const evidence = ref(null)
const failed = ref(false)
const loading = ref(false)
const all = ref(false)
const minutes = ref('5')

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
    load()
  },
  { immediate: true },
)
watch([all, minutes], load)

const groupLabel = g =>
  g.step < 0
    ? t(`${E}.noStep`)
    : props.rule.steps.length > 1
      ? t(`${E}.step`, { n: g.step + 1, event: eventLabel(g.event, titles.value) })
      : eventLabel(g.event, titles.value)
</script>
