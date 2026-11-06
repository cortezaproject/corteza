<template>
  <Teleport to="#topbar-title" defer>
    <span class="flex items-center gap-3 min-w-0" data-test-id="topbar-compliance">
      <span class="text-lg font-semibold leading-tight text-color whitespace-nowrap">
        {{ $t(`${C}.title`) }}
      </span>
    </span>
  </Teleport>

  <div class="h-full flex flex-col bg-emphasis" data-test-id="compliance-shell">
    <!-- The project: in the top bar, or below md a row under it -->
    <Teleport to="#topbar-title" defer :disabled="narrow">
      <span
        class="flex items-center gap-2 leading-normal"
        :class="narrow ? 'px-2 pt-2' : 'ml-5'"
        data-title-exclude
        data-test-id="desk-scope"
      >
        <DeskProjectPicker
          :model-value="projectFilter"
          :open-target="openTarget"
          :narrow="narrow"
          @update:model-value="setProject"
        />
      </span>
    </Teleport>

    <div class="flex-1 min-h-0 flex flex-col lg:flex-row lg:gap-4 p-2 lg:p-4">
      <SectionNav :stage="stage" :current="sectionKey" :counts="counts" @select="goSection">
        <template #lead>
          <DeskModeToggle mode="compliance" />
        </template>
      </SectionNav>

      <div class="flex-1 min-w-0 min-h-0 flex flex-col gap-3 lg:gap-4" data-test-id="section-pane">
        <PaneHeader
          v-if="section"
          class="shrink-0 rounded-t-none lg:rounded-t-xl overflow-hidden"
          :icon="section.icon"
          :tint="section.hue"
          :title="paneTitle"
          :lead="paneLead"
        >
          <template v-if="comply" #actions>
            <Button
              as="router-link"
              :to="comply"
              :label="$t(`${C}.openInComply`)"
              icon="pi pi-arrow-up-right"
              icon-pos="right"
              severity="secondary"
              outlined
              size="small"
              data-test-id="compliance-open-comply"
            />
          </template>
        </PaneHeader>

        <div class="flex-1 min-h-0 overflow-auto [--c-card-gap:16px]" data-test-id="pane-body">
          <SectionPlaceholder
            v-if="!projectFilter"
            icon="pi pi-folder-open"
            tint="blue"
            :title="$t(`${C}.pick.title`)"
            :text="$t(`${C}.pick.text`)"
            data-test-id="compliance-pick"
          />
          <CNotice v-else-if="failed" tone="error" data-test-id="compliance-failed">
            {{ $t(`${C}.failed`) }}
          </CNotice>
          <CEmptyState v-else-if="pending" data-test-id="compliance-pending">
            {{ $t(`${C}.pending`) }}
          </CEmptyState>
          <SectionPlaceholder
            v-else-if="!regimes.length"
            icon="pi pi-lock"
            tint="slate"
            :title="$t(`${C}.noRegimes.title`)"
            :text="$t(`${C}.noRegimes.text`)"
            data-test-id="compliance-no-regimes"
          />
          <ComplianceOverview
            v-else-if="sectionKey === 'overview'"
            :regimes="regimes"
            :records="records"
            :version-name="versionName"
            @open="openRecord"
            @open-section="goSection"
          />
          <ComplianceRows
            v-else-if="section"
            :rows="rows"
            coverage
            :regime-shown="!regimeShown"
            :empty-text="emptyText"
            :version-name="versionName"
            :test-id="`compliance-list-${sectionKey}`"
            @open="openRecord"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { components } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import DeskModeToggle from '../components/DeskModeToggle.vue'
import DeskProjectPicker from '../components/DeskProjectPicker.vue'
import PaneHeader from '../../project/components/PaneHeader.vue'
import SectionNav from '../../project/components/SectionNav.vue'
import SectionPlaceholder from '../../project/components/SectionPlaceholder.vue'
import ComplianceOverview from '../../project/components/compliance/ComplianceOverview.vue'
import ComplianceRows from '../../project/components/compliance/ComplianceRows.vue'
import { useComplianceRecords } from '../../project/composables/useComplianceRecords'
import {
  COMPLIANCE,
  complianceSection,
  deadlinesOf,
  gapsOf,
  rememberDeskMode,
  todoCount,
} from '../../project/config/compliance'
import { liveVersion, useConsoleStore, workingVersion } from '../../project/stores/console'

const { CEmptyState, CNotice } = components

// The Service Desk's Compliance mode: what one project owes its regulators,
// read from its Comply records under every regime the viewer reads. With no
// project picked it asks for one. A record opens in Comply.
const C = 'project.console.compliance'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const store = useConsoleStore()

const projectFilter = computed(() => String(route.query.project || ''))
const sectionKey = computed(() => String(route.params.section || ''))
const section = computed(() => complianceSection(sectionKey.value))

const { regimes, records, pending, failed, versionName, versionOf } =
  useComplianceRecords(projectFilter)

onMounted(() => {
  rememberDeskMode('compliance')
  if (!store.loaded) store.load().catch(() => {})
})

const setProject = project =>
  router.push({
    name: 'desk.compliance',
    params: route.params,
    query: project ? { project } : {},
  })

const goSection = key =>
  router.push({ name: 'desk.compliance', params: { section: key }, query: route.query })

// No section, or an unknown one: the overview.
watch(
  section,
  s => {
    if (!s)
      router.replace({
        name: 'desk.compliance',
        params: { section: 'overview' },
        query: route.query,
      })
  },
  { immediate: true },
)

// The menu: once a project's records are in, only the regimes the viewer
// reads.
const loaded = computed(() => !!projectFilter.value && !pending.value && !failed.value)
const stage = computed(() =>
  loaded.value
    ? {
        ...COMPLIANCE,
        sections: COMPLIANCE.sections.filter(
          s => !s.regime || regimes.value.some(r => r.key === s.key),
        ),
      }
    : COMPLIANCE,
)

const deadlines = computed(() => deadlinesOf(records.value))
const gaps = computed(() => gapsOf(records.value))

const counts = computed(() =>
  loaded.value
    ? {
        ...Object.fromEntries(regimes.value.map(r => [r.key, r.subs.length])),
        deadlines: deadlines.value.length,
        gaps: gaps.value.length,
      }
    : {},
)

const regimeShown = computed(() =>
  section.value?.regime ? regimes.value.find(r => r.key === sectionKey.value) || null : null,
)

const rows = computed(() => {
  if (sectionKey.value === 'deadlines') return deadlines.value
  if (sectionKey.value === 'gaps') return gaps.value
  return records.value.filter(s => s.regime.key === sectionKey.value)
})

const projectName = computed(() => {
  const p = store.heads.find(h => store.rootOf(h) === projectFilter.value)
  return p ? p.name || p.handle || '' : ''
})

const paneTitle = computed(() =>
  t(section.value?.paneKey || section.value?.labelKey || `${C}.title`),
)

const paneLead = computed(() => {
  const key = sectionKey.value
  if (key === 'overview')
    return projectName.value
      ? t(`${C}.leads.overview`, { project: projectName.value })
      : t(`${C}.leads.overviewNone`)
  if (!loaded.value) return ''
  if (key === 'deadlines') {
    const late = deadlines.value.filter(s => s.status === 'overdue').length
    return late ? t(`${C}.leads.deadlinesLate`, { count: late }, late) : t(`${C}.leads.deadlines`)
  }
  if (key === 'gaps') return t(`${C}.leads.gaps`)
  const subs = regimeShown.value?.subs || []
  return t(`${C}.leads.regime`, { count: subs.length, todo: todoCount(subs) }, subs.length)
})

const emptyText = computed(() => {
  const key = sectionKey.value
  if (key === 'deadlines') return t(`${C}.empty.deadlines`)
  if (key === 'gaps') return t(`${C}.empty.gaps`)
  return t(`${C}.empty.regime`, { name: paneTitle.value })
})

const versions = computed(() =>
  projectFilter.value ? store.versionsFor({ projectID: projectFilter.value }) : [],
)
const headVersion = computed(() => liveVersion(versions.value) || workingVersion(versions.value))

// The regime in view, opened in the project's Comply.
const comply = computed(() =>
  regimeShown.value && headVersion.value
    ? {
        name: 'project.stage',
        params: { projectId: headVersion.value.id, stage: 'comply', section: sectionKey.value },
      }
    : null,
)

// The picked project, opened on its Comply.
const openTarget = computed(() =>
  projectName.value && headVersion.value
    ? {
        to: { name: 'project.stage', params: { projectId: headVersion.value.id, stage: 'comply' } },
        title: t(`${C}.openProject`, { name: projectName.value }),
      }
    : null,
)

const openRecord = s => {
  const v = versionOf(s)
  if (!v) return
  router.push({
    name: 'project.stage',
    params: { projectId: v.id, stage: 'comply', section: s.regime.key },
    query: { panel: s.id },
  })
}

const NARROW = '(max-width: 767.98px)'
const narrow = ref(false)
let narrowQuery = null
const onNarrow = e => (narrow.value = e.matches)
onMounted(() => {
  narrowQuery = window.matchMedia?.(NARROW) || null
  narrow.value = !!narrowQuery?.matches
  narrowQuery?.addEventListener('change', onNarrow)
})
onBeforeUnmount(() => narrowQuery?.removeEventListener('change', onNarrow))
</script>
