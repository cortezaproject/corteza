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

    <RegisterToolbar
      v-if="!loading && !failed"
      v-model:query="query"
      :search-placeholder="$t('project.console.dataLayer.search')"
      :shown="$t('project.console.register.shown', { shown: shown.length, total: modules.length })"
      test-id="dl"
    >
      <template v-if="editable" #actions>
        <Button
          :label="$t('project.console.dataLayer.new')"
          icon="pi pi-plus"
          size="small"
          :loading="creating"
          data-test-id="dl-new"
          @click="createModule"
        />
        <span class="contents" data-test-id="dl-companion">
          <CompanionLauncher
            :flow="FLOW"
            :project="project"
            :editable="editable"
            :intro="!modules.length"
          />
        </span>
      </template>
    </RegisterToolbar>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CCardGrid :card-width="CARD_WIDTH" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="dl-failed">
      {{ $t('project.console.dataLayer.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="!shown.length" data-test-id="dl-empty">
      {{
        modules.length ? $t('project.console.register.none') : $t('project.console.dataLayer.empty')
      }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :value="shown"
        data-key="moduleID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="dl-table"
        @row-click="open($event.data.moduleID)"
      >
        <Column :header="$t('project.console.dataLayer.columns.module')">
          <template #body="{ data: m }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`dl-row-${m.moduleID}`">
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="hue(identityOf(m).hue).solid"
              >
                <i :class="identityOf(m).icon" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ m.name }}
                </div>
                <div class="text-xs text-muted-color whitespace-normal break-words">
                  {{ fieldExcerpt(m, Infinity) || $t('project.console.dataLayer.noFieldsShort') }}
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
        <Column :header="$t('project.console.dataLayer.columns.records')">
          <template #body="{ data: m }">
            <span class="text-sm text-color whitespace-nowrap" data-test-id="dl-row-records">
              {{ recordsOf(m) }}
            </span>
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

    <CCardGrid :card-width="CARD_WIDTH" v-else data-test-id="dl-grid">
      <CCard
        v-for="m in shown"
        :key="m.moduleID"
        :icon="identityOf(m).icon"
        :hue="identityOf(m).hue"
        :subtitle="m.handle || $t('project.console.dataLayer.module')"
        clickable
        :data-test-id="`dl-card-${m.moduleID}`"
        @click="open(m.moduleID)"
      >
        <template #title>
          <span data-test-id="dl-card-name">{{ m.name }}</span>
        </template>
        <div class="h-full flex flex-col gap-3">
          <p
            v-if="m.meta?.description"
            class="text-sm text-muted-color whitespace-normal break-words"
            data-test-id="dl-card-description"
          >
            {{ m.meta.description }}
          </p>
          <div
            v-if="userFields(m).length"
            class="mt-auto flex flex-wrap gap-1.5"
            data-test-id="dl-card-fields"
          >
            <span
              v-for="f in userFields(m).slice(0, CARD_FIELDS)"
              :key="f.name"
              class="inline-flex items-center gap-1 rounded-md border border-surface px-1.5 py-0.5 text-xs text-color whitespace-normal break-words"
              :title="kindLabelKey(f.kind) ? $t(kindLabelKey(f.kind)) : f.kind"
              data-test-id="dl-card-field"
            >
              <i :class="kindIcon(f.kind)" class="text-[0.7rem] text-muted-color" />
              {{ f.label || f.name }}
              <span v-if="f.isRequired" class="text-red-500" aria-hidden="true">*</span>
            </span>
            <span
              v-if="userFields(m).length > CARD_FIELDS"
              class="inline-flex items-center rounded-md bg-emphasis px-1.5 py-0.5 text-xs font-semibold text-muted-color"
              data-test-id="dl-card-more-fields"
            >
              {{
                $t('project.console.dataLayer.moreFields', {
                  count: userFields(m).length - CARD_FIELDS,
                })
              }}
            </span>
          </div>
          <span v-else class="mt-auto" data-test-id="dl-card-excerpt">
            {{ $t('project.console.dataLayer.noFields') }}
          </span>
        </div>
        <template v-if="linkedModules(m).length" #chips>
          <RelationChip
            v-for="r in linkedModules(m)"
            :key="r.target"
            :target="r.target"
            :fields="r.fields"
            data-test-id="dl-card-relation"
          />
        </template>
        <template #meta>
          <span data-test-id="dl-card-count">{{ footerOf(m) }}</span>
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

  <RecordMissing
    v-else-if="!loading"
    :back-label="$t('project.console.dataLayer.back')"
    @back="close"
  />
</template>

<script setup>
import RecordMissing from '../shared/RecordMissing.vue'
import { CARD_WIDTH } from '../../config/projects'
import { compose, NoID } from '@planetcrust/human-js'
import { components, hue, isHue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { textMatches } from '../../config/registerFilters'
import {
  fieldExcerpt,
  kindCount,
  kindIcon,
  kindLabelKey,
  moduleIdentity,
  newModulePayload,
  nextModuleNumber,
  relationCount,
  relationTargets,
  sortModules,
  userFields,
} from '../../config/dataLayer'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { useCompanionStore } from '../../stores/companion'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import ModuleRecord from './ModuleRecord.vue'
import RelationChip from './RelationChip.vue'

// Build › Data Layer: the modules of the shown version's namespace as cards
// or a list, each with its field count, field kinds and relations. One
// opens as a record of its fields. On the draft, New module adds "Module N"
// with a single text field and keeps the list in view, and the companion
// (flow 3.1) builds several modules at once; the list is read again after
// each companion apply.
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

const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => !!namespaceID.value && namespaceID.value !== NoID)

const modules = ref([])
const query = ref('')

const shown = computed(() =>
  modules.value.filter(m =>
    textMatches(query.value, m.name, m.meta?.description, fieldExcerpt(m, Infinity)),
  ),
)
const loading = ref(true)
const failed = ref(false)
const creating = ref(false)

const openModule = computed(() => modules.value.find(m => m.moduleID === openId.value) || null)

const fieldCountOf = m => {
  const n = userFields(m).length
  return t('project.console.dataLayer.fieldCount', { count: n }, n)
}
const identityOf = m => moduleIdentity(m, isHue)

// The modules `m` links to, each once, with the fields that link there.
const linkedModules = m =>
  Object.values(
    relationTargets(m, modules.value).reduce((by, { field, target }) => {
      ;(by[target] ||= { target, fields: [] }).fields.push(field)
      return by
    }, {}),
  )

// Fields a card names before it says how many more there are, so cards keep
// one height whatever a module holds.
const CARD_FIELDS = 5

// Record counts by module ID, read after the modules so the cards never wait
// on them; a module whose count failed has none.
const recordCounts = ref({})

const recordsOf = m => {
  const n = recordCounts.value[m.moduleID]
  return n === undefined ? '' : t('project.console.dataLayer.recordCount', { count: n }, n)
}

const footerOf = m => [fieldCountOf(m), recordsOf(m)].filter(Boolean).join(' · ')

const loadRecordCounts = () =>
  Promise.all(
    modules.value.map(async ({ moduleID }) => {
      try {
        const { filter } = await $ComposeAPI.recordList({
          namespaceID: namespaceID.value,
          moduleID,
          limit: 1,
          incTotal: true,
        })
        recordCounts.value = { ...recordCounts.value, [moduleID]: filter?.total ?? 0 }
      } catch {
        // A count that cannot be read is left off the card.
      }
    }),
  )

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
    loadRecordCounts()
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

const companion = useCompanionStore()

// Bumped once the list is read again after a companion apply, so an open
// module shows what the companion saved.
const generation = ref(0)

watch(
  () => companion.applying,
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
    const made = new compose.Module(await $ComposeAPI.moduleCreate(payload))
    replaceModule(made)
    open(made.moduleID)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.dataLayer.createFailed'))(err)
  } finally {
    creating.value = false
  }
}
</script>
