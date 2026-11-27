<template>
  <div class="flex flex-col gap-3" data-test-id="script-run-console">
    <div class="flex items-center gap-2 flex-wrap">
      <ScriptRunStatusPill v-if="run.status" :status="run.status" />
      <CTypeChip v-if="run.kind" :label="$t(`automation.scripts.runs.kind.${run.kind}`)" />
      <span v-if="run.eventType" class="font-mono text-sm whitespace-normal break-words">
        {{ run.eventType }}
        <span v-if="run.resourceType" class="text-muted-color">
          · {{ plainKeys(run.resourceType) }}
        </span>
      </span>
      <span v-if="run.duration" class="text-sm text-muted-color">
        {{ $t('automation.scripts.console.took', { duration: run.duration }) }}
      </span>
    </div>

    <dl class="flex flex-wrap gap-x-6 gap-y-1 text-sm">
      <div v-if="run.runID" class="flex gap-1">
        <dt class="text-muted-color">{{ $t('automation.scripts.console.runID') }}</dt>
        <dd class="font-mono [overflow-wrap:anywhere]">{{ run.runID }}</dd>
      </div>
      <div v-if="run.traceID" class="flex gap-1">
        <dt class="text-muted-color">{{ $t('automation.scripts.console.traceID') }}</dt>
        <dd class="font-mono [overflow-wrap:anywhere]" data-test-id="script-run-trace">
          {{ run.traceID }}
        </dd>
      </div>
      <div v-if="run.createdAt" class="flex gap-1">
        <dt class="text-muted-color">{{ $t('automation.scripts.console.startedAt') }}</dt>
        <dd>{{ locFullDateTime(run.createdAt) }}</dd>
      </div>
    </dl>

    <div class="flex flex-col gap-1">
      <span class="text-xs font-medium text-muted-color">
        {{ $t('automation.scripts.console.logs') }}
      </span>
      <pre
        v-if="run.logs.length"
        class="font-mono text-sm whitespace-pre-wrap [overflow-wrap:anywhere] bg-emphasis rounded p-3 m-0"
        data-test-id="script-run-logs"
      ><span v-for="(line, i) in run.logs" :key="i" class="block">{{ line }}</span></pre>
      <CValueUnset v-else>{{ $t('automation.scripts.console.noLogs') }}</CValueUnset>
    </div>

    <div v-if="run.error" class="flex flex-col gap-1">
      <span class="text-xs font-medium text-muted-color">
        {{ $t('automation.scripts.console.error') }}
      </span>
      <pre
        class="font-mono text-sm whitespace-pre-wrap [overflow-wrap:anywhere] bg-emphasis rounded p-3 m-0"
        data-test-id="script-run-error"
      ><span class="text-red-500">{{ run.error }}</span></pre>
    </div>

    <div v-if="run.stack" class="flex flex-col gap-1">
      <span class="text-xs font-medium text-muted-color">
        {{ $t('automation.scripts.console.stack') }}
      </span>
      <pre
        class="font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere] bg-emphasis rounded p-3 m-0"
        >{{ run.stack }}</pre
      >
    </div>

    <div v-if="run.result" class="flex flex-col gap-1">
      <span class="text-xs font-medium text-muted-color">
        {{ $t('automation.scripts.console.result') }}
      </span>
      <pre
        class="font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere] bg-emphasis rounded p-3 m-0 max-h-96 overflow-auto"
        data-test-id="script-run-result"
        >{{ run.result }}</pre
      >
    </div>
  </div>
</template>

<script setup>
// One script run as a console: what started it, its log lines, the error and
// stack it ended with and what it returned
import { components, filters, plainKeys } from '@planetcrust/human-vue'
import ScriptRunStatusPill from './ScriptRunStatusPill.vue'

const { CTypeChip, CValueUnset } = components
const { locFullDateTime } = filters

// The shape `consoleRun` makes
defineProps({ run: { type: Object, required: true } })
</script>
