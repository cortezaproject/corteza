<template>
  <ConnectorSetup
    v-if="openEntry"
    :entry="openEntry"
    :project-i-d="projectID"
    :can-edit="canEdit"
    @back="close"
    @refresh="refresh"
  />

  <CLoadingState v-else-if="openID && loading" data-test-id="cs-loading" />

  <PanelMissing
    v-else-if="openID"
    :back-label="$t('project.console.connections.setup.back')"
    back-test-id="cs-back"
    @back="close"
  />

  <div v-else class="flex flex-col gap-3 lg:gap-4" data-test-id="cc-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="cc-counts"
      >
        {{ $t(`${BASE}.count`, { count: permitted.length }, permitted.length) }}
      </span>
    </SectionLead>

    <p
      v-if="!loading && !failed && permitted.length && !canEdit"
      class="flex items-start gap-2 text-description"
      data-test-id="cc-read-only"
    >
      <i class="pi pi-lock mt-0.5" />
      <span>
        {{ $t(`${BASE}.${project.status === 'draft' ? 'readOnly' : 'readOnlyPublished'}`) }}
      </span>
    </p>

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="cc-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!permitted.length" data-test-id="cc-empty">
      <div class="flex flex-col items-center gap-3 max-w-xl mx-auto">
        <span class="font-semibold text-color whitespace-normal break-words">
          {{ $t(`${BASE}.empty.title`) }}
        </span>
        <span class="whitespace-normal break-words">{{ $t(`${BASE}.empty.body`) }}</span>
        <RouterLink :to="setupLink" class="text-primary font-medium" data-test-id="cc-empty-link">
          {{ $t(`${BASE}.empty.link`) }}
        </RouterLink>
      </div>
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="cc-grid"
    >
      <CCard
        v-for="e in permitted"
        :key="connectorID(e)"
        :hue="e.missing ? 'amber' : 'teal'"
        :icon="e.missing ? 'pi pi-exclamation-triangle' : ''"
        :data-test-id="`cc-card-${connectorID(e)}`"
      >
        <template v-if="!e.missing" #icon>
          <ConnectorLogo :icon="e.connection?.meta?.icon" :name="connectorName(e)" />
        </template>
        <template #title>
          <span data-test-id="cc-card-name">{{ connectorName(e) }}</span>
        </template>
        <template v-if="!e.missing" #subtitle>
          <span :data-test-id="`cc-card-provider-${connectorID(e)}`">
            {{ connectorProvider(e, tag => connectorTagLabel(t, te, tag)) }}
          </span>
        </template>
        <template v-if="e.missing" #aside>
          <CPill tone="attention" :data-test-id="`cc-card-missing-${connectorID(e)}`">
            {{ $t(`${BASE}.missingTag`) }}
          </CPill>
        </template>
        <span class="flex flex-col gap-3">
          <span data-test-id="cc-card-description">
            <template v-if="e.missing">{{ $t(`${BASE}.missing`) }}</template>
            <CMarkdownLine
              v-else-if="e.connection?.meta?.description"
              :source="e.connection.meta.description"
            />
            <template v-else>{{ $t(`${BASE}.noDescription`) }}</template>
          </span>
          <span class="flex items-center gap-2 flex-wrap">
            <CPill
              variant="outline"
              :tone="e.configured ? 'teal' : 'plain'"
              :data-test-id="`cc-card-configured-${connectorID(e)}`"
            >
              {{ $t(`${BASE}.configured`, { count: e.configured }, e.configured) }}
            </CPill>
            <CTypeChip
              v-for="tag in e.missing ? [] : connectorTags(e)"
              :key="tag"
              :label="connectorTagLabel(t, te, tag)"
            />
          </span>
        </span>
        <template v-if="e.configured || (!e.missing && canEdit)" #buttons>
          <Button
            :label="actionLabel(e)"
            :icon="canEdit && !e.missing && !e.configured ? 'pi pi-cog' : 'pi pi-arrow-right'"
            size="small"
            :outlined="!!e.configured || !canEdit || e.missing"
            :data-test-id="`cc-card-open-${connectorID(e)}`"
            @click="open(e)"
          />
        </template>
      </CCard>
    </CCardGrid>
  </div>
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH } from '../../config/projects'
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import ConnectorLogo from '../../../admin/views/system/Connection/ConnectorLogo.vue'
import { connectorTagLabel } from '../../../admin/views/system/Connection/tags'
import { useAreaCapability } from '../../composables/useAreaCapability'
import {
  connectorID,
  connectorName,
  connectorProvider,
  connectorTags,
  permittedConnectors,
} from '../../config/connections'
import PanelMissing from '../shared/PanelMissing.vue'
import SectionLead from '../shared/SectionLead.vue'
import ConnectorSetup from './ConnectorSetup.vue'

// Build › Connections: the connectors Setup › Connections permits, as cards
// with how many configured connections this version has of each. A card
// opens its connector in the pane (`?panel=<connectorID>`), where this
// project's connections of it are set up, signed in, checked and deleted. A
// permitted connector an administrator uninstalled shows as a warning and
// cannot be set up. Changing anything takes a draft and Edit on Build ›
// Connections.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.connections.catalogue'

const { CCard, CCardGrid, CEmptyState, CMarkdownLine, CPill, CTypeChip, CLoadingState } = components
const { t, te } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const list = ref([])
const loading = ref(true)
const failed = ref(false)
const route = useRoute()
const router = useRouter()

const projectID = computed(() => String(props.project.projectID))
const mayEdit = useAreaCapability(() => props.project, 'build.connections', 'edit')
const canEdit = computed(() => props.editable && mayEdit.value)

const permitted = computed(() => permittedConnectors(list.value))

const setupLink = computed(() => ({
  name: 'project.stage',
  params: { projectId: projectID.value, stage: 'setup', section: 'connections' },
}))

const actionLabel = e =>
  canEdit.value && !e.missing && !e.configured ? t(`${BASE}.setUp`) : t(`${BASE}.view`)

const fetchList = async () => {
  const { set = [] } = await $SystemAPI.projectListConnections({ projectID: projectID.value })
  list.value = set || []
}

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await fetchList()
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

// Reads the counts again after a change to an open connector.
const refresh = () => fetchList().catch(() => {})

const openID = computed(() => String(route.query.panel || ''))
const openEntry = computed(() =>
  openID.value ? permitted.value.find(e => connectorID(e) === openID.value) || null : null,
)

const withRecord = id => {
  const { panel: _p, ...query } = route.query
  return id ? { ...query, panel: id } : query
}

const open = e => router.push({ query: withRecord(connectorID(e)) })
const close = () => router.push({ query: withRecord(null) })

onMounted(load)
</script>
