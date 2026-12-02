<template>
  <div v-if="sub" class="flex flex-col" data-test-id="comply-record">
    <PanelHeader
      :title="obligation.name || sub.obligation"
      :subtitle="meta"
      :icon="obligationIcon(obligation)"
      :tint="obligationHue(obligation)"
      :back-label="w(`record.back`)"
      :delete-label="w(`record.delete`)"
      :editable="sub.canDelete"
      :deletable="sub.canDelete"
      @back="$emit('back')"
      @delete="remove"
    >
      <template #tags>
        <CPill :tone="STATUS_TONE[sub.status]" data-test-id="comply-record-status">
          {{ w(`status.${sub.status}`) }}
        </CPill>
      </template>
      <template v-if="mayGrant" #grant>
        <CPermissionsButton
          v-tooltip.bottom="$t('general.label.permissions')"
          :resource="`corteza::system:project-submission/${sub.id}`"
          :title="obligation.name || sub.obligation"
          :target="obligation.name || sub.obligation"
          :aria-label="$t('general.label.permissions')"
          data-test-id="comply-record-permissions"
        />
      </template>
      <template #tabs>
        <PanelTabs v-model="tab" :tabs="tabs" test-id="comply-record" />
      </template>
    </PanelHeader>

    <PanelBody v-if="tab === 'report'" role="tabpanel">
      <SubmissionReport
        :submission="sub"
        :busy="busy"
        :user-name="userName"
        @regenerate="regenerate"
        @export="exportPdf"
        @answer="answer"
        @source="source = $event"
      />
    </PanelBody>
    <PanelBody v-else role="tabpanel">
      <SubmissionDetails
        :submission="sub"
        :obligation="obligation"
        :project="project"
        :system-name="systemName"
        :version-name="versionName"
        :busy="busy"
        @export="exportPdf"
      />
      <template #aside>
        <SubmissionProgress
          :submission="sub"
          :obligation="obligation"
          :user-name="userName"
          :busy="busy"
          @advance="advance"
        />
      </template>
    </PanelBody>

    <SourceDrawer :source="source" :project-id="sub.revisionID" @close="source = null" />
  </div>

  <CLoadingState v-else-if="loading" data-test-id="comply-record-loading" />

  <PanelMissing v-else :back-label="w(`record.back`)" @back="$emit('back')" />
</template>

<script setup>
import { useComplyWords } from '../../composables/useComplyWords'
import { components, useConfirmDelete, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { obligationHue, obligationIcon, STATUS_TONE, submissionFromApi } from '../../config/comply'
import { useConsoleStore } from '../../stores/console'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import SourceDrawer from './SourceDrawer.vue'
import SubmissionDetails from './SubmissionDetails.vue'
import SubmissionProgress from './SubmissionProgress.vue'
import SubmissionReport from './SubmissionReport.vue'

const { CLoadingState, CPill } = components

// One submission, open: the report it holds, row by row with where each came
// from, and its filing — who it goes to, its deadline, its status and trail.
const props = defineProps({
  project: { type: Object, required: true },
  submissionId: { type: String, required: true },
  obligations: { type: Array, required: true },
  systemName: { type: Function, required: true },
  versionName: { type: Function, required: true },
  regime: { type: Object, required: true },
})

const emit = defineEmits(['back', 'changed', 'removed'])

const { w } = useComplyWords()
const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { confirmDelete } = useConfirmDelete()
const rbac = useRBACStore()
const mayGrant = computed(() => rbac.can('system/', 'grant'))

const projectID = computed(() => String(props.project.projectID))
const sub = ref(null)
const loading = ref(true)
const busy = ref('')
const source = ref(null)
const tab = ref('report')

const obligation = computed(
  () => props.obligations.find(o => o.key === sub.value?.obligation) || {},
)

const meta = computed(() => {
  const s = sub.value
  return [
    obligation.value.art,
    s.aiSystemID ? props.systemName(s.aiSystemID) : w(`noSystem`),
    props.versionName(s.revisionID),
    s.scope,
  ]
    .filter(Boolean)
    .join(' · ')
})

const tabs = computed(() => [
  {
    key: 'report',
    label: w(`record.tabs.report`),
    count: `${sub.value.coverage.filled}/${sub.value.coverage.total}`,
    tone: sub.value.coverage.filled === sub.value.coverage.total ? 'green' : 'amber',
  },
  { key: 'submission', label: w(`record.tabs.submission`) },
])

const userName = id => (Number(id) ? store.userById(String(id))?.name || '' : '')

const people = s => [
  s.createdBy,
  s.updatedBy,
  ...s.sections.flatMap(x => x.rows.map(r => r.acceptedBy)),
]

const take = raw => {
  const s = submissionFromApi(raw)
  sub.value = s
  store.ensureUsers(people(s).filter(id => Number(id))).catch(() => {})
  emit('changed', s)
  return s
}

const load = async () => {
  loading.value = true
  try {
    take(
      await $SystemAPI.projectSubmissionRead({
        projectID: projectID.value,
        submissionID: props.submissionId,
      }),
    )
  } catch {
    sub.value = null
  } finally {
    loading.value = false
  }
}

watch(
  () => props.submissionId,
  () => {
    tab.value = 'report'
    load()
  },
  { immediate: true },
)

const act = async (key, call, failKey) => {
  busy.value = key
  try {
    return take(await call({ projectID: projectID.value, submissionID: sub.value.id }))
  } catch (err) {
    $toast?.toastErrorHandler(w(`record.${failKey}`))(err)
  } finally {
    busy.value = ''
  }
}

const regenerate = () =>
  act('regenerate', a => $SystemAPI.projectSubmissionRegenerate(a), 'regenerateFailed')

const advance = () => act('advance', a => $SystemAPI.projectSubmissionAdvance(a), 'advanceFailed')

const answer = ({ section, requirement, written, accept }) =>
  act(
    `answer:${section}:${requirement}`,
    a => $SystemAPI.projectSubmissionAnswer({ ...a, section, requirement, written, accept }),
    'answerFailed',
  )

// The server answers a failed export in JSON; a PDF comes back as itself.
const exportPdf = async () => {
  busy.value = 'export'
  try {
    const res = await $SystemAPI.api().request({
      method: 'get',
      responseType: 'blob',
      url: $SystemAPI.projectSubmissionExportEndpoint({
        projectID: projectID.value,
        submissionID: sub.value.id,
      }),
    })
    const blob = res.data
    if ((blob.type || '').includes('json')) {
      const body = JSON.parse(await blob.text())
      throw new Error(body?.error?.message || w(`record.exportFailed`))
    }
    const named = /filename=([^;]+)/.exec(res.headers?.['content-disposition'] || '')
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = named ? decodeURIComponent(named[1].trim()) : `${sub.value.ref}.pdf`
    a.click()
    URL.revokeObjectURL(url)
  } catch (err) {
    $toast?.toastErrorHandler(w(`record.exportFailed`))(err)
  } finally {
    busy.value = ''
  }
}

const remove = () =>
  confirmDelete({
    header: w(`record.deleteHeader`),
    message: w(`record.deleteConfirm`, { ref: sub.value.ref }),
    onConfirm: async () => {
      try {
        await $SystemAPI.projectSubmissionDelete({
          projectID: projectID.value,
          submissionID: sub.value.id,
        })
        emit('removed', sub.value.id)
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })
</script>
