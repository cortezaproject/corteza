<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="comply-report">
    <section
      :class="CARD"
      class="sm:flex-row sm:flex-wrap sm:items-start"
      data-test-id="comply-coverage"
    >
      <div class="sm:flex-[1_1_380px] min-w-0 flex flex-col gap-2">
        <div class="flex items-baseline gap-2">
          <span class="text-2xl font-semibold text-color" data-test-id="comply-coverage-count">
            {{
              $t(`${T}.report.coverageCount`, { filled: coverage.filled, total: coverage.total })
            }}
          </span>
          <span class="text-description">{{ $t(`${T}.report.coverageLabel`) }}</span>
        </div>
        <div class="h-1.5 rounded-full bg-emphasis overflow-hidden">
          <div
            class="h-full rounded-full"
            :class="coverage.gaps ? 'bg-amber-500' : 'bg-green-600'"
            :style="{ width: `${coverage.pct}%` }"
          />
        </div>
        <p class="text-description" data-test-id="comply-coverage-note">
          {{
            coverage.gaps
              ? $t(
                  `${T}.report.${submission.canUpdate ? 'coverageGaps' : 'coverageGapsSent'}`,
                  { count: coverage.gaps },
                  coverage.gaps,
                )
              : $t(`${T}.report.coverageFull`)
          }}
        </p>
        <p class="text-caption">
          {{ $t(`${T}.report.generated`, { when: formatDate(submission.generatedAt, locale) }) }}
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button
          v-if="submission.canUpdate"
          :label="$t(`${T}.report.regenerate`)"
          icon="pi pi-refresh"
          severity="secondary"
          size="small"
          :loading="busy === 'regenerate'"
          data-test-id="comply-regenerate"
          @click="$emit('regenerate')"
        />
        <Button
          :label="$t(`${T}.report.export`)"
          icon="pi pi-download"
          severity="secondary"
          size="small"
          :loading="busy === 'export'"
          data-test-id="comply-export"
          @click="$emit('export')"
        />
      </div>
    </section>

    <section
      v-for="(sec, si) in submission.sections"
      :key="sec.title"
      :class="CARD"
      :data-test-id="`comply-section-${si}`"
    >
      <div class="flex flex-wrap items-center gap-2">
        <span class="flex-[1_1_220px] min-w-0 text-base font-semibold text-color">
          {{ sec.title }}
        </span>
        <span v-if="sec.legalRef" :class="LEGAL_REF">{{ sec.legalRef }}</span>
        <CPill
          :tone="sectionGaps(sec) ? 'attention' : 'positive'"
          :data-test-id="`comply-section-${si}-state`"
        >
          {{
            sectionGaps(sec)
              ? $t(`${T}.report.sectionGaps`, { count: sectionGaps(sec) }, sectionGaps(sec))
              : $t(`${T}.report.sectionComplete`)
          }}
        </CPill>
      </div>

      <div class="flex flex-col gap-2">
        <div
          v-for="(row, ri) in sec.rows"
          :key="row.requirement"
          class="rounded-lg border px-3 py-3 flex flex-col gap-2"
          :class="isOpen(sec, row) ? GAP_ROW : 'border-surface bg-emphasis'"
          :data-test-id="`comply-row-${si}-${ri}`"
          :data-state="rowState(row)"
        >
          <div class="flex flex-wrap items-center gap-2">
            <span :class="LABEL">{{ row.requirement }}</span>
            <CPill v-if="rowState(row) === 'gap'" tone="attention">
              {{ $t(`${T}.report.needsHuman`) }}
            </CPill>
          </div>

          <template v-if="isOpen(sec, row)">
            <Textarea
              v-model="texts[key(sec, row)]"
              rows="3"
              auto-resize
              class="w-full"
              :placeholder="$t(`${T}.report.writePlaceholder`)"
              :data-test-id="`comply-row-${si}-${ri}-text`"
            />
          </template>
          <p
            v-else-if="shown(row)"
            class="text-body whitespace-pre-line break-words"
            :data-test-id="`comply-row-${si}-${ri}-value`"
          >
            {{ shown(row) }}
          </p>
          <CValueUnset v-else class="text-sm">{{ $t(`${T}.report.unanswered`) }}</CValueUnset>

          <div class="flex flex-wrap items-center gap-2">
            <button
              v-if="rowState(row) === 'sourced'"
              type="button"
              :class="[
                CHIP,
                'border-blue-200 bg-blue-50 text-blue-700 hover:bg-blue-100 dark:border-blue-800 dark:bg-blue-950 dark:text-blue-300',
              ]"
              :title="$t(`${T}.report.seeSource`)"
              :data-test-id="`comply-row-${si}-${ri}-source`"
              @click="$emit('source', { ...row, legalRef: sec.legalRef })"
            >
              <i class="pi pi-arrow-down-right text-[0.65rem]" />
              {{ row.where }}
            </button>
            <span
              v-else-if="rowState(row) === 'accepted'"
              :class="[CHIP, VIOLET_CHIP]"
              :data-test-id="`comply-row-${si}-${ri}-accepted`"
            >
              <i class="pi pi-check text-[0.65rem]" />
              {{ acceptedLine(row) }}
            </span>
            <span v-else :class="[CHIP, VIOLET_CHIP]">
              <i class="pi pi-pencil text-[0.65rem]" />
              {{
                row.area
                  ? $t(`${T}.report.emptySource`, { where: row.where })
                  : $t(`${T}.report.noSource`)
              }}
            </span>
            <template v-if="submission.canUpdate">
              <Button
                v-if="isOpen(sec, row)"
                :label="$t(`${T}.report.accept`)"
                icon="pi pi-check"
                severity="secondary"
                size="small"
                :disabled="!(texts[key(sec, row)] || '').trim()"
                :loading="busy === `answer:${sec.title}:${row.requirement}`"
                :data-test-id="`comply-row-${si}-${ri}-accept`"
                @click="accept(sec, row)"
              />
              <Button
                v-if="isOpen(sec, row) && editing[key(sec, row)]"
                :label="$t(`${T}.report.cancelEdit`)"
                severity="secondary"
                variant="text"
                size="small"
                @click="stopEdit(sec, row)"
              />
              <Button
                v-if="rowState(row) === 'accepted' && !isOpen(sec, row)"
                :label="$t(`${T}.report.edit`)"
                icon="pi pi-pencil"
                severity="secondary"
                variant="text"
                size="small"
                :data-test-id="`comply-row-${si}-${ri}-edit`"
                @click="startEdit(sec, row)"
              />
            </template>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { coverageOf, LEGAL_REF, rowState, sectionGaps } from '../../config/comply'
import { formatDate, formatDay } from '../../utils/time'

const { CPill, CValueUnset } = components

// A submission's report: how much of it the project filled, then each
// section's rows. A sourced row names where it was read from and opens it; a
// row nothing in the project answers is written by a person and counts once
// accepted.
const props = defineProps({
  submission: { type: Object, required: true },
  busy: { type: String, default: '' },
  userName: { type: Function, required: true },
})

const emit = defineEmits(['regenerate', 'export', 'answer', 'source'])

const T = 'project.console.comply'
const CARD = 'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'
const CHIP =
  'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-semibold whitespace-normal break-words text-left'
const VIOLET_CHIP =
  'border-violet-200 bg-violet-50 text-violet-700 dark:border-violet-800 dark:bg-violet-950 dark:text-violet-300'
const GAP_ROW = 'border-amber-200 bg-amber-50/60 dark:border-amber-800 dark:bg-amber-950/30'

const { t, locale } = useI18n()

const coverage = computed(() => coverageOf(props.submission.sections))

const key = (sec, row) => `${sec.title}\n${row.requirement}`

// What is typed into each open row, and the accepted rows reopened to edit.
const texts = reactive({})
const editing = reactive({})

watch(
  () => props.submission,
  s => {
    for (const sec of s.sections)
      for (const row of sec.rows) {
        const k = key(sec, row)
        if (!editing[k]) texts[k] = row.written || ''
      }
  },
  { immediate: true },
)

const isOpen = (sec, row) =>
  props.submission.canUpdate &&
  (rowState(row) === 'gap' || (rowState(row) === 'accepted' && !!editing[key(sec, row)]))

const shown = row => row.sourced || row.written || ''

const acceptedLine = row => {
  const who = props.userName(row.acceptedBy)
  const day = formatDay(row.acceptedAt, locale.value)
  return who ? t(`${T}.report.acceptedBy`, { who, day }) : t(`${T}.report.accepted`, { day })
}

const startEdit = (sec, row) => {
  const k = key(sec, row)
  texts[k] = row.written || ''
  editing[k] = true
}

const stopEdit = (sec, row) => {
  const k = key(sec, row)
  editing[k] = false
  texts[k] = row.written || ''
}

const accept = (sec, row) => {
  const k = key(sec, row)
  editing[k] = false
  emit('answer', {
    section: sec.title,
    requirement: row.requirement,
    written: texts[k] || '',
    accept: true,
  })
}
</script>
