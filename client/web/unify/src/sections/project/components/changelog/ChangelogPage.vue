<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="changelog">
    <SectionLead :text="$t(`${C}.${isDraft ? 'lead' : 'leadReadOnly'}`, { version: versionLabel })">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="changelog-count"
      >
        {{ $t(`${C}.${more ? 'countMore' : 'count'}`, { count: entries.length }, entries.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      v-model:filter="filter"
      :filters="filterSpecs"
      :search-placeholder="$t(`${C}.search`)"
      test-id="changelog"
    />

    <CPanel v-if="pending" flush data-test-id="changelog-loading">
      <CTableSkeleton />
    </CPanel>

    <CEmptyState v-else-if="failed" data-test-id="changelog-failed">
      {{ $t(`${C}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!shown.length" data-test-id="changelog-empty">
      {{ entries.length ? $t(`${C}.noMatch`) : $t(`${C}.empty`) }}
    </CEmptyState>

    <CPanel flush v-else data-test-id="changelog-list">
      <section v-for="g in groups" :key="g.key">
        <h4
          class="m-0 px-4 py-2 border-b border-surface body-bg text-xs font-semibold text-muted-color"
          :class="{ 'border-t': g !== groups[0] }"
        >
          {{ formatDay(g.at, locale) }}
        </h4>
        <ol class="m-0 p-0 list-none">
          <EventLogEntry
            v-for="e in g.entries"
            :key="e.actionID"
            :entry="e"
            :project="project"
            test-id="changelog"
          />
        </ol>
      </section>
    </CPanel>

    <div v-if="more && !loading" class="flex justify-center">
      <Button
        :label="$t(`${C}.more`)"
        icon="pi pi-angle-down"
        size="small"
        severity="secondary"
        variant="outlined"
        :loading="loadingMore"
        data-test-id="changelog-more"
        @click="loadMore"
      />
    </div>
  </div>
</template>

<script setup>
import { components, useHeldLoading } from '@planetcrust/human-vue'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEventWords } from '../../composables/useEventWords'
import { passes } from '../../config/changelog'
import { dayGroups } from '../../config/eventLog'
import { textMatches } from '../../config/registerFilters'
import { useConsoleStore, versionLabel as labelOf } from '../../stores/console'
import { formatDay } from '../../utils/time'
import EventLogEntry from '../eventLog/EventLogEntry.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'

// Change log: every configuration change recorded against this version,
// newest first, under its day — in the event log's rows: where in the console
// it was made, what changed, who and when. Pages of fifty, older ones on
// request.
const props = defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const C = 'project.console.changeLog'
const PAGE = 50

const { CEmptyState, CPanel, CTableSkeleton } = components
const { t, locale } = useI18n()
const store = useConsoleStore()
const { userName, who, areaLabel, words } = useEventWords()

const entries = ref([])
const loading = ref(true)
const pending = useHeldLoading(loading)
const loadingMore = ref(false)
const failed = ref(false)
const more = ref(false)

const versionLabel = computed(() => labelOf(props.project))
const isDraft = computed(() => props.project.status === 'draft')

const load = async () => {
  try {
    const set = await store.loadChangelog(props.project)
    entries.value = set
    more.value = set.length === PAGE
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

const loadMore = async () => {
  loadingMore.value = true
  try {
    const last = entries.value[entries.value.length - 1]
    const set = await store.loadChangelog(props.project, last?.actionID || '')
    entries.value = [...entries.value, ...set]
    more.value = set.length === PAGE
  } finally {
    loadingMore.value = false
  }
}

onMounted(load)

const query = ref('')
const filter = ref({ area: '', actor: '' })

const uniq = list => list.filter((v, i) => list.indexOf(v) === i)

const filterSpecs = computed(() => [
  {
    key: 'area',
    label: t(`${C}.filters.area`),
    all: t(`${C}.filters.anyArea`),
    options: uniq(entries.value.map(e => e.area).filter(Boolean)).map(value => ({
      value,
      label: areaLabel({ area: value }),
    })),
  },
  {
    key: 'actor',
    label: t(`${C}.filters.actor`),
    all: t(`${C}.filters.anyone`),
    options: uniq(entries.value.map(e => String(e.actorID))).map(value => ({
      value,
      label: userName(value),
    })),
  },
])

const shown = computed(() =>
  entries.value.filter(e => {
    if (!passes(e, filter.value)) return false
    const w = words(e)
    return textMatches(query.value, w.object, w.done, areaLabel(e), who(e))
  }),
)

const groups = computed(() => dayGroups(shown.value))
</script>
