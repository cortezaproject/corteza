<script setup lang="ts">
import type { App as McpApp } from '@modelcontextprotocol/ext-apps'
import CRecordReportView from '@planetcrust/human-vue/src/components/chat-views/CRecordReportView.vue'
import {
  type Report,
  parseReport,
} from '@planetcrust/human-vue/src/components/chat-views/recordReport'
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mcpAppKey } from '../shared/mount'

// The groups a compose_record_report returned, drawn as the chat draws them.
const { t } = useI18n()
const bridge = inject<McpApp>(mcpAppKey)!

const report = ref<Report>()

bridge.ontoolresult = r => {
  report.value = parseReport(r)
}
</script>

<template>
  <div class="p-1 text-sm">
    <div v-if="!report" id="status" class="text-muted-color p-2">
      {{ t('mcpApp.recordReport.waiting') }}
    </div>
    <div v-else id="status">
      <CRecordReportView :report="report" />
    </div>
  </div>
</template>
