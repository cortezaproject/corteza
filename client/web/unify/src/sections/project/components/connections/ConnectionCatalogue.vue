<template>
  <ConnectorSetup
    v-if="openEntry"
    :entry="openEntry"
    :project-i-d="projectID"
    :can-edit="canEdit"
    @back="close"
    @refresh="refresh"
  />

  <CLoadingState v-else-if="openId && loading" data-test-id="cs-loading" />

  <PanelMissing
    v-else-if="openId"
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

    <ReadOnlyNotice
      v-if="editable && !loading && !failed && permitted.length && !canEdit"
      data-test-id="cc-read-only"
    >
      {{ $t(`${BASE}.readOnly`) }}
    </ReadOnlyNotice>

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="pending" loading />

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

    <CPanel v-else-if="view === 'list'" flush>
      <DataTable
        :pt="LIST_PT"
        :value="permitted"
        :data-key="connectorID"
        row-hover
        :row-class="e => (opens(e) ? 'cursor-pointer' : '')"
        data-test-id="cc-table"
        @row-click="opens($event.data) && open($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.connector`)">
          <template #body="{ data: e }">
            <CEntityLabel
              lift
              size="sm"
              :hue="e.missing ? 'amber' : 'teal'"
              :icon="e.missing ? 'pi pi-exclamation-triangle' : ''"
              :title="connectorName(e)"
              :subtitle="
                e.missing ? '' : connectorProvider(e, tag => connectorTagLabel(t, te, tag))
              "
              :data-test-id="`cc-row-${connectorID(e)}`"
            >
              <template v-if="!e.missing" #icon>
                <ConnectorLogo :icon="e.connection?.meta?.icon" :name="connectorName(e)" />
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.connections`)">
          <template #body="{ data: e }">
            <CPill v-if="e.missing" tone="attention">{{ $t(`${BASE}.missingTag`) }}</CPill>
            <span v-else class="flex flex-wrap gap-1.5">
              <CPill
                variant="outline"
                :tone="e.configured ? 'teal' : 'plain'"
                :data-test-id="`cc-row-configured-${connectorID(e)}`"
              >
                {{ $t(`${BASE}.configured`, { count: e.configured }, e.configured) }}
              </CPill>
              <CPill
                v-if="e.connection?.updateAvailable"
                tone="attention"
                :data-test-id="`cc-row-update-${connectorID(e)}`"
              >
                {{ $t(`${BASE}.updateTag`) }}
              </CPill>
            </span>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.tags`)">
          <template #body="{ data: e }">
            <div class="flex flex-wrap gap-1.5">
              <CTypeChip
                v-for="tag in e.missing ? [] : connectorTags(e)"
                :key="tag"
                :label="connectorTagLabel(t, te, tag)"
              />
            </div>
          </template>
        </Column>
        <Column class="w-0 whitespace-nowrap">
          <template #body="{ data: e }">
            <Button
              v-if="opens(e)"
              :label="actionLabel(e)"
              :icon="canEdit && !e.missing && !e.configured ? 'pi pi-cog' : 'pi pi-arrow-right'"
              size="small"
              :outlined="!!e.configured || !canEdit || e.missing"
              :data-test-id="`cc-row-open-${connectorID(e)}`"
              @click.stop="open(e)"
            />
          </template>
        </Column>
      </DataTable>
    </CPanel>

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
        <template #aside>
          <CPill
            v-if="e.missing"
            tone="attention"
            :data-test-id="`cc-card-missing-${connectorID(e)}`"
          >
            {{ $t(`${BASE}.missingTag`) }}
          </CPill>
          <CPill
            v-else-if="e.connection?.updateAvailable"
            tone="attention"
            :data-test-id="`cc-card-update-${connectorID(e)}`"
          >
            {{ $t(`${BASE}.updateTag`) }}
          </CPill>
          <CPill v-else tone="positive" :data-test-id="`cc-card-available-${connectorID(e)}`">
            {{ $t(`${BASE}.availableTag`) }}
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
          <ConnectorUpdateNotice v-if="!e.missing && e.connection?.updateAvailable" :entry="e" />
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
        <template v-if="opens(e)" #buttons>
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
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, useHeldLoading } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ConnectorLogo from '../../../admin/views/system/Connection/ConnectorLogo.vue'
import { connectorTagLabel } from '../../../admin/views/system/Connection/tags'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import {
  connectorID,
  connectorName,
  connectorProvider,
  connectorTags,
  permittedConnectors,
} from '../../config/connections'
import PanelMissing from '../shared/PanelMissing.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import ConnectorSetup from './ConnectorSetup.vue'
import ConnectorUpdateNotice from './ConnectorUpdateNotice.vue'

// Build › Connections: the connectors Setup › Connections permits, as cards or
// rows with how many configured connections this version has of each. A card's
// button or a row opens its connector in the pane (`?panel=<connectorID>`), where this
// project's connections of it are set up, signed in, checked and deleted. A
// permitted connector an administrator uninstalled shows as a warning and
// cannot be set up. One whose library has a newer version says so, and who
// updates it. Changing anything takes a draft and Edit on Build ›
// Connections.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.connections.catalogue'

const {
  CCard,
  CCardGrid,
  CEmptyState,
  CEntityLabel,
  CLoadingState,
  CMarkdownLine,
  CPanel,
  CPill,
  CTypeChip,
} = components
const { t, te } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const list = ref([])
const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)

const projectID = computed(() => String(props.project.projectID))
const mayEdit = useAreaCapability(() => props.project, 'build.connections', 'edit')
const canEdit = computed(() => props.editable && mayEdit.value)

const permitted = computed(() => permittedConnectors(list.value))

const setupLink = computed(() => ({
  name: 'project.stage',
  params: { projectId: projectID.value, stage: 'setup', section: 'connections' },
}))

// Whether a connector can be opened: one with connections to show, or one the
// viewer may set up.
const opens = e => !!e.configured || (!e.missing && canEdit.value)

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

const { openId, open: openPanel, close } = useOpenPanel()
const openEntry = computed(() =>
  openId.value ? permitted.value.find(e => connectorID(e) === openId.value) || null : null,
)

const open = e => openPanel(connectorID(e))

onMounted(load)
</script>
