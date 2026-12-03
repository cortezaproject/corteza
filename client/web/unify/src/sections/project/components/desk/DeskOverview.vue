<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="desk-overview">
    <CNotice v-if="!canSee" tone="info" data-test-id="desk-overview-not-allowed">
      {{ $t(`${S}.notAllowed`) }}
    </CNotice>

    <template v-else>
      <CPanel flush data-test-id="desk-overview-queues">
        <div
          class="hidden md:flex items-center gap-4 px-4 py-2 border-b border-surface text-xs font-bold uppercase tracking-wide text-muted-color"
        >
          <span style="flex: 3 1 14rem">{{ $t(`${S}.columns.queue`) }}</span>
          <span v-for="c in COUNTS" :key="c" class="text-end" style="flex: 1 1 5rem">
            {{ $t(`${S}.columns.${c}`) }}
          </span>
        </div>
        <CEmptyState v-if="failed" data-test-id="desk-overview-failed">
          {{ $t(`${S}.failed`) }}
        </CEmptyState>
        <div v-else class="divide-y divide-surface">
          <button
            v-for="q in rows"
            :key="q.value"
            type="button"
            class="group w-full flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 text-start hover:bg-emphasis"
            :data-test-id="`desk-overview-${q.value}`"
            @click="goQueue(q)"
          >
            <CEntityLabel
              lift
              :icon="q.icon"
              :hue="q.hue"
              :subtitle="q.subtitle"
              style="flex: 3 1 14rem"
            >
              <template #title>{{ q.name }}</template>
            </CEntityLabel>
            <span
              v-for="c in COUNTS"
              :key="c"
              class="flex md:block items-baseline justify-between gap-2 text-sm md:text-end tabular-nums"
              :class="toneOf(c, q)"
              style="flex: 1 1 5rem"
            >
              <span class="md:hidden text-xs font-bold uppercase tracking-wide text-muted-color">
                {{ $t(`${S}.columns.${c}`) }}
              </span>
              <span :data-test-id="`desk-overview-${q.value}-${c}`">{{ cell(c, q) }}</span>
            </span>
          </button>
        </div>
      </CPanel>

      <CPanel flush data-test-id="desk-overview-escalations">
        <div class="flex items-center gap-2 px-4 pt-3 pb-2 border-b border-surface">
          <span class="text-item-title">{{ $t(`${S}.escalations`) }}</span>
          <span class="text-caption" data-test-id="desk-overview-escalations-count">
            {{ escalations.length }}
          </span>
        </div>
        <CEmptyState v-if="!escalations.length" data-test-id="desk-overview-escalations-empty">
          {{ $t(`${S}.noEscalations`) }}
        </CEmptyState>
        <div v-else class="divide-y divide-surface">
          <button
            v-for="e in escalations"
            :key="e.request.id"
            type="button"
            class="w-full flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3 text-start hover:bg-emphasis"
            :data-test-id="`desk-overview-escalation-${e.request.id}`"
            @click="goRequest(e.request)"
          >
            <CPill :tone="PRIORITY_TONE[e.request.priority]">
              {{ $t(`${R}.priorities.${e.request.priority}`) }}
            </CPill>
            <span class="text-xs font-semibold text-muted-color">{{ e.request.ref }}</span>
            <span
              class="text-body font-semibold min-w-0 whitespace-normal break-words"
              style="flex: 1 1 14rem"
            >
              {{ e.request.title }}
            </span>
            <span
              class="text-sm text-muted-color"
              :data-test-id="`desk-overview-escalation-${e.request.id}-told`"
            >
              {{ e.told }}
            </span>
            <RequestSlaClock
              :request="e.request"
              :now="now"
              :warn="store.deskWarn"
              :test-id="`desk-overview-escalation-${e.request.id}-sla`"
            />
          </button>
        </div>
      </CPanel>
    </template>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { OPEN_STATUSES, PRIORITY_TONE, requestFromApi, typeSection } from '../../config/requests'
import { personName } from '../../config/people'
import { bySla, isHot, slaClock } from '../../config/sla'
import { queuesOf, stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import RequestSlaClock from '../requests/RequestSlaClock.vue'
import { useMinuteNow } from '../requests/useSla'
import { listAll } from '@/utils/listAll'

// The Service overview: each queue's open requests the viewer reads, those
// unassigned, near breach and breached, and the share of the last 30 days'
// resolved ones that met their service level; then every open request whose
// clock warned or escalated, the most urgent first, with who it told. Shown
// to whoever may change the desk settings.
const { CEmptyState, CEntityLabel, CNotice, CPanel, CPill } = components

const S = 'project.console.desk.overview'
const R = 'project.console.requests'
const COUNTS = ['open', 'unassigned', 'nearBreach', 'breached', 'met']

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const router = useRouter()
const store = useConsoleStore()
const rbac = useRBACStore()
const now = useMinuteNow()

const canSee = computed(() => rbac.can('system/', 'settings.manage'))
const counts = ref({})
const hot = ref([])
const failed = ref(false)

const userName = id => personName(id, store.userById)
const isSet = id => !!id && String(id) !== '0'

const categories = stageByKey('manage').sections.filter(s => s.group === 'categories')
const rows = computed(() =>
  categories.flatMap(c =>
    queuesOf(c.key)
      .filter(q => counts.value[q.value])
      .map(q => {
        const owner = userName(store.deskQueues[q.value]?.ownerID)
        return {
          ...q,
          category: c.key,
          name: t(q.labelKey),
          subtitle: owner ? `${t(c.labelKey)} · ${owner}` : t(c.labelKey),
          icon: c.subs.find(s => s.key === q.key)?.icon || c.icon,
          hue: c.hue,
          ...counts.value[q.value],
        }
      }),
  ),
)

const cell = (c, q) => {
  if (c !== 'met') return q[c]
  return q.resolved ? t(`${S}.metPct`, { n: Math.round((q.met / q.resolved) * 100) }) : '—'
}
const toneOf = (c, q) => {
  if (c === 'breached' && q.breached) return 'text-red-600 dark:text-red-400 font-semibold'
  if (c === 'nearBreach' && q.nearBreach) return 'text-amber-700 dark:text-amber-400 font-semibold'
  return ''
}

// Who a request's clock told, as the desk tells: a breach the escalation
// person, else the queue's owner; a warning the queue's owner and the
// assignee, else the escalation person.
const toldOf = r => {
  const owner = store.deskQueues[r.queue]?.ownerID
  const escalate = store.deskSla.escalateTo
  const breached = ['respond', 'resolve'].some(
    w => slaClock(r, w, now.value, store.deskWarn)?.state === 'breached',
  )
  return breached
    ? toldLine([[escalate], [owner]], 'escalatedTo', 'escalatedNameless', 'nobodyToEscalate')
    : toldLine([[owner, r.assigneeID], [escalate]], 'warned', 'warnedNameless', 'nobodyToWarn')
}

// The first of `choices` with someone in it, named as the reader sees them:
// `key` with the names, `nameless` when the reader sees none of them.
const toldLine = (choices, key, nameless, nobody) => {
  const ids = choices.map(c => c.filter(isSet)).find(c => c.length)
  if (!ids) return t(`${S}.${nobody}`)
  const names = [...new Set(ids.map(userName).filter(Boolean))]
  return names.length ? t(`${S}.${key}`, { names: names.join(', ') }) : t(`${S}.${nameless}`)
}

const escalations = computed(() =>
  hot.value
    .filter(r => isHot(r, now.value, store.deskWarn))
    .sort(bySla(now.value))
    .map(request => ({ request, told: toldOf(request) })),
)

async function load() {
  if (!canSee.value) return
  failed.value = false
  try {
    const [overview, list] = await Promise.all([
      $SystemAPI.projectRequestDeskOverview(),
      listAll($SystemAPI, 'projectRequestDeskList', {
        slaHot: true,
        status: OPEN_STATUSES,
        limit: 500,
      }),
    ])
    counts.value = overview?.queues || {}
    hot.value = (list?.set || []).map(requestFromApi)
    store
      .ensureUsers(hot.value.map(r => r.assigneeID).filter(id => id && id !== '0'))
      .catch(() => {})
  } catch {
    failed.value = true
  }
}
onMounted(load)

const goQueue = q =>
  router.push({ name: 'desk', params: { section: q.category }, query: { sub: q.key } })
// A request opens in its own queue's list.
const goRequest = r => {
  const section = typeSection(r.type)
  const sub = queuesOf(section).find(q => q.value === r.queue)?.key
  router.push({
    name: 'desk',
    params: { section },
    query: { ...(sub ? { sub } : {}), panel: r.id },
  })
}
</script>
