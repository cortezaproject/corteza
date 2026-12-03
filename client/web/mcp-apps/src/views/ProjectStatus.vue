<script setup lang="ts">
import type { App as McpApp } from '@modelcontextprotocol/ext-apps'
import CProjectStatusView from '@planetcrust/human-vue/src/components/chat-views/CProjectStatusView.vue'
import {
  type ProjectStatus,
  parseStatus,
} from '@planetcrust/human-vue/src/components/chat-views/projectStatus'
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mcpAppKey } from '../shared/mount'

// Where a project stands, from a system_project_status call.
const { t } = useI18n()
const bridge = inject<McpApp>(mcpAppKey)!

const status = ref<ProjectStatus>()

bridge.ontoolresult = r => {
  status.value = parseStatus(r)
}

function open(url: string) {
  bridge.openLink({ url })
}
</script>

<template>
  <div class="p-1 text-sm">
    <div v-if="!status" id="status" class="text-muted-color p-2">
      {{ t('mcpApp.view.waiting') }}
    </div>
    <div v-else id="status">
      <CProjectStatusView :status="status" @open="open" />
    </div>
  </div>
</template>
