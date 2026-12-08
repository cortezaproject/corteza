<template>
  <div class="flex flex-col gap-4 min-w-0" data-testid="token-usage">
    <div class="flex justify-end">
      <RangeSelect v-model="range" />
    </div>

    <CNotice v-if="error" tone="attention" class="!my-0" data-testid="token-usage-failed">
      {{ $t('agent.tokenUsage.loadFailed') }}
    </CNotice>

    <CLoadingState v-else-if="!usage" />

    <template v-else>
      <div
        class="grid grid-cols-2 md:grid-cols-5 rounded-border border border-surface bg-surface [&>*+*]:border-s divide-surface"
        data-testid="token-usage-totals"
      >
        <div v-for="tile in tiles" :key="tile.key" class="p-3 min-w-0">
          <div class="text-xs font-semibold uppercase tracking-wide text-muted-color">
            {{ tile.label }}
          </div>
          <div class="text-xl font-semibold text-color" :data-testid="`token-usage-${tile.key}`">
            {{ compact(tile.value) }}
          </div>
          <div v-if="tile.note" class="text-caption">
            {{ tile.note }}
          </div>
        </div>
      </div>

      <section class="rounded-border border border-surface bg-surface p-4 min-w-0">
        <h3 class="text-base font-semibold text-color mb-2">
          {{ $t('agent.tokenUsage.chartTitle') }}
        </h3>
        <TrendChart
          :labels="bucketLabels"
          :range-labels="rangeLabels"
          :series="series"
          stacked
          :selectable="false"
          :height="200"
        />
      </section>

      <section class="rounded-border border border-surface bg-surface min-w-0">
        <h3 class="text-base font-semibold text-color px-3 pt-3 pb-1">
          {{ $t('agent.tokenUsage.modelsTitle') }}
        </h3>
        <div class="overflow-x-auto">
          <table class="w-full text-sm" data-testid="token-usage-models">
            <thead>
              <tr class="text-xs uppercase tracking-wide text-muted-color">
                <th class="px-3 py-2 font-semibold text-start">
                  {{ $t('agent.tokenUsage.columns.model') }}
                </th>
                <th class="px-3 py-2 font-semibold text-end">
                  {{ $t('agent.tokenUsage.columns.calls') }}
                </th>
                <th class="px-3 py-2 font-semibold text-end">
                  {{ $t('agent.tokenUsage.columns.tokens') }}
                </th>
                <th class="px-3 py-2 font-semibold text-start w-1/4">
                  {{ $t('agent.tokenUsage.columns.share') }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!usage.byModel.length">
                <td colspan="4" class="px-3 py-3 text-muted-color">
                  {{ $t('agent.tokenUsage.empty') }}
                </td>
              </tr>
              <tr
                v-for="m in usage.byModel"
                :key="`${m.llmProviderID}-${m.model}`"
                class="border-t border-surface"
              >
                <td class="px-3 py-2 whitespace-normal break-words">
                  <span v-if="m.provider" class="text-muted-color">{{ m.provider }} ·</span>
                  {{ m.model || $t('agent.tokenUsage.unknownModel') }}
                </td>
                <td class="px-3 py-2 text-end tabular-nums">{{ full(m.calls) }}</td>
                <td class="px-3 py-2 text-end tabular-nums" :title="split(m)">
                  {{ compact(tokens(m)) }}
                </td>
                <td class="px-3 py-2"><ShareBar :value="share(m)" /></td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section class="rounded-border border border-surface bg-surface min-w-0">
        <h3 class="text-base font-semibold text-color px-3 pt-3 pb-1">
          {{ $t(`agent.tokenUsage.${scope}sTitle`) }}
        </h3>
        <div class="overflow-x-auto">
          <table
            class="w-full min-w-[36rem] text-sm"
            :class="{ 'table-fixed': scope === 'conversation' }"
            :data-testid="`token-usage-${scope}s`"
          >
            <thead>
              <tr class="text-xs uppercase tracking-wide text-muted-color">
                <th
                  class="px-3 py-2 font-semibold text-start"
                  :class="{ 'w-[45%]': scope === 'conversation' }"
                >
                  {{ $t(`agent.tokenUsage.columns.${scope}`) }}
                </th>
                <th
                  v-if="scope === 'conversation'"
                  class="px-3 py-2 font-semibold text-start w-[35%]"
                >
                  {{ $t('agent.tokenUsage.columns.user') }}
                </th>
                <th class="px-3 py-2 font-semibold text-end">
                  {{ $t('agent.tokenUsage.columns.calls') }}
                </th>
                <th class="px-3 py-2 font-semibold text-end">
                  {{ $t('agent.tokenUsage.columns.tokens') }}
                </th>
                <th v-if="scope === 'agent'" class="px-3 py-2 font-semibold text-start w-1/4">
                  {{ $t('agent.tokenUsage.columns.share') }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!rows.length">
                <td colspan="4" class="px-3 py-3 text-muted-color">
                  {{ $t('agent.tokenUsage.empty') }}
                </td>
              </tr>
              <tr v-for="r in rows" :key="r.key" class="border-t border-surface">
                <td class="px-3 py-2 whitespace-normal break-words">
                  <template v-if="r.messaging">
                    <CNewTabLink
                      v-if="r.to"
                      :to="r.to"
                      class="text-primary hover:underline whitespace-normal break-words"
                    >
                      {{ r.name }}
                    </CNewTabLink>
                    <span v-else class="text-muted-color whitespace-normal break-words">
                      {{ r.name }}
                    </span>
                  </template>
                  <button
                    v-else-if="scope === 'conversation'"
                    type="button"
                    class="text-primary hover:underline text-start whitespace-normal break-words"
                    @click="$emit('open-conversation', r.key)"
                  >
                    {{ r.name || $t('agent.tokenUsage.untitledConversation') }}
                  </button>
                  <CNewTabLink
                    v-else-if="r.to"
                    :to="r.to"
                    class="text-primary hover:underline whitespace-normal break-words"
                  >
                    {{ r.name || r.key }}
                  </CNewTabLink>
                  <span v-else>{{ r.name || r.key }}</span>
                  <span v-if="r.started" class="block text-caption">
                    {{ r.started }}
                  </span>
                </td>
                <td
                  v-if="scope === 'conversation'"
                  class="px-3 py-2 whitespace-normal break-words"
                  data-testid="token-usage-started-by"
                >
                  <i18n-t
                    v-if="r.messaging"
                    keypath="agent.tokenUsage.startedIn"
                    tag="span"
                    class="inline-flex flex-wrap items-center gap-1.5"
                  >
                    <template #user>
                      <span>{{ r.user }}</span>
                    </template>
                    <template #place>
                      <CTypeChip
                        resource="system:chat-room"
                        :hue="CHAT_ROOM_HUE"
                        filled
                        :label="$t('agent.tokenUsage.messaging')"
                        data-testid="token-usage-messaging"
                      />
                    </template>
                  </i18n-t>
                  <template v-else>{{ r.user }}</template>
                </td>
                <td class="px-3 py-2 text-end tabular-nums">{{ full(r.calls) }}</td>
                <td class="px-3 py-2 text-end tabular-nums" :title="split(r.totals)">
                  {{ compact(tokens(r.totals)) }}
                </td>
                <td v-if="scope === 'agent'" class="px-3 py-2">
                  <ShareBar :value="share(r.totals)" />
                </td>
              </tr>
            </tbody>
          </table>
          <p
            v-if="scope === 'conversation' && rows.length"
            class="px-3 py-2 text-caption border-t border-surface"
          >
            {{ $t('agent.tokenUsage.conversationsNote') }}
          </p>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup>
import { computed, h, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, RESOURCE_KINDS } from '@planetcrust/human-vue'
import RangeSelect from '@/sections/admin/components/Dashboard/RangeSelect.vue'
import TrendChart from '@/sections/admin/components/Dashboard/TrendChart.vue'
import { useIsDark } from '@/sections/admin/components/Dashboard/chartTheme'
import {
  bucketLabelsFor,
  rangeParams,
  usePreference,
  RANGES,
} from '@/sections/admin/components/Dashboard/useSystemStats'
import { TOKEN_KINDS, tokenColor } from './tokenKinds'

const { CLoadingState, CNewTabLink, CNotice, CTypeChip } = components

const CHAT_ROOM_HUE = RESOURCE_KINDS['system:chat-room'].hue

const props = defineProps({
  // (params: { from, to, bucket }) => Promise<usage>
  load: { type: Function, required: true },
  // what the second table lists: 'conversation' for an agent, 'agent' for a provider
  scope: { type: String, default: 'conversation' },
  // the route an agent row opens, given the row; null for none
  agentRoute: { type: Function, default: null },
})

defineEmits(['open-conversation'])

const { t } = useI18n()
const isDark = useIsDark()

const range = usePreference(
  'agent.tokenUsage.range',
  '30d',
  RANGES.map(r => r.key),
)
const usage = ref(null)
const error = ref(null)
let seq = 0

async function reload() {
  const mine = ++seq
  error.value = null
  try {
    const res = await props.load(rangeParams(range.value))
    if (mine === seq) usage.value = res
  } catch (e) {
    if (mine === seq) error.value = e
  }
}

watch(range, reload, { immediate: true })
defineExpose({ reload })

const labels = computed(() => bucketLabelsFor(usage.value?.range))
const bucketLabels = computed(() => labels.value.short)
const rangeLabels = computed(() => labels.value.long)

const series = computed(() =>
  TOKEN_KINDS.map(k => ({
    key: k.key,
    name: t(`agent.tokenUsage.kinds.${k.key}`),
    color: tokenColor(k.key, isDark.value),
    data: usage.value?.series?.[k.field] || [],
  })),
)

const totals = computed(() => usage.value?.totals || {})

function tokens(x) {
  return TOKEN_KINDS.reduce((sum, k) => sum + (x?.[k.field] || 0), 0)
}

const allTokens = computed(() => tokens(totals.value))

const tiles = computed(() => {
  const tt = totals.value
  const input = (tt.inputTokens || 0) + (tt.cacheReadTokens || 0) + (tt.cacheWriteTokens || 0)
  const cached = input ? Math.round((100 * (tt.cacheReadTokens || 0)) / input) : 0
  return [
    {
      key: 'calls',
      label: t('agent.tokenUsage.tiles.calls'),
      value: tt.calls || 0,
    },
    {
      key: 'input',
      label: t('agent.tokenUsage.kinds.input'),
      value: tt.inputTokens || 0,
      note: t('agent.tokenUsage.tiles.inputNote'),
    },
    {
      key: 'cacheRead',
      label: t('agent.tokenUsage.kinds.cacheRead'),
      value: tt.cacheReadTokens || 0,
      note: input ? t('agent.tokenUsage.tiles.cacheReadNote', { percent: cached }) : '',
    },
    {
      key: 'cacheWrite',
      label: t('agent.tokenUsage.kinds.cacheWrite'),
      value: tt.cacheWriteTokens || 0,
    },
    {
      key: 'output',
      label: t('agent.tokenUsage.kinds.output'),
      value: tt.outputTokens || 0,
    },
  ]
})

const rows = computed(() => {
  if (!usage.value) return []
  if (props.scope === 'agent') {
    return (usage.value.byAgent || []).map(a => ({
      key: a.agentID,
      name: a.name,
      calls: a.calls,
      totals: a,
      to: props.agentRoute ? props.agentRoute(a) : null,
    }))
  }
  return (usage.value.byConversation || []).map(c => ({
    key: c.conversationID,
    name: c.messaging ? messagingName(c) : c.firstMessage,
    messaging: !!c.messaging,
    to:
      c.messaging && c.chatRoomID ? { name: 'messaging', params: { roomID: c.chatRoomID } } : null,
    user: c.user,
    started: c.startedAt ? new Date(c.startedAt).toLocaleString() : '',
    calls: c.calls,
    totals: c,
  }))
})

// A Messaging run's conversation as the caller may know it: a room by its
// name, a private conversation as one, and one the caller is not in as such.
function messagingName(c) {
  if (!c.chatRoomID) return t('agent.tokenUsage.messagingNotIn')
  if (c.chatRoomKind === 'direct') return t('agent.tokenUsage.messagingPrivate')
  return c.chatRoom
}

function share(x) {
  return allTokens.value ? tokens(x) / allTokens.value : 0
}

const compactFormat = new Intl.NumberFormat(undefined, {
  notation: 'compact',
  maximumFractionDigits: 1,
})

function compact(n) {
  return compactFormat.format(n || 0)
}

function full(n) {
  return Number(n || 0).toLocaleString()
}

// the four kinds of a row, for its hover
function split(x) {
  return TOKEN_KINDS.map(
    k => `${t(`agent.tokenUsage.kinds.${k.key}`)}: ${full(x?.[k.field])}`,
  ).join('\n')
}

// A horizontal bar for a row's part of the whole.
function ShareBar({ value }) {
  return h('div', { class: 'h-1.5 rounded-full bg-emphasis overflow-hidden' }, [
    h('div', {
      class: 'h-full rounded-full bg-primary',
      style: { width: `${Math.max(0, Math.min(1, value)) * 100}%` },
    }),
  ])
}
ShareBar.props = ['value']
</script>
