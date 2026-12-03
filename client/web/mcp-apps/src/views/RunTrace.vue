<script setup lang="ts">
import type { App as McpApp } from '@modelcontextprotocol/ext-apps'
import CRunTraceView from '@planetcrust/human-vue/src/components/chat-views/CRunTraceView.vue'
import { type RunView, parseRun } from '@planetcrust/human-vue/src/components/chat-views/runTrace'
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mcpAppKey } from '../shared/mount'

// A TAQ or workflow run step by step, from an automation_*_execution_trace call.
const { t } = useI18n()
const bridge = inject<McpApp>(mcpAppKey)!

const run = ref<RunView>()

bridge.ontoolresult = r => {
  run.value = parseRun(r)
}

function open(url: string) {
  bridge.openLink({ url })
}
</script>

<template>
  <div class="p-1 text-sm">
    <div v-if="!run" id="status" class="text-muted-color p-2">
      {{ t('mcpApp.view.waiting') }}
    </div>
    <div v-else id="status">
      <CRunTraceView :run="run" @open="open" />
    </div>
  </div>
</template>
