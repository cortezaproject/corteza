<template>
  <CChatViewPanel :title="status.project.name" data-test-id="chat-view-project">
    <template #kind>
      <CIconTile :icon="tile.icon" :hue="tile.hue" size="xs" class="order-first" />
      <CTypeChip resource="system:project" :label="t('mcpApp.view.project')" />
    </template>
    <template #aside>
      <CPill
        :tone="STATUS_TONE[status.project.status] || 'neutral'"
        data-test-id="chat-view-version"
      >
        {{ versionText }}
      </CPill>
    </template>

    <!-- Each stage's circle above its name; a rail runs from one circle's edge to the next's -->
    <ol
      class="grid list-none m-0 px-2 pt-3 pb-0"
      :style="{ gridTemplateColumns: `repeat(${status.stages.length}, minmax(min-content, 1fr))` }"
      data-test-id="chat-view-track"
    >
      <li
        v-for="(s, i) in status.stages"
        :key="s.stage"
        class="relative flex flex-col items-center gap-1 px-0.5"
      >
        <span
          v-if="i < status.stages.length - 1"
          class="absolute top-4 start-[calc(50%+1rem)] w-[calc(100%-2rem)] border-t-2"
          :class="marks[i] === 'done' ? 'border-teal-600' : 'border-surface'"
          aria-hidden="true"
        />
        <span
          class="w-8 h-8 rounded-full grid place-items-center shrink-0 text-xs font-semibold border"
          :class="MARK_CLASS[marks[i]]"
          :title="stageName(s)"
          :data-state="marks[i]"
          :data-test-id="`chat-view-stage-mark-${s.stage}`"
        >
          <i v-if="marks[i] === 'done'" class="pi pi-check text-xs" aria-hidden="true" />
          <template v-else-if="marks[i] === 'gap'">{{ s.missing.length }}</template>
          <template v-else>–</template>
        </span>
        <span class="text-[0.65rem] leading-tight text-muted-color text-center whitespace-normal">
          {{ stageName(s) }}
        </span>
      </li>
    </ol>

    <p
      v-if="next"
      class="mx-4 mt-3 mb-0 px-3 py-2 rounded-lg text-xs whitespace-normal break-words"
      :class="amber.bg"
      data-test-id="chat-view-next"
    >
      <b :class="amber.text">{{ t('mcpApp.projectStatus.next') }}</b>
      {{ stageName(next.stage) }} · {{ next.missing }}
    </p>

    <ul class="list-none m-0 mt-3 p-0">
      <li
        v-for="(s, i) in status.stages"
        :key="s.stage"
        class="grid grid-cols-[minmax(0,1fr)_auto] gap-x-3 gap-y-0.5 px-4 py-2 border-t border-surface text-xs"
        :data-test-id="`chat-view-stage-${s.stage}`"
      >
        <a
          v-if="s.url"
          :href="s.url"
          target="_blank"
          rel="noopener noreferrer"
          class="font-semibold text-color no-underline hover:text-primary whitespace-normal break-words"
          @click.prevent="emit('open', s.url)"
        >
          {{ stageName(s) }}
        </a>
        <span v-else class="font-semibold">{{ stageName(s) }}</span>

        <CPill
          v-if="status.gates"
          :tone="s.gate ? GATE_TONE[s.gate] : 'neutral'"
          class="justify-self-end"
          data-test-id="chat-view-gate"
        >
          {{ gateText(s.gate) }}
        </CPill>
        <span v-else />

        <span class="col-span-2 text-muted-color whitespace-normal break-words">
          {{ summary(s, marks[i]) }}
        </span>
        <span
          v-for="m in s.missing"
          :key="m"
          class="col-span-2 whitespace-normal break-words"
          :class="amber.text"
        >
          {{ m }}
        </span>
        <template v-if="status.gates">
          <template v-for="g in s.sectionGates ?? []" :key="g.section">
            <span class="text-muted-color whitespace-normal break-words">
              {{ t('mcpApp.projectStatus.sectionGate', { section: sectionWords(g.section) }) }}
            </span>
            <CPill :tone="GATE_TONE[g.state] || 'neutral'" class="justify-self-end">
              {{ gateText(g.state) }}
            </CPill>
          </template>
        </template>
      </li>
    </ul>

    <template #footer>
      <span v-if="status.gates" data-test-id="chat-view-ready">
        {{
          status.gates.ready
            ? t('mcpApp.projectStatus.ready', { total: status.gates.total })
            : t('mcpApp.projectStatus.notReady', {
                signed: status.gates.signed,
                total: status.gates.total,
              })
        }}
      </span>
      <a
        v-if="status.url"
        :href="status.url"
        target="_blank"
        rel="noopener noreferrer"
        class="ms-auto text-primary font-medium no-underline hover:underline"
        @click.prevent="emit('open', status.url!)"
      >
        {{ t('mcpApp.projectStatus.openProject') }} ↗
      </a>
    </template>
  </CChatViewPanel>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CIconTile from '../card/CIconTile.vue'
import CPill from '../chip/CPill.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import { hue } from '../../utils/hues'
import { ownTile } from '../../utils/itemIcons'
import CChatViewPanel from './CChatViewPanel.vue'
import {
  GATE_TONE,
  type ProjectStatus,
  STATUS_TONE,
  type StageMark,
  type StageStatus,
  nextGap,
  sectionWords,
  stageCounts,
  stageMark,
} from './projectStatus'

// Where a project stands, from a system_project_status call: its six stages
// as the console's track (a check when nothing is missing, the number of gaps,
// a dash where nothing is stored yet), the next gap to close, and each stage's
// counts, gaps and approval gate. Gate pills and the publish tally show only
// when the person may read the gates.
defineOptions({ name: 'CProjectStatusView' })

const props = defineProps<{ status: ProjectStatus }>()
const emit = defineEmits<{ open: [url: string] }>()

const { t, te } = useI18n()

const MARK_CLASS: Record<StageMark, string> = {
  done: 'bg-teal-600 border-teal-600 text-white',
  gap: `${hue('amber').bg} ${hue('amber').text} border-current`,
  off: 'border-dashed border-surface text-muted-color',
  hidden: 'border-dashed border-surface text-muted-color',
}

const amber = hue('amber')

const tile = computed(() => ownTile(props.status.project, 'system:project'))

const marks = computed(() => props.status.stages.map(stageMark))

const next = computed(() => nextGap(props.status))

const versionText = computed(() => {
  const { status, version } = props.status.project
  const key = `mcpApp.projectStatus.status.${status}`
  return t('mcpApp.projectStatus.version', { n: version, status: te(key) ? t(key) : status })
})

function stageName(s: StageStatus) {
  const key = `mcpApp.projectStatus.stages.${s.stage}`
  return te(key) ? t(key) : s.label
}

function gateText(state?: string) {
  const key = `mcpApp.projectStatus.gate.${state || 'none'}`
  return te(key) ? t(key) : state
}

function count(key: string, n: number) {
  return t(`mcpApp.projectStatus.counts.${key}`, { n }, n)
}

// A stage's counts in words; Manage's are its open items.
function summary(s: StageStatus, mark: StageMark) {
  if (mark === 'off') return t('mcpApp.projectStatus.notTracked')
  if (mark === 'hidden') return t('mcpApp.projectStatus.unreadable')
  const counts = stageCounts(s)
  if (!counts.length) return t('mcpApp.projectStatus.nothingYet')
  const list = counts.map(c => count(c.key, c.n)).join(' · ')
  if (s.stage !== 'manage') return list
  const n = counts.reduce((sum, c) => sum + c.n, 0)
  return t('mcpApp.projectStatus.openItems', { n, list }, n)
}
</script>
