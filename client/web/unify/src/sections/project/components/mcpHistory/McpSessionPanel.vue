<template>
  <PanelMissing
    v-if="missing"
    :back-label="$t(`${BASE}.back`)"
    back-test-id="mcp-session-back"
    @back="$emit('back')"
  />
  <div v-else class="flex flex-col" data-test-id="mcp-session-panel">
    <PanelHeader
      :title="session ? who : $t(`${BASE}.back`)"
      :subtitle="session ? `${started} · ${client}` : ''"
      :icon="SESSION.icon"
      :tint="SESSION.hue"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="mcp-session-back"
      @back="$emit('back')"
    >
      <template v-if="session" #tags>
        <CPill
          :tone="STATUS_TONES[session.status]"
          :data-test-id="`mcp-session-panel-status-${session.status}`"
        >
          {{ $t(`${BASE}.status.${session.status}`) }}
        </CPill>
      </template>
    </PanelHeader>

    <PanelBody v-if="loading">
      <CCardGrid :max-columns="1" loading :skeletons="2" />
    </PanelBody>

    <PanelBody v-else-if="failed">
      <CEmptyState data-test-id="mcp-session-failed">{{ $t(`${BASE}.loadFailed`) }}</CEmptyState>
    </PanelBody>

    <PanelBody v-else wide-aside class="flex flex-col gap-4">
      <CPanel data-test-id="mcp-session-calls">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span :class="LABEL" class="flex-1">{{ $t(`${BASE}.toolCalls`) }}</span>
          <span class="text-caption">
            {{ $t(`${BASE}.recordedBy`, { server: session.serverName, client }) }}
          </span>
        </div>
        <ol class="flex flex-col list-none m-0 p-0">
          <li
            v-for="c in calls"
            :key="c.callID"
            class="flex gap-3 py-2.5 border-t border-surface first:border-t-0"
            :data-test-id="`mcp-call-${c.outcome}`"
          >
            <span class="w-11 shrink-0 pt-0.5 text-xs font-semibold tabular-nums text-muted-color">
              {{ c.time }}
            </span>
            <span
              class="shrink-0 w-2 h-2 mt-1.5 rounded-full"
              :class="c.kind.dot"
              aria-hidden="true"
            />
            <div class="flex-1 min-w-0 flex flex-col gap-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <span
                  class="font-mono text-sm font-semibold text-color break-all"
                  data-test-id="mcp-call-tool"
                >
                  {{ c.tool }}
                </span>
                <span
                  class="text-[10px] font-bold tracking-wide px-1.5 py-0.5 rounded"
                  :class="c.kind.tag"
                  data-test-id="mcp-call-kind"
                >
                  {{ $t(`${BASE}.kinds.${c.outcome}`) }}
                </span>
                <span v-if="c.where" class="text-caption" data-test-id="mcp-call-project">
                  {{ $t(`${BASE}.inProject`, { project: c.where }) }}
                </span>
              </div>
              <div
                class="font-mono text-xs leading-normal text-muted-color bg-emphasis border border-surface rounded-md px-2.5 py-1.5 whitespace-pre-wrap break-words"
                data-test-id="mcp-call-args"
              >
                {{ c.args }}
              </div>
              <div
                class="text-sm whitespace-normal break-words"
                :class="c.kind.result || 'text-color'"
                data-test-id="mcp-call-result"
              >
                → {{ c.result }}
              </div>
            </div>
          </li>
        </ol>
        <p
          v-if="session.otherCallCount"
          class="text-caption whitespace-normal break-words"
          data-test-id="mcp-session-other-calls"
        >
          {{ $t(`${BASE}.otherCalls`, { count: session.otherCallCount }, session.otherCallCount) }}
        </p>
      </CPanel>

      <template #aside>
        <div class="flex flex-col gap-4 min-w-0" data-test-id="mcp-session-aside">
          <CPanel data-test-id="mcp-session-facts">
            <dl :class="FACTS">
              <div
                v-for="f in facts"
                :key="f.key"
                :class="FACT"
                :data-test-id="`mcp-fact-${f.key}`"
              >
                <dt :class="LABEL">{{ $t(`${BASE}.facts.${f.key}`) }}</dt>
                <dd
                  class="m-0 text-base text-color whitespace-normal break-words"
                  :class="{ 'font-mono': f.mono }"
                >
                  <!-- Admin's trace opens in a new tab; a project's stays in the project. -->
                  <component
                    :is="org ? CNewTabLink : RouterLink"
                    v-if="f.to"
                    :to="f.to"
                    class="text-primary hover:underline"
                    data-test-id="mcp-fact-article12-link"
                  >
                    {{ $t(`${BASE}.article12Trace`) }}
                    <span class="whitespace-nowrap">
                      {{ f.value }}
                      <i class="pi pi-arrow-up-right text-xs" aria-hidden="true" />
                    </span>
                  </component>
                  <template v-else>{{ f.value }}</template>
                  <span v-if="f.hint" class="block text-caption font-sans">{{ f.hint }}</span>
                </dd>
              </div>
              <div v-if="sections.length" :class="FACT">
                <dt :class="LABEL">{{ $t(`${BASE}.sectionsTouched`) }}</dt>
                <dd class="m-0 flex flex-wrap gap-1.5">
                  <CTypeChip v-for="c in sections" :key="c.key" :icon="c.icon" :label="c.label" />
                </dd>
              </div>
            </dl>
          </CPanel>

          <CPanel data-test-id="mcp-session-changes">
            <div :class="FACTS">
              <span :class="LABEL">{{ $t(`${BASE}.changes`) }}</span>
              <span
                v-if="!changes.length"
                class="text-sm text-muted-color"
                data-test-id="mcp-session-no-changes"
              >
                {{ $t(`${BASE}.noChangesMade`) }}
              </span>
              <ul v-else class="flex flex-col gap-2 list-none m-0 p-0">
                <li
                  v-for="c in changes"
                  :key="c.actionID"
                  class="flex items-start gap-2 text-sm text-color"
                  data-test-id="mcp-session-change"
                >
                  <i
                    class="pi text-xs mt-1"
                    :class="
                      c.error
                        ? 'pi-times text-red-700 dark:text-red-400'
                        : 'pi-check text-green-700 dark:text-green-400'
                    "
                    aria-hidden="true"
                  />
                  <span class="whitespace-normal break-words">{{ c.text }}</span>
                </li>
              </ul>
            </div>
          </CPanel>
        </div>
      </template>
    </PanelBody>
  </div>
</template>

<script setup>
import { RouterLink } from 'vue-router'
import { components, plainKeys, resourceKind } from '@planetcrust/human-vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEventWords } from '../../composables/useEventWords'
import { useRoleText } from '../../composables/useRoleText'
import { STATUS_TONES, callKind, clientLabel, durationLabel } from '../../config/mcpHistory'
import { useConsoleStore } from '../../stores/console'
import { formatClock, formatDate } from '../../utils/time'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import { useSectionChips } from './useSectionChips'

// One MCP session: its tool calls in the order made — when, which tool, how
// it ended, its stored arguments and what came back — beside the facts of its
// connection, the sections it touched and what it changed. As the project's
// history shows it, or with `org` as the organisation's: every call, each
// naming the project it went into. The Article 12 reference opens the
// project's or the admin event log, filtered to its trace.
const props = defineProps({
  project: { type: Object, default: null },
  sessionId: { type: String, required: true },
  org: { type: Boolean, default: false },
})

defineEmits(['back'])

const BASE = 'project.console.mcpHistory'
const SESSION = resourceKind('console:mcp-history')
const LABEL = 'text-sm font-semibold uppercase tracking-wide text-muted-color'
// Facts as rows, each label beside its value.
const FACTS = 'grid grid-cols-[10.5rem_minmax(0,1fr)] gap-x-4 gap-y-2.5 items-baseline m-0'
const FACT = 'grid grid-cols-subgrid col-span-2 items-baseline'

const { CCardGrid, CEmptyState, CNewTabLink, CPanel, CPill, CTypeChip } = components
const { t, locale } = useI18n()
const store = useConsoleStore()
const { roleName } = useRoleText()
const { userName, words } = useEventWords()
const sectionChips = useSectionChips()

const session = ref(null)
const loading = ref(true)
const failed = ref(false)
const missing = ref(false)

const who = computed(() => (session.value ? userName(session.value.userID) : ''))
const started = computed(() => formatDate(session.value?.startedAt, locale.value))
const client = computed(() => (session.value ? clientLabel(session.value) : ''))
const sections = computed(() => sectionChips(session.value?.sections))

const projectNames = computed(() =>
  Object.fromEntries((session.value?.projects || []).map(p => [p.projectID, p.name])),
)
const projectName = id =>
  !id || id === '0' ? t(`${BASE}.organisation`) : projectNames.value[id] || id

const calls = computed(() =>
  (session.value?.calls || []).map(c => ({
    ...c,
    args: plainKeys(c.args),
    result: plainKeys(c.result),
    time: formatClock(c.at, locale.value).slice(0, 5),
    kind: callKind(c.outcome),
    where: props.org ? projectName(c.projectID) : '',
  })),
)

const changes = computed(() =>
  (session.value?.changes || []).map(e => {
    const w = words(e)
    return { ...e, text: [w.object, w.done].filter(Boolean).join(' ') }
  }),
)

const facts = computed(() => {
  const s = session.value
  if (!s) return []
  const roles = s.roles?.length ? s.roles.map(roleName).join(', ') : t(`${BASE}.noRole`)
  const writes = t(`${BASE}.stats.writes`, { count: s.writeCount }, s.writeCount)
  const article12 = props.org
    ? {
        hint: t(`${BASE}.article12HintOrg`),
        to: { name: 'system.actionLog', query: { trace: s.traceID } },
      }
    : {
        hint: t(`${BASE}.article12Hint`),
        to: {
          name: 'project.stage',
          params: { projectId: s.logProjectID, stage: 'manage', section: 'eventLog' },
          query: { trace: s.traceID },
        },
      }
  return [
    { key: 'session', value: s.sessionID, mono: true },
    { key: 'started', value: started.value },
    { key: 'duration', value: durationLabel(t, s.startedAt, s.endedAt) },
    { key: 'authorisedBy', value: props.org ? who.value : `${who.value} · ${roles}` },
    { key: 'client', value: client.value },
    { key: 'oauthClient', value: s.authClient || t(`${BASE}.personalToken`) },
    { key: 'scopes', value: s.scopes ? s.scopes.split(' ').join(', ') : t(`${BASE}.noScopes`) },
    { key: 'transport', value: s.transport },
    { key: 'server', value: [s.serverName, s.serverVersion].filter(Boolean).join(' ') },
    { key: 'toolCalls', value: t(`${BASE}.toolCallsValue`, { calls: s.callCount, writes }) },
    ...(props.org
      ? [
          {
            key: 'projects',
            value: (s.projects || []).map(p => projectName(p.projectID)).join(', '),
          },
        ]
      : []),
    { key: 'article12', value: s.traceID, mono: true, ...article12 },
  ]
})

const load = async () => {
  loading.value = true
  failed.value = false
  missing.value = false
  try {
    session.value = props.org
      ? await store.loadOrgMcpSession(props.sessionId)
      : await store.loadMcpSession(props.project, props.sessionId)
  } catch (e) {
    if (e?.type === 'notFound') missing.value = true
    else failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.sessionId, load)
</script>
