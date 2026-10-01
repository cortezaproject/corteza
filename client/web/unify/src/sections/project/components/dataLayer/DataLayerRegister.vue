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

    <div v-if="editable && modules.length" class="flex gap-2" data-test-id="dl-toolbar">
      <Button
        :label="$t('project.console.dataLayer.new')"
        icon="pi pi-plus"
        size="small"
        :loading="creating"
        data-test-id="dl-new"
        @click="createModule"
      />
    </div>

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="n in 3" :key="n" class="h-44 rounded-xl bg-emphasis animate-pulse" />
    </div>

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
                <div class="text-sm font-semibold text-color truncate">{{ m.name }}</div>
                <div class="text-xs text-muted-color truncate">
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
            <InfoPill :tone="relationCount(m) ? 'blue' : 'plain'">{{ relationsOf(m) }}</InfoPill>
          </template>
        </Column>
      </DataTable>
    </div>

    <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3" data-test-id="dl-grid">
      <button
        v-for="m in modules"
        :key="m.moduleID"
        type="button"
        class="text-left bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 transition-shadow hover:shadow-md"
        :data-test-id="`dl-card-${m.moduleID}`"
        @click="open(m.moduleID)"
      >
        <div class="flex items-start gap-3">
          <span class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg" :class="tile">
            <i class="pi pi-database" />
          </span>
          <div class="flex-1 min-w-0">
            <div
              class="text-base font-semibold leading-tight text-color truncate"
              data-test-id="dl-card-name"
            >
              {{ m.name }}
            </div>
            <div class="text-xs text-muted-color mt-0.5">
              {{ $t('project.console.dataLayer.module') }}
            </div>
          </div>
          <StatusPill data-test-id="dl-card-count">{{ fieldCountOf(m) }}</StatusPill>
        </div>
        <p
          class="flex-1 text-sm text-muted-color leading-relaxed line-clamp-2"
          data-test-id="dl-card-excerpt"
        >
          {{ fieldExcerpt(m) || $t('project.console.dataLayer.noFields') }}
        </p>
        <div class="flex items-center gap-2 flex-wrap">
          <InfoPill data-test-id="dl-card-kinds">{{ kindsOf(m) }}</InfoPill>
          <InfoPill :tone="relationCount(m) ? 'blue' : 'plain'" data-test-id="dl-card-relations">
            {{ relationsOf(m) }}
          </InfoPill>
        </div>
        <div class="flex items-center gap-2 pt-3 border-t border-surface text-xs text-muted-color">
          <span class="flex-1 min-w-0 truncate" data-test-id="dl-card-footer">
            {{
              $t(
                'project.console.dataLayer.relationsTo',
                { count: relationCount(m) },
                relationCount(m),
              )
            }}
          </span>
          <i class="pi pi-chevron-right text-xs" />
        </div>
      </button>
    </div>
  </div>

  <ModuleRecord
    v-else-if="openModule"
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
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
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
import { hue } from '../../config/palette'
import InfoPill from '../shared/InfoPill.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import ModuleRecord from './ModuleRecord.vue'

// Build › Data Layer: the modules of the shown version's namespace as cards
// or a list, each with its field count, field kinds and relations. One
// opens as a record of its fields. On the draft, New module adds "Module N"
// with a single text field and keeps the list in view.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const { CEmptyState } = components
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
