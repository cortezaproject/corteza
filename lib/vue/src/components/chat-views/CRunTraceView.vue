<template>
  <CChatViewPanel :title="run.name" data-test-id="chat-view-run">
    <template #kind>
      <CIconTile :icon="tile.icon" :hue="tile.hue" size="xs" class="order-first" />
      <CTypeChip :resource="resource" :label="t(`mcpApp.run.kind.${run.kind}`)" />
    </template>
    <template v-if="run.status" #aside>
      <CPill :tone="RUN_TONE[run.status] || 'neutral'" data-test-id="chat-view-run-status">
        {{ statusText }}
      </CPill>
    </template>

    <p
      v-if="!run.steps.length"
      class="m-0 px-4 py-3 text-caption"
      data-test-id="chat-view-run-empty"
    >
      {{ t('mcpApp.run.noSteps') }}
    </p>

    <!-- Each step on a rail: its mark, its name over what it is, its time -->
    <ol v-else class="list-none m-0 px-4 py-3 grid" data-test-id="chat-view-run-steps">
      <li
        v-for="({ step, at }, i) in rows"
        :key="at"
        class="relative grid grid-cols-[1.25rem_minmax(0,1fr)_auto] gap-x-2.5 pb-3 last:pb-0"
        :class="{ 'ms-7': step.depth }"
        :data-state="mark(step)"
        data-test-id="chat-view-run-step"
      >
        <span
          v-if="i < rows.length - 1"
          class="absolute start-[0.5625rem] top-6 bottom-0.5 border-s-2 border-surface"
          aria-hidden="true"
        />
        <span
          class="w-5 h-5 rounded-full grid place-items-center text-[0.6rem] border"
          :class="MARK_CLASS[mark(step)]"
          aria-hidden="true"
        >
          <i :class="MARK_ICON[mark(step)]" class="text-[0.6rem]" />
        </span>
        <span class="grid gap-0.5 text-xs">
          <span class="font-medium whitespace-normal break-words">{{ stepName(step) }}</span>
          <span v-if="about(step, at)" class="text-muted-color whitespace-normal break-words">
            {{ about(step, at) }}
          </span>
          <span
            v-if="step.error"
            class="mt-0.5 px-2 py-1 rounded-md font-mono text-[0.7rem] whitespace-pre-wrap break-words"
            :class="[red.bg, red.text]"
            data-test-id="chat-view-run-error"
          >
            {{ step.error }}
          </span>
        </span>
        <span class="text-xs text-muted-color tabular-nums whitespace-nowrap">
          {{ timeOf(step) }}
        </span>
      </li>
    </ol>

    <button
      v-if="hidden"
      type="button"
      class="mx-4 mb-3 p-0 bg-transparent border-0 text-xs font-medium text-primary cursor-pointer hover:underline"
      data-test-id="chat-view-run-more"
      @click="open = true"
    >
      {{ t('mcpApp.run.showMore', { n: hidden }, hidden) }}
    </button>
    <p v-if="run.more" class="m-0 mx-4 mb-3 text-caption">
      {{ t('mcpApp.run.cut', { n: run.more }, run.more) }}
    </p>

    <template #footer>
      <span v-if="when" data-test-id="chat-view-run-when">{{ when }}</span>
      <a
        v-if="run.url"
        :href="run.url"
        target="_blank"
        rel="noopener noreferrer"
        class="ms-auto text-primary font-medium no-underline hover:underline"
        @click.prevent="emit('open', run.url!)"
      >
        {{ t(`mcpApp.run.open.${run.kind}`) }} ↗
      </a>
    </template>
  </CChatViewPanel>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import CIconTile from '../card/CIconTile.vue'
import CPill from '../chip/CPill.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import { hue } from '../../utils/hues'
import { ownTile } from '../../utils/itemIcons'
import CChatViewPanel from './CChatViewPanel.vue'
import {
  RUN_TONE,
  type RunStep,
  type RunView,
  duration,
  foldedSteps,
  rounds,
  runMs,
} from './runTrace'

// A TAQ or workflow run from its execution trace: each step that ran on a
// rail, a step's repeats folded into one row, a loop's steps under it, and the
// error under the step that raised it. A long run shows its first steps and
// the failed one until the rest are asked for.
defineOptions({ name: 'CRunTraceView' })

const props = defineProps<{ run: RunView }>()
const emit = defineEmits<{ open: [url: string] }>()

const { t, te } = useI18n()

type Mark = 'start' | 'ok' | 'failed' | 'end'

const MARK_CLASS: Record<Mark, string> = {
  start: 'bg-teal-600 border-teal-600 text-white',
  ok: 'bg-teal-600 border-teal-600 text-white',
  failed: `${hue('red').solid} border-red-500`,
  end: 'border-surface text-muted-color',
}

const MARK_ICON: Record<Mark, string> = {
  start: 'pi pi-play',
  ok: 'pi pi-check',
  failed: 'pi pi-times',
  end: 'pi pi-stop',
}

const red = hue('red')

const resource = computed(() =>
  props.run.kind === 'taq' ? 'automation:ng-automation' : 'automation:workflow',
)

const tile = computed(() => ownTile(props.run, resource.value))

const statusText = computed(() => {
  const key = `mcpApp.run.status.${props.run.status}`
  return te(key) ? t(key) : props.run.status
})

const open = ref(false)

const rows = computed(() =>
  open.value ? props.run.steps.map((step, at) => ({ step, at })) : foldedSteps(props.run.steps),
)

const hidden = computed(() => props.run.steps.length - rows.value.length)

const when = computed(() => {
  if (!props.run.startedAt) return ''
  const at = new Date(props.run.startedAt).toLocaleString(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
  const ms = runMs(props.run)
  return ms === undefined ? at : t('mcpApp.run.took', { at, took: duration(ms) })
})

function mark(s: RunStep): Mark {
  if (s.error) return 'failed'
  if (s.kind === 'trigger') return 'start'
  if (s.kind === 'termination') return 'end'
  return 'ok'
}

function kindWord(kind?: string) {
  const key = `mcpApp.run.step.${kind}`
  return kind && te(key) ? t(key) : ''
}

function stepName(s: RunStep) {
  return s.name || kindWord(s.kind) || t('mcpApp.run.step.other')
}

// What a step is, under its name: who started the run, the function it
// calls, how often it ran.
function about(s: RunStep, at: number) {
  if (s.kind === 'trigger') {
    return props.run.startedBy
      ? t('mcpApp.run.startedBy', { name: props.run.startedBy })
      : t('mcpApp.run.started')
  }
  if (s.kind === 'termination') return t('mcpApp.run.ended')
  const parts = [s.function || (s.name && s.kind !== 'function' ? kindWord(s.kind) : '')]
  const n = rounds(props.run.steps, at)
  if (n !== undefined) parts.push(t('mcpApp.run.rounds', { n }, n))
  else if (s.runs > 1) parts.push(t('mcpApp.run.ranTimes', { n: s.runs }, s.runs))
  return parts.filter(Boolean).join(' · ')
}

function timeOf(s: RunStep) {
  return s.kind === 'trigger' || s.kind === 'termination' ? '—' : duration(s.ms)
}
</script>
