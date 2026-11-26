<template>
  <!-- What a run did in order: each thought, then the tool call it led to -->
  <ol class="flex flex-col" data-test-id="chat-trail">
    <li
      v-for="(entry, i) in entries"
      :key="i"
      class="relative grid grid-cols-[0.875rem_minmax(0,1fr)] gap-2 pb-1.5 last:pb-0"
      :data-test-id="entry.kind === 'step' ? 'chat-trail-step' : 'chat-trail-thought'"
    >
      <span
        v-if="i < entries.length - 1"
        class="absolute start-[6px] top-4 bottom-0 border-s border-surface"
        aria-hidden="true"
      />
      <template v-if="entry.kind === 'step'">
        <i
          v-if="live && entry.step.status === 'running'"
          class="pi pi-spin pi-spinner mt-0.5 text-xs"
          aria-hidden="true"
        />
        <i v-else :class="['pi mt-0.5 text-xs', stepIcon(entry.step.status)]" aria-hidden="true" />
        <span class="font-medium whitespace-normal break-words">{{ describe(entry.step) }}</span>
      </template>
      <template v-else>
        <span
          class="mt-[0.3rem] ms-[3px] h-[7px] w-[7px] rounded-full bg-emphasis border border-surface"
          aria-hidden="true"
        />
        <div
          class="trail-md text-color opacity-80"
          v-html="linksInNewTab(renderMarkdown(entry.text))"
        />
      </template>
    </li>
  </ol>
</template>

<script setup lang="ts">
import { renderMarkdown } from '@planetcrust/human-js'
import { linksInNewTab } from './chatLinks'
import type { ChatStep, ChatStepStatus, ChatTrailEntry } from './chatRun'

defineProps<{
  entries: ChatTrailEntry[]
  // A run going on: its running call spins.
  live?: boolean
  // What a call is called on screen.
  describe: (step: ChatStep) => string
}>()

function stepIcon(status: ChatStepStatus): string {
  switch (status) {
    case 'failed':
      return 'pi-times-circle text-red-500'
    case 'waiting':
      return 'pi-pause-circle'
    default:
      return 'pi-check-circle text-green-600'
  }
}
</script>

<style scoped>
/* A thought's Markdown at the trail's size. */
.trail-md {
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.trail-md :deep(p),
.trail-md :deep(ul),
.trail-md :deep(ol),
.trail-md :deep(pre) {
  margin: 0 0 0.25rem !important;
}
.trail-md :deep(ul),
.trail-md :deep(ol) {
  padding-inline-start: 1rem;
}
.trail-md :deep(> :last-child) {
  margin-bottom: 0 !important;
}
.trail-md :deep(h1),
.trail-md :deep(h2),
.trail-md :deep(h3),
.trail-md :deep(h4) {
  font-size: inherit;
  font-weight: 600;
  margin: 0 0 0.25rem;
}
.trail-md :deep(code) {
  font-family: ui-monospace, Menlo, monospace;
  font-size: inherit;
}
</style>
