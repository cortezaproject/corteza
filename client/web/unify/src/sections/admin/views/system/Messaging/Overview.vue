<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.messaging.area.title') }}</span>
  </Teleport>

  <CViewContainer>
    <div class="flex flex-col gap-4" data-testid="admin-messaging-overview">
      <MessagingHeader />

      <CLoadingState v-if="loading" />
      <CErrorState
        v-else-if="failed !== null"
        :message="$t('system.messaging.overview.loadFailed')"
        :detail="failed"
        retry
        @retry="load"
      />

      <template v-else-if="data">
        <div class="grid grid-cols-2 lg:grid-cols-5 gap-4">
          <CCard
            v-for="s in stats"
            :key="s.key"
            :title="s.label"
            :data-testid="`admin-messaging-stat-${s.key}`"
          >
            <div class="flex flex-col gap-0.5 min-w-0">
              <span class="text-2xl font-semibold tabular-nums">{{ s.value }}</span>
              <span class="text-caption whitespace-normal break-words">{{ s.note }}</span>
            </div>
          </CCard>
        </div>

        <div class="grid grid-cols-1 xl:grid-cols-5 gap-4">
          <CPanel
            class="xl:col-span-3"
            :title="$t('system.messaging.overview.perDay.title')"
            :description="$t('system.messaging.overview.perDay.description')"
          >
            <TrendChart :labels="dayLabels" :series="daySeries" :height="200" :selectable="false" />
          </CPanel>

          <CPanel
            class="xl:col-span-2"
            :title="$t('system.messaging.overview.busiest.title')"
            :description="$t('system.messaging.overview.busiest.description')"
          >
            <p v-if="!data.busiest.length" class="text-muted-color">
              {{ $t('system.messaging.overview.busiest.none') }}
            </p>
            <ul v-else class="flex flex-col gap-3" data-testid="admin-messaging-busiest">
              <li v-for="b in data.busiest" :key="b.roomID" class="flex flex-col gap-1">
                <div class="flex items-baseline justify-between gap-3">
                  <CNewTabLink
                    :to="{ name: 'system.messaging.rooms', query: { panel: b.roomID } }"
                    class="min-w-0 whitespace-normal break-words hover:underline"
                  >
                    {{ conversationName(b) }}
                  </CNewTabLink>
                  <span class="text-caption tabular-nums shrink-0">
                    {{
                      $t('system.messaging.overview.messages', { count: b.messages }, b.messages)
                    }}
                  </span>
                </div>
                <div class="h-1.5 rounded-full bg-emphasis overflow-hidden">
                  <div
                    class="h-full rounded-full"
                    :style="{
                      width: barWidth(b.messages, data.busiest[0].messages),
                      background: barColor,
                    }"
                  />
                </div>
              </li>
            </ul>

            <h3 class="mt-6 mb-3 text-base font-semibold">
              {{ $t('system.messaging.overview.storage.title') }}
            </h3>
            <p v-if="!data.storage.length" class="text-muted-color">
              {{ $t('system.messaging.overview.storage.none') }}
            </p>
            <ul v-else class="flex flex-col gap-3" data-testid="admin-messaging-storage">
              <li v-for="s in data.storage" :key="s.userID" class="flex flex-col gap-1">
                <div class="flex items-center justify-between gap-3">
                  <CUserAvatar :user-i-d="s.userID" with-name size="xs" class="min-w-0" />
                  <span class="text-caption tabular-nums shrink-0">{{ sizeOf(s.bytes) }}</span>
                </div>
                <div class="h-1.5 rounded-full bg-emphasis overflow-hidden">
                  <div
                    class="h-full rounded-full bg-surface-400"
                    :style="{ width: barWidth(s.bytes, data.storage[0].bytes) }"
                  />
                </div>
              </li>
            </ul>
          </CPanel>
        </div>
      </template>
    </div>
  </CViewContainer>
</template>

<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, fileSize, roomTitle, useIsDark, useUserStore } from '@planetcrust/human-vue'
import TrendChart from '../../../components/Dashboard/TrendChart.vue'
import { seriesColor } from '../../../components/Dashboard/chartTheme'
import MessagingHeader from './MessagingHeader.vue'

// Messaging on the instance in figures: its conversations, the people who
// post, the last 30 days of messages, the busiest conversations this week and
// whose files take most room. Nothing a conversation says.
const { CCard, CErrorState, CLoadingState, CNewTabLink, CPanel, CUserAvatar, CViewContainer } =
  components

const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const users = useUserStore()
const isDark = useIsDark()

const data = ref(null)
const loading = ref(false)
const failed = ref(null)

async function load() {
  loading.value = true
  failed.value = null
  try {
    data.value = await $SystemAPI.chatAdminOverview()
    const people = new Set([
      ...(data.value.busiest || []).flatMap(b => b.people || []),
      ...(data.value.storage || []).map(s => s.userID),
    ])
    users.resolveUsers([...people]).catch(() => {})
  } catch (e) {
    failed.value = String(e?.message || '')
  } finally {
    loading.value = false
  }
}

const number = n => Number(n || 0).toLocaleString(locale.value)
const sizeOf = bytes => fileSize(Number(bytes || 0), locale.value)

const stats = computed(() => {
  const d = data.value
  if (!d) return []
  return [
    {
      key: 'rooms',
      label: t('system.messaging.overview.stats.rooms'),
      value: number(d.rooms),
      note: t('system.messaging.overview.stats.unowned', { count: d.unowned }, d.unowned),
    },
    {
      key: 'direct',
      label: t('system.messaging.overview.stats.direct'),
      value: number(d.direct),
      note: t('system.messaging.overview.stats.directNote'),
    },
    {
      key: 'people',
      label: t('system.messaging.overview.stats.people'),
      value: number(d.active30),
      note: t('system.messaging.overview.stats.peopleNote', {
        week: number(d.active7),
        all: number(d.people),
      }),
    },
    {
      key: 'messages',
      label: t('system.messaging.overview.stats.messages'),
      value: number(d.messages7),
      note: t('system.messaging.overview.stats.messagesNote'),
    },
    {
      key: 'files',
      label: t('system.messaging.overview.stats.files'),
      value: sizeOf(d.fileBytes),
      note: t('system.messaging.overview.stats.filesNote', { count: d.files }, d.files),
    },
  ]
})

const dayLabels = computed(() =>
  (data.value?.days || []).map(d =>
    new Date(`${d.day}T00:00:00`).toLocaleDateString(locale.value, {
      month: 'short',
      day: 'numeric',
    }),
  ),
)
const barColor = computed(() => seriesColor('activity', isDark.value))
const daySeries = computed(() => [
  {
    key: 'messages',
    name: t('system.messaging.overview.perDay.series'),
    color: barColor.value,
    data: (data.value?.days || []).map(d => d.messages),
  },
])

const barWidth = (n, top) => `${Math.max(4, Math.round((100 * n) / Math.max(top, 1)))}%`

// A room by its name, a private conversation by its people.
const conversationName = b =>
  b.kind === 'direct'
    ? roomTitle(
        { kind: 'direct', members: (b.people || []).map(userID => ({ userID })) },
        '',
        id => users.findByID(id),
        '',
        locale.value,
      ) || t('system.messaging.rooms.private')
    : b.name

onMounted(load)
</script>
