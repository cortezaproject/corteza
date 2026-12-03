<template>
  <CRecordLookupView v-if="lookup" :page="lookup" @open="open" />
  <CRecordReportView v-else-if="report" :report="report" />
  <CViewShowView v-else-if="spec" :spec="spec" />
  <CProjectStatusView v-else-if="status" :status="status" @open="open" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CRecordLookupView from './CRecordLookupView.vue'
import CRecordReportView from './CRecordReportView.vue'
import CProjectStatusView from './CProjectStatusView.vue'
import CViewShowView from './CViewShowView.vue'
import { VIEW_PROJECT_STATUS, VIEW_RECORD_LOOKUP, VIEW_RECORD_REPORT, VIEW_SHOW } from './chatViews'
import { parseStatus } from './projectStatus'
import { parseResult } from './recordLookup'
import { parseReport } from './recordReport'
import { type ChatToolView, resultOf } from './toolResult'
import { specOf } from './viewShow'

// One tool result drawn in the chat, by the page its tool links to. A result
// with nothing to draw (no records, no rows) draws nothing. Links open in a
// new tab beside the chat.
defineOptions({ name: 'CChatView' })

const props = defineProps<{ view: ChatToolView }>()

const result = computed(() => resultOf(props.view))

const lookup = computed(() => {
  if (props.view.resource !== VIEW_RECORD_LOOKUP || !result.value) return undefined
  const page = parseResult(result.value)
  return page.rows.length ? page : undefined
})

const report = computed(() => {
  if (props.view.resource !== VIEW_RECORD_REPORT || !result.value) return undefined
  const r = parseReport(result.value)
  return r.rows.length ? r : undefined
})

const spec = computed(() => (props.view.resource === VIEW_SHOW ? specOf(result.value) : undefined))

const status = computed(() =>
  props.view.resource === VIEW_PROJECT_STATUS ? parseStatus(result.value) : undefined,
)

function open(url: string) {
  window.open(url, '_blank', 'noopener,noreferrer')
}
</script>
