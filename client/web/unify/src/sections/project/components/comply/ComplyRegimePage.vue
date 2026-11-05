<template>
  <SubmissionRecord
    v-if="openId"
    :project="project"
    :submission-id="openId"
    :obligations="obligations"
    :system-name="systemName"
    :version-name="versionName"
    :regime="regime"
    @back="close"
    @changed="onChanged"
    @removed="onRemoved"
  />

  <div v-else class="flex flex-col gap-3 lg:gap-4" data-test-id="comply-page">
    <SectionLead :text="lead" />

    <CPanel
      :title="$t(`${T}.context.line`, { count: obligations.length })"
      icon="pi pi-building-columns"
      hue="blue"
      data-test-id="comply-context"
    >
      <div class="flex flex-wrap items-start gap-3">
        <p class="flex-[1_1_16rem] text-description">{{ $t(`${T}.context.note`) }}</p>
        <div class="flex gap-0.5 rounded-lg bg-emphasis p-0.5" role="tablist">
          <button
            v-for="v in VIEWS"
            :key="v"
            type="button"
            role="tab"
            :aria-selected="shown === v"
            class="h-8 px-3 rounded-md text-sm font-semibold transition-colors"
            :class="
              shown === v ? 'bg-surface text-color shadow-sm' : 'text-muted-color hover:text-color'
            "
            :data-test-id="`comply-view-${v}`"
            @click="shown = v"
          >
            {{ $t(`${T}.views.${v}`) }}
          </button>
        </div>
      </div>
    </CPanel>

    <ObligationCatalogue
      v-if="shown === 'obligations'"
      :obligations="obligations"
      :submissions="submissions"
      :pending="pending"
      :can-generate="canGenerate"
      :system-name="systemName"
      :version-name="versionName"
      @generate="startNew"
      @open="open"
    />
    <SubmissionList
      v-else
      :obligations="obligations"
      :submissions="submissions"
      :pending="pending"
      :can-generate="canGenerate"
      :systems="systemOptions"
      :versions="versions"
      :system-name="systemName"
      :version-name="versionName"
      @new="startNew('')"
      @open="open"
      @catalogue="shown = 'obligations'"
    />

    <NewSubmissionDialog
      v-model:visible="creating"
      :obligations="obligations"
      :obligation="newObligation"
      :submissions="submissions"
      :systems="systems"
      :versions="versions"
      :current-version="String(project.projectID)"
      :system-name="systemName"
      :version-name="versionName"
      :busy="generating"
      @create="generate"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { REGIMES, submissionFromApi } from '../../config/comply'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useConsoleStore } from '../../stores/console'
import SectionLead from '../shared/SectionLead.vue'
import NewSubmissionDialog from './NewSubmissionDialog.vue'
import ObligationCatalogue from './ObligationCatalogue.vue'
import SubmissionList from './SubmissionList.vue'
import SubmissionRecord from './SubmissionRecord.vue'

const { CPanel } = components

// The page's two lists: what has been generated, and what can be.
const VIEWS = ['submissions', 'obligations']

// Comply › EU AI Act: every report the project owes under the regime, as the
// submissions generated so far and the catalogue of obligations they answer.
// A submission opens as a record with its report and its filing. Submissions
// belong to the chain; each names the version it reports on, so who may write
// them goes by the role matrix and not by the open version's state.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  view: { type: String, default: 'cards' },
  lead: { type: String, default: '' },
})

const T = 'project.console.comply'
const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { openId, open, close } = useOpenPanel()

const regime = REGIMES.euAiAct
const projectID = computed(() => String(props.project.projectID))
const canGenerate = useAreaCapability(() => props.project, regime.area, 'edit')

const shown = ref('submissions')
const obligations = ref([])
const submissions = ref([])
const systems = ref([])
const pending = ref(true)

const versions = computed(() => store.versionsFor(props.project))
const versionName = id => versions.value.find(v => v.id === String(id))?.label || ''

// Every AI system of the chain's versions, each with the version it is on.
const systemName = id =>
  systems.value.find(s => s.id === String(id))?.name || (id ? t(`${T}.untitledSystem`) : '')

const systemOptions = computed(() => {
  const seen = new Map()
  for (const s of systems.value) if (!seen.has(s.id)) seen.set(s.id, s)
  return [...seen.values()]
})

const loadSubmissions = async () => {
  const { set = [] } = await $SystemAPI.projectSubmissionList({
    projectID: projectID.value,
    regime: regime.regime,
  })
  submissions.value = set.map(submissionFromApi)
}

const loadSystems = async () => {
  const lists = await Promise.all(
    versions.value.map(v =>
      $SystemAPI
        .projectAiSystemList({ projectID: v.id })
        .then(({ set = [] }) =>
          set.map(s => ({
            id: String(s.projectAiSystemID),
            name: s.meta?.short || s.handle || '',
            versionID: v.id,
          })),
        )
        .catch(() => []),
    ),
  )
  systems.value = lists.flat()
}

onMounted(async () => {
  try {
    const root = props.project.rootProjectID || props.project.projectID
    if (!store.hasVersions(root)) await store.listRevisions(props.project.projectID)
    const [cat] = await Promise.all([
      $SystemAPI.projectSubmissionCatalogue({ projectID: projectID.value, regime: regime.regime }),
      loadSubmissions(),
      loadSystems(),
    ])
    obligations.value = cat?.obligations || []
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err)
  } finally {
    pending.value = false
  }
})

const creating = ref(false)
const newObligation = ref('')
const generating = ref(false)

const startNew = key => {
  newObligation.value = key || obligations.value[0]?.key || ''
  creating.value = true
}

const generate = async ({ obligation, aiSystemID, revisionID, scope, dueAt, dueNote }) => {
  generating.value = true
  try {
    const raw = await $SystemAPI.projectSubmissionCreate({
      projectID: projectID.value,
      regime: regime.regime,
      obligation,
      aiSystemID: aiSystemID || undefined,
      revisionID,
      scope,
      dueAt: dueAt || undefined,
      dueNote,
    })
    const made = submissionFromApi(raw)
    submissions.value = [...submissions.value, made]
    creating.value = false
    open(made.id)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${T}.generateFailed`))(err)
  } finally {
    generating.value = false
  }
}

const onChanged = s => {
  submissions.value = submissions.value.map(x => (x.id === s.id ? s : x))
}

const onRemoved = id => {
  submissions.value = submissions.value.filter(x => x.id !== id)
  close()
}
</script>
