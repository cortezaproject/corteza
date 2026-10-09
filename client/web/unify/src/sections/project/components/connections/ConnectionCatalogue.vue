<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="cc-register">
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
      class="flex items-start gap-2 text-sm text-muted-color whitespace-normal break-words"
      data-test-id="cc-read-only"
    >
      <i class="pi pi-lock mt-0.5" />
      <span>{{ $t(`${BASE}.readOnly`) }}</span>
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
          <CPill tone="amber" :data-test-id="`cc-card-missing-${connectorID(e)}`">
            {{ $t(`${BASE}.missingTag`) }}
          </CPill>
        </template>
        <span data-test-id="cc-card-description">
          {{
            e.missing
              ? $t(`${BASE}.missing`)
              : e.connection?.meta?.description || $t(`${BASE}.noDescription`)
          }}
        </span>
        <template #chips>
          <CPill
            variant="outline"
            :tone="e.configured ? 'teal' : 'plain'"
            :data-test-id="`cc-card-configured-${connectorID(e)}`"
          >
            {{ $t(`${BASE}.configured`, { count: e.configured }, e.configured) }}
          </CPill>
          <CPill
            v-for="tag in e.missing ? [] : connectorTags(e)"
            :key="tag"
            variant="outline"
            tone="plain"
          >
            {{ connectorTagLabel(t, te, tag) }}
          </CPill>
        </template>
        <template v-if="e.configured || (!e.missing && canEdit)" #buttons>
          <Button
            :label="actionLabel(e)"
            :icon="
              canEdit && !e.missing ? (e.configured ? 'pi pi-plus' : 'pi pi-cog') : 'pi pi-eye'
            "
            size="small"
            :outlined="!!e.configured || !canEdit || e.missing"
            :data-test-id="`cc-card-open-${connectorID(e)}`"
            @click="open(e)"
          />
        </template>
      </CCard>
    </CCardGrid>

    <Dialog
      v-model:visible="dialogOpen"
      modal
      :header="$t(`${BASE}.dialog.title`, { name: active ? connectorName(active) : '' })"
      :style="{ width: '60rem' }"
      :breakpoints="{ '1199px': '75vw', '575px': '95vw' }"
      data-test-id="cc-dialog"
      @after-hide="active = null"
    >
      <div v-if="active" class="flex flex-col gap-3">
        <p class="text-sm text-muted-color whitespace-normal break-words">
          {{ $t(`${BASE}.dialog.lead`) }}
        </p>
        <div class="h-[26rem] min-h-0">
          <ConfiguredConnectionsPanel
            :connection="active.connection"
            :projectID="projectID"
            :read-only="!canEdit"
            :can-create="!active.missing"
            @changed="refresh"
          />
        </div>
      </div>
      <template #footer>
        <Button
          :label="$t(`${BASE}.dialog.close`)"
          severity="secondary"
          text
          data-test-id="cc-dialog-close"
          @click="dialogOpen = false"
        />
      </template>
    </Dialog>
  </div>
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH } from '../../config/projects'
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ConfiguredConnectionsPanel from '../../../admin/views/system/Connection/ConfiguredConnectionsPanel.vue'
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
import SectionLead from '../shared/SectionLead.vue'

// Build › Connections: the connectors Setup › Connections permits, as cards
// with how many configured connections this version has of each. A card
// opens its connector's connections of this project: set up, authorised,
// checked, enabled and deleted there. A permitted connector an administrator
// uninstalled shows as a warning and cannot be set up. Changing anything
// takes a draft and Edit on Build › Connections.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.connections.catalogue'

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t, te } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const list = ref([])
const loading = ref(true)
const failed = ref(false)
const active = ref(null)
const dialogOpen = ref(false)

const projectID = computed(() => String(props.project.projectID))
const mayEdit = useAreaCapability(() => props.project, 'build.connections', 'edit')
const canEdit = computed(() => props.editable && mayEdit.value)

const permitted = computed(() => permittedConnectors(list.value))

const setupLink = computed(() => ({
  name: 'project.stage',
  params: { projectId: projectID.value, stage: 'setup', section: 'connections' },
}))

const actionLabel = e => {
  if (!canEdit.value || e.missing) return t(`${BASE}.view`)
  return e.configured ? t(`${BASE}.add`) : t(`${BASE}.setUp`)
}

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

// Reads the counts again after a change in the dialog.
const refresh = () => fetchList().catch(() => {})

const open = e => {
  active.value = e
  dialogOpen.value = true
}

onMounted(load)
</script>
