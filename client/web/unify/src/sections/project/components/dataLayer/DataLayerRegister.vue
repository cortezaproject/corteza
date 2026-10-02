<template>
  <div v-if="!hasNamespace" class="p-5">
    <CEmptyState data-test-id="dl-no-namespace">
      {{ $t('project.console.dataLayer.noNamespace') }}
    </CEmptyState>
  </div>

  <div v-else-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="dl-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="dl-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <div
      v-if="editable && !loading && !failed && (modules.length || copilotOffered)"
      class="flex items-center gap-2"
      data-test-id="dl-toolbar"
    >
      <Button
        v-if="modules.length"
        :label="$t('project.console.dataLayer.new')"
        icon="pi pi-plus"
        size="small"
        :loading="creating"
        data-test-id="dl-new"
        @click="createModule"
      />
      <span class="contents" data-test-id="dl-copilot">
        <CopilotLauncher :flow="FLOW" :project="project" :editable="editable" />
      </span>
    </div>

    <CopilotBanner :flow="FLOW" :project="project" />

    <CCardGrid v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="dl-failed">
      {{ $t('project.console.dataLayer.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="!modules.length" data-test-id="dl-empty">
      <div class="flex flex-col items-center gap-3">
        <span>{{ $t('project.console.dataLayer.empty') }}</span>
        <Button
          v-if="editable"
          :label="$t('project.console.dataLayer.new')"
          icon="pi pi-plus"
          size="small"
          :loading="creating"
          data-test-id="dl-new"
          @click="createModule"
        />
      </div>
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :value="modules"
        data-key="moduleID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="dl-table"
        @row-click="open($event.data.moduleID)"
      >
        <Column :header="$t('project.console.dataLayer.columns.module')">
          <template #body="{ data: m }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`dl-row-${m.moduleID}`">
              <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="tile">
                <i class="pi pi-database" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ m.name }}
                </div>
                <div class="text-xs text-muted-color whitespace-normal break-words">
                  {{ fieldExcerpt(m) || $t('project.console.dataLayer.noFieldsShort') }}
                </div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.dataLayer.columns.fields')">
          <template #body="{ data: m }">
            <span class="text-sm text-color whitespace-nowrap">{{ fieldCountOf(m) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.dataLayer.columns.kinds')">
          <template #body="{ data: m }">
            <span class="text-sm text-color whitespace-nowrap">{{ kindsOf(m) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.dataLayer.columns.relations')">
          <template #body="{ data: m }">
            <CPill variant="outline" :tone="relationCount(m) ? 'blue' : 'plain'">
              {{ relationsOf(m) }}
            </CPill>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid v-else data-test-id="dl-grid">
      <CCard
        v-for="m in modules"
        :key="m.moduleID"
        icon="pi pi-database"
        hue="indigo"
        :subtitle="$t('project.console.dataLayer.module')"
        clickable
        :data-test-id="`dl-card-${m.moduleID}`"
        @click="open(m.moduleID)"
      >
        <template #title>
          <span data-test-id="dl-card-name">{{ m.name }}</span>
        </template>
        <template #aside>
          <StatusPill data-test-id="dl-card-count">{{ fieldCountOf(m) }}</StatusPill>
        </template>
        <span data-test-id="dl-card-excerpt">
          {{ fieldExcerpt(m) || $t('project.console.dataLayer.noFields') }}
        </span>
        <template #chips>
          <CPill variant="outline" data-test-id="dl-card-kinds">{{ kindsOf(m) }}</CPill>
          <CPill
            variant="outline"
            :tone="relationCount(m) ? 'blue' : 'plain'"
            data-test-id="dl-card-relations"
          >
            {{ relationsOf(m) }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="dl-card-footer">
            {{
              $t(
                'project.console.dataLayer.relationsTo',
                { count: relationCount(m) },
                relationCount(m),
              )
            }}
          </span>
        </template>
      </CCard>
    </CCardGrid>
  </div>

  <ModuleRecord
    v-else-if="openModule"
    :key="`${openModule.moduleID}-${generation}`"
    :module="openModule"
    :modules="modules"
    :project="project"
    :editable="editable"
    @saved="replaceModule"
    @back="close"
  />

  <div v-else-if="!loading" class="p-5">
    <CEmptyState data-test-id="record-missing">
      {{ $t('project.console.record.notFound') }}
    </CEmptyState>
  </div>
</template>

<script setup>
import { compose, NoID } from '@planetcrust/human-js'
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenRecord } from '../../composables/useOpenRecord'
import {
  fieldExcerpt,
  kindCount,
  newModulePayload,
  nextModuleNumber,
  relationCount,
  sortModules,
  userFields,
} from '../../config/dataLayer'
import CopilotBanner from '../../copilot/CopilotBanner.vue'
import CopilotLauncher from '../../copilot/CopilotLauncher.vue'
import { flowByKey } from '../../copilot/flows'
import { useCopilotStore } from '../../stores/copilot'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import ModuleRecord from './ModuleRecord.vue'

// Build › Data Layer: the modules of the shown version's namespace as cards
// or a list, each with its field count, field kinds and relations. One
// opens as a record of its fields. On the draft, New module adds "Module N"
// with a single text field and keeps the list in view, and the co-pilot
// (flow 3.1) builds several modules at once; the list is read again after
// each co-pilot apply.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const FLOW = '3.1'

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t } = useI18n()
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)
const { openId, open, close } = useOpenRecord()

const tile = hue('indigo').solid

const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => !!namespaceID.value && namespaceID.value !== NoID)

const modules = ref([])
const loading = ref(true)
const failed = ref(false)
const creating = ref(false)

const openModule = computed(() => modules.value.find(m => m.moduleID === openId.value) || null)

const fieldCountOf = m => {
  const n = userFields(m).length
  return t('project.console.dataLayer.fieldCount', { count: n }, n)
}
const kindsOf = m => t('project.console.dataLayer.kindCount', { count: kindCount(m) }, kindCount(m))
const relationsOf = m =>
  t('project.console.dataLayer.relations', { count: relationCount(m) }, relationCount(m))

const countsLabel = computed(() => {
  const n = modules.value.length
  const fields = modules.value.reduce((sum, m) => sum + userFields(m).length, 0)
  return [
    t('project.console.dataLayer.moduleCount', { count: n }, n),
    t('project.console.dataLayer.fieldCount', { count: fields }, fields),
  ].join(' · ')
})

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const { set = [] } = await $ComposeAPI.moduleList({
      namespaceID: namespaceID.value,
      limit: 1000,
    })
    modules.value = sortModules((set || []).map(raw => new compose.Module(raw)))
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t('project.console.dataLayer.loadFailed'))(err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (hasNamespace.value) load()
  else loading.value = false
})

const copilot = useCopilotStore()

const copilotOffered = computed(
  () => !!flowByKey(FLOW)?.available({ project: props.project, editable: props.editable }),
)

// Bumped once the list is read again after a co-pilot apply, so an open
// module shows what the co-pilot saved.
const generation = ref(0)

watch(
  () => copilot.applying,
  async (now, was) => {
    if (!was || now || !hasNamespace.value) return
    await load()
    generation.value++
  },
)

const replaceModule = saved => {
  const at = modules.value.findIndex(m => m.moduleID === saved.moduleID)
  if (at < 0) modules.value.push(saved)
  else modules.value.splice(at, 1, saved)
}

const createModule = async () => {
  if (creating.value) return
  creating.value = true
  try {
    const nameOf = n => t('project.console.dataLayer.newModuleName', { n })
    const name = nameOf(nextModuleNumber(modules.value, nameOf))
    const payload = newModulePayload({
      namespaceID: namespaceID.value,
      name,
      fieldLabel: t('project.console.dataLayer.firstField'),
      modules: modules.value,
    })
    replaceModule(new compose.Module(await $ComposeAPI.moduleCreate(payload)))
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.dataLayer.createFailed'))(err)
  } finally {
    creating.value = false
  }
}
</script>
