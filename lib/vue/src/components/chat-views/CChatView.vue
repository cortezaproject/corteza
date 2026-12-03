<template>
  <CRecordLookupView v-if="lookup" :page="lookup" @open="open">
    <template #map="{ map, strip, open: openRecord }">
      <CRecordMap :map="map" :strip="strip" @open="openRecord" />
    </template>
  </CRecordLookupView>
  <CRecordReportView v-else-if="report" :report="report" @open="open" />
  <CViewShowView v-else-if="spec" :spec="spec" />
  <CProjectStatusView v-else-if="status" :status="status" @open="open" />
  <CRunTraceView v-else-if="run" :run="run" @open="open" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CRecordLookupView from './CRecordLookupView.vue'
import CRecordMap from './CRecordMap.vue'
import CRecordReportView from './CRecordReportView.vue'
import CProjectStatusView from './CProjectStatusView.vue'
import CRunTraceView from './CRunTraceView.vue'
import CViewShowView from './CViewShowView.vue'
import {
  VIEW_CHART,
  VIEW_PROJECT_STATUS,
  VIEW_RECORD_LOOKUP,
  VIEW_RECORD_REPORT,
  VIEW_RUN,
  VIEW_SHOW,
} from './chatViews'
import { parseStatus } from './projectStatus'
import { parseResult } from './recordLookup'
import { parseRun } from './runTrace'
import { parseChart, parseReport } from './recordReport'
import { type ChatToolView, resultOf } from './toolResult'
import { specOf } from './viewShow'

// One tool result drawn in the chat, by the page its tool links to. A saved
// chart is drawn as the report view draws a report. A result
// with nothing to draw (no records, no rows) draws nothing. Links open in a
// new tab beside the chat. Records holding a location are also drawn on a
// map, which an MCP Apps page leaves out.
defineOptions({ name: 'CChatView' })

const props = defineProps<{ view: ChatToolView }>()

const result = computed(() => resultOf(props.view))

const lookup = computed(() => {
  if (props.view.resource !== VIEW_RECORD_LOOKUP || !result.value) return undefined
  const page = parseResult(result.value)
  return page.rows.length ? page : undefined
})

// A report, or a saved chart's report, drawn the same way.
const report = computed(() => {
  if (!result.value) return undefined
  let r
  if (props.view.resource === VIEW_RECORD_REPORT) r = parseReport(result.value)
  else if (props.view.resource === VIEW_CHART) r = parseChart(result.value)
  return r?.rows.length ? r : undefined
})

const spec = computed(() => (props.view.resource === VIEW_SHOW ? specOf(result.value) : undefined))

const status = computed(() =>
  props.view.resource === VIEW_PROJECT_STATUS ? parseStatus(result.value) : undefined,
)

const run = computed(() => (props.view.resource === VIEW_RUN ? parseRun(result.value) : undefined))

function open(url: string) {
  window.open(url, '_blank', 'noopener,noreferrer')
}
</script>
