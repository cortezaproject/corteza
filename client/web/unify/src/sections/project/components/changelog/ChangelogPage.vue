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

    <div v-if="loading" class="flex justify-center py-10">
      <ProgressSpinner />
    </div>

    <CEmptyState v-else-if="failed" data-test-id="changelog-failed">
      {{ $t(`${C}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!shown.length" data-test-id="changelog-empty">
      {{ entries.length ? $t(`${C}.noMatch`) : $t(`${C}.empty`) }}
    </CEmptyState>

    <ol
      v-else
      class="bg-surface border border-surface rounded-xl divide-y divide-surface shadow-sm"
      data-test-id="changelog-list"
    >
      <li
        v-for="e in shown"
        :key="e.actionID"
        class="flex items-start gap-4 p-4 flex-wrap sm:flex-nowrap"
        :data-test-id="`changelog-entry-${e.actionID}`"
        :data-area="areaKey(e)"
        :data-action="e.action"
      >
        <CTypeChip :icon="areaIcon(e)" class="shrink-0 mt-0.5">{{ areaLabel(e) }}</CTypeChip>
        <div class="flex-1 min-w-0 flex flex-col gap-1">
          <span class="text-sm font-medium text-color whitespace-normal break-words">
            {{ what(e) }}
          </span>
          <ul v-if="deltaLines(e).length" class="flex flex-col gap-0.5">
            <li
              v-for="d in deltaLines(e)"
              :key="d.key"
              class="text-xs text-muted-color whitespace-normal break-words"
            >
              <template v-if="d.field">
                {{ $t(`${C}.field.${d.field}`, { name: d.key }) }}
              </template>
              <template v-else-if="d.long">{{ $t(`${C}.changed`, { key: d.key }) }}</template>
              <template v-else>
                {{
                  $t(`${C}.delta`, { key: d.key, before: d.before || '—', after: d.after || '—' })
                }}
              </template>
            </li>
          </ul>
        </div>
        <span class="shrink-0 text-xs text-muted-color text-right">
          <span class="block text-color">{{ userName(e.actorID) }}</span>
          {{ when(e.timestamp) }}
        </span>
      </li>
    </ol>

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
import { components } from '@planetcrust/human-vue'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import {
  areaKey,
  areaOf,
  deltaLines,
  isProjectAction,
  memberOf,
  nameOf,
  passes,
  typeOf,
} from '../../config/changelog'
import { textMatches } from '../../config/registerFilters'
import { stageByKey } from '../../config/stages'
import { useConsoleStore, versionLabel as labelOf } from '../../stores/console'
import { formatDate } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'

// Change log: every configuration change recorded against this version,
// newest first — where in the console it was made, what changed, who and when.
// Pages of fifty, older ones on request.
const props = defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const C = 'project.console.changeLog'
const PAGE = 50

const { CEmptyState, CTypeChip } = components
const { t, te, locale } = useI18n()
const store = useConsoleStore()
const { stageName, sectionName, roleName } = useRoleText()

const entries = ref([])
const loading = ref(true)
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

const userName = id => store.userById(id)?.name || String(id)
const when = iso => formatDate(iso, locale.value)

const areaLabel = e => {
  const [stage, section] = areaOf(e)
  return section ? `${stageName(stage)} › ${sectionName(section)}` : stageName(stage)
}

const areaIcon = e => {
  const [stage, section] = areaOf(e)
  const s = stageByKey(stage)
  return s?.sections.find(x => x.key === section)?.icon || s?.icon || 'pi pi-circle'
}

// What happened, in words: the project's own actions by name, a membership
// change with who and which roles, anything else as a verb, a kind and the
// name the log gave it.
const what = e => {
  const member = memberOf(e)
  if (member?.roleName) {
    return t(`${C}.roleMember.${e.action}`, {
      name: userName(member.userID),
      role: member.roleName,
    })
  }
  if (isProjectAction(e) && member) {
    return t(`${C}.member.${e.action}`, {
      name: userName(member.userID),
      roles: member.roles.map(roleName).join(', '),
    })
  }
  if (isProjectAction(e)) {
    const key = `${C}.project.${e.action}`
    return te(key) ? t(key) : e.description
  }
  const verbKey = `${C}.verbs.${e.action}`
  const typeKey = `${C}.types.${typeOf(e.resource).replace(':', '.')}`
  const verb = te(verbKey) ? t(verbKey) : e.action
  const kind = te(typeKey) ? t(typeKey) : typeOf(e.resource)
  const name = nameOf(e)
  return name ? t(`${C}.entry`, { verb, kind, name }) : t(`${C}.entryNoName`, { verb, kind })
}

const uniq = list => list.filter((v, i) => list.indexOf(v) === i)

const filterSpecs = computed(() => [
  {
    key: 'area',
    label: t(`${C}.filters.area`),
    all: t(`${C}.filters.anyArea`),
    options: uniq(entries.value.map(areaKey)).map(value => ({
      value,
      label: areaLabel(entries.value.find(e => areaKey(e) === value)),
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
  entries.value.filter(
    e =>
      passes(e, filter.value) &&
      textMatches(query.value, what(e), areaLabel(e), userName(e.actorID)),
  ),
)
</script>
