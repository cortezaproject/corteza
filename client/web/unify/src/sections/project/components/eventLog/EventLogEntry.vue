<template>
  <li
    class="flex items-start gap-3 px-4 py-3 border-b border-surface last:border-b-0"
    :data-test-id="`${testId}-entry-${entry.actionID}`"
    :data-area="entry.area"
    :data-kind="typeOf(entry.resource)"
    :data-action="entry.action"
    :data-failed="entry.error ? 'true' : undefined"
  >
    <CIconTile
      :icon="entry.error ? 'pi pi-times' : areaIcon(entry)"
      :hue="entry.error ? 'red' : 'blue'"
      tile="soft"
      size="sm"
    />
    <div class="flex-1 min-w-0 flex flex-col gap-1.5">
      <div class="flex items-center gap-x-2 gap-y-1 flex-wrap text-body">
        <span class="whitespace-normal break-words">
          <span class="font-semibold text-color" :data-test-id="`${testId}-object`">
            {{ said.object }}
          </span>
          {{ said.done }}
        </span>
        <span
          class="inline-flex items-center gap-1.5 text-muted-color"
          :data-test-id="`${testId}-by`"
        >
          {{ $t(`${E}.by`) }}
          <CUserAvatar
            v-if="Number(entry.actorID)"
            :userID="String(entry.actorID)"
            :name="who(entry)"
            size="sm"
            tooltip=""
          />
          <span class="whitespace-normal break-words">{{ who(entry) }}</span>
        </span>
        <CPill v-if="entry.error" tone="negative" :data-test-id="`${testId}-failed-pill`">
          {{ $t(`${E}.failed`) }}
        </CPill>
        <Button
          :icon="open ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
          severity="secondary"
          size="small"
          text
          rounded
          class="!w-6 !h-6"
          :aria-label="$t(`${E}.showDetails`)"
          :aria-expanded="open"
          :data-test-id="`${testId}-toggle-${entry.actionID}`"
          @click="open = !open"
        />
      </div>
      <ul
        v-if="open && lines.length"
        class="m-0 p-0 list-none flex flex-col gap-0.5"
        :data-test-id="`${testId}-changes-${entry.actionID}`"
      >
        <li
          v-for="d in lines"
          :key="d.key"
          class="flex items-center gap-2.5 flex-wrap font-mono text-[11.5px]"
        >
          <template v-if="d.field">
            <span>{{ $t(`${C}.field.${d.field}`, { name: d.key }) }}</span>
          </template>
          <template v-else>
            <span class="text-color whitespace-normal break-words">{{ keyLabel(d.key) }}</span>
            <template v-if="d.long">
              <span class="text-muted-color">{{ $t(`${E}.changed`) }}</span>
            </template>
            <template v-else>
              <span class="text-red-700 dark:text-red-300 line-through">
                {{ d.before || '∅' }}
              </span>
              <span class="text-muted-color" aria-hidden="true">→</span>
              <span class="text-green-700 dark:text-green-300">{{ d.after || '∅' }}</span>
            </template>
          </template>
        </li>
      </ul>
      <ChainTree
        v-if="open"
        class="mt-1"
        :data-test-id="`${testId}-chain-${entry.actionID}`"
        :focusID="String(entry.actionID)"
        :load="() => store.loadEventChain(project, entry.actionID)"
        :label="chainLabel"
        :detail="chainDetail"
      />
      <div class="text-caption whitespace-normal break-words">
        <span v-tooltip.top="formatDate(entry.timestamp, locale)">
          {{ relativeTime(entry.timestamp, locale) }}
        </span>
        · {{ areaLabel(entry) }}
        <template v-if="entry.mcpSession">
          ·
          <router-link
            :to="mcpSessionLink"
            class="text-primary hover:underline"
            :data-test-id="`${testId}-mcp-session`"
          >
            {{
              $t(`${E}.viaMcp`, { client: entry.mcpSession.clientName || $t(`${E}.anMcpClient`) })
            }}
            <i class="pi pi-arrow-up-right text-[10px]" aria-hidden="true" />
          </router-link>
        </template>
        <template v-if="entry.error">· {{ entry.error }}</template>
      </div>
    </div>
  </li>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import ChainTree from '@/components/eventChain/ChainTree.vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEventWords } from '../../composables/useEventWords'
import { deltaLines, typeOf } from '../../config/changelog'
import { useConsoleStore } from '../../stores/console'
import { formatDate, relativeTime } from '../../utils/time'

// One entry of a project version's log, as the event log and the change log
// show it: the area's tile, what happened and who did it, a chevron opening
// the keys it changed and what it set off, then when and where, and the MCP
// session that made it when one did, linked to its history. `testId`
// prefixes the test ids, so each log keeps its own.
const props = defineProps({
  entry: { type: Object, required: true },
  project: { type: Object, required: true },
  testId: { type: String, default: 'event-log' },
})

const E = 'project.console.eventLog'
const C = 'project.console.changeLog'

const mcpSessionLink = computed(() => ({
  name: 'project.stage',
  params: { projectId: props.project.projectID, stage: 'setup', section: 'history' },
  query: { panel: props.entry.mcpSession?.sessionID },
}))

const { CIconTile, CPill, CUserAvatar } = components
const { locale } = useI18n()
const store = useConsoleStore()
const { who, areaLabel, areaIcon, words, keyLabel } = useEventWords()

const open = ref(false)
const said = computed(() => words(props.entry))
const lines = computed(() => deltaLines(props.entry))

// A chain entry in the log's own words; the one that started it says who.
const chainLabel = e => `${words(e).object} ${words(e).done}`.trim()
const chainDetail = e => (Number(e.parentActionID) ? '' : who(e))
</script>
