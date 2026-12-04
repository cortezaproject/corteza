<template>
  <div v-if="!hasNamespace">
    <CEmptyState data-test-id="dl-no-namespace">
      {{ $t('project.console.dataLayer.noNamespace') }}
    </CEmptyState>
  </div>

  <div v-else-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="dl-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="dl-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="dl-read-only">
      {{ $t('project.console.dataLayer.readOnly') }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed"
      v-model:query="query"
      :search-placeholder="$t('project.console.dataLayer.search')"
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
          <CompanionLauncher :flow="FLOW" :project="project" :editable="editable" />
        </span>
      </template>
    </RegisterToolbar>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :value="pending ? [] : paged"
        data-key="moduleID"
        row-hover
        :row-class="m => `cursor-pointer ${LINK_ROW[linkState(m)] || ''}`"
        :pt="LIST_PT"
        data-test-id="dl-table"
        @row-click="open($event.data.moduleID)"
      >
        <Column :header="$t('project.console.dataLayer.columns.module')" body-class="align-top">
          <template #body="{ data: m }">
            <CEntityLabel
              lift
              size="sm"
              :icon="identityOf(m).icon"
              :hue="identityOf(m).hue"
              :data-test-id="`dl-row-${m.moduleID}`"
            >
              <template #title>
                <span class="inline-flex flex-wrap items-center gap-1.5">
                  {{ m.name }}
                  <CLabelList :labels="m.labels" :projectID="project.projectID" small />
                </span>
              </template>
              <template v-if="m.meta?.description" #subtitle>
                <span data-test-id="dl-row-description">
                  <CMarkdownLine :source="m.meta.description" />
                </span>
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t('project.console.dataLayer.columns.fields')" body-class="align-top">
          <template #body="{ data: m }">
            <FieldChips
              v-if="userFields(m).length"
              :fields="userFields(m)"
              :targets="relationTargets(m, modules)"
              test-id="dl-row"
              @link-hover="to => pointAt(m, to)"
            />
            <span v-else class="text-sm text-muted-color">
              {{ $t('project.console.dataLayer.noFieldsShort') }}
            </span>
          </template>
        </Column>
        <Column
          :header="$t('project.console.dataLayer.columns.updated')"
          body-class="align-top text-end"
          :pt="{ columnHeaderContent: 'justify-end' }"
        >
          <template #body="{ data: m }">
            <span class="text-xs text-muted-color whitespace-nowrap" data-test-id="dl-row-updated">
              {{ updatedOf(m) }}
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: m }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(m)"
                :label="menuLabel(m)"
                :test-id="`dl-row-menu-${m.moduleID}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="failed" data-test-id="dl-failed">
      {{ $t('project.console.dataLayer.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="dl-grid"
    >
      <CCard
        v-for="m in paged"
        :key="m.moduleID"
        :items="menuOf(m)"
        :menu-label="menuLabel(m)"
        :menu-test-id="`dl-menu-${m.moduleID}`"
        :icon="identityOf(m).icon"
        :hue="identityOf(m).hue"
        clickable
        :class="LINK_CARD[linkState(m)]"
        :data-linked="linkState(m) || undefined"
        :data-test-id="`dl-card-${m.moduleID}`"
        @click="open(m.moduleID)"
      >
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span data-test-id="dl-card-name">{{ m.name }}</span>
            <CLabelList :labels="m.labels" :projectID="project.projectID" small />
          </span>
        </template>
        <div class="h-full flex flex-col gap-3">
          <p v-if="m.meta?.description" class="text-description" data-test-id="dl-card-description">
            <CMarkdownLine :source="m.meta.description" />
          </p>
          <FieldChips
            v-if="userFields(m).length"
            class="mt-auto"
            :fields="userFields(m)"
            :targets="relationTargets(m, modules)"
            one-line
            test-id="dl-card"
            @link-hover="to => pointAt(m, to)"
          />
          <span v-else class="mt-auto" data-test-id="dl-card-excerpt">
            {{ $t('project.console.dataLayer.noFields') }}
          </span>
        </div>
        <template #meta>
          <span data-test-id="dl-card-count">{{ fieldCountOf(m) }}</span>
        </template>
        <template #footer-end>
          <span class="whitespace-nowrap" data-test-id="dl-card-updated">{{ updatedOf(m) }}</span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="dl" />
  </div>

  <ModulePanel
    v-else-if="openModule"
    :key="`${openModule.moduleID}-${generation}`"
    :module="openModule"
    :modules="modules"
    :project="project"
    :editable="editable"
    :members="members"
    :sensitive-data="sensitiveEntries"
    @saved="replaceModule"
    @back="close"
  />

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t('project.console.dataLayer.back')"
    @back="close"
  />
</template>

<script setup>
import PanelMissing from '../shared/PanelMissing.vue'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { compose, NoID } from '@planetcrust/human-js'
import { components, moduleTile, useHeldLoading, useClientPages } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useI18n } from 'vue-i18n'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useItemMenu } from '../../composables/useItemMenu'
import { useRecords } from '../../composables/useRecords'
import { sensitiveDataFromApi } from '../../config/sensitiveData'
import { relativeTime } from '../../utils/time'
import { textMatches } from '../../config/registerFilters'
import {
  fieldExcerpt,
  newModulePayload,
  nextModuleNumber,
  relationTargets,
  sortModules,
  userFields,
} from '../../config/dataLayer'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { useCompanionStore } from '../../stores/companion'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import ModulePanel from './ModulePanel.vue'
import FieldChips from '../shared/FieldChips.vue'
import { listAll } from '@/utils/listAll'

// Build › Data Layer: the modules of the shown version's namespace as cards or
// a list, each with its labels, its field count, field kinds and relations.
// One opens in a panel of its fields. On the draft, New module adds "Module N"
// with a single text field and keeps the list in view, and the companion (flow
// 3.1) builds several modules at once; the list is read again after each
// companion apply.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const mayEdit = useAreaCapability(() => props.project, 'build.dataLayer', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

defineOptions({ inheritAttrs: false })

const FLOW = '3.1'

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CEntityLabel,
  CLabelList,
  CMarkdownLine,
  CPanel,
  CTableSkeleton,
} = components
const { t, locale } = useI18n()
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)
const { openId, open, close } = useOpenPanel()

const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => !!namespaceID.value && namespaceID.value !== NoID)

const modules = ref([])

// The Sensitive Data Registry, which classifies each module's fields. A
// register that cannot be read leaves every field at its default.
const sensitiveData = useRecords(toRef(props, 'project'), {
  list: 'projectSensitiveDataList',
  fromApi: sensitiveDataFromApi,
})
const sensitiveEntries = sensitiveData.items
const query = ref('')

const shown = computed(() =>
  modules.value.filter(m =>
    textMatches(query.value, m.name, m.meta?.description, fieldExcerpt(m, Infinity)),
  ),
)

const pages = useClientPages(shown, { resetOn: () => query.value })
const paged = pages.rows

// A hovered or focused relation chip points at the module it links to: that
// card is outlined, or its row tinted with a bar, and the rest but the chip's
// own module fade. Only while the target is in view; otherwise nothing changes.
const pointing = ref(null)
const pointAt = (m, to) => (pointing.value = to ? { from: String(m.moduleID), to } : null)
const linkState = m => {
  const p = pointing.value
  if (!p || !paged.value.some(x => String(x.moduleID) === p.to)) return ''
  const id = String(m.moduleID)
  return id === p.to ? 'target' : id === p.from ? 'source' : 'other'
}
const LINK_CARD = {
  target: 'ring-2 ring-inset ring-blue-500',
  other: 'opacity-50 transition-opacity',
}
const LINK_ROW = {
  target:
    '[&>td]:bg-blue-50 dark:[&>td]:bg-blue-950/40 [&>td:first-child]:shadow-[inset_3px_0_0_theme(colors.blue.500)]',
  other: 'opacity-50 transition-opacity',
}

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (!shown.value.length)
    return {
      id: 'dl-empty',
      text: modules.value.length
        ? t('project.console.register.none')
        : t('project.console.dataLayer.empty'),
    }
  return null
})
const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const creating = ref(false)

const openModule = computed(() => modules.value.find(m => m.moduleID === openId.value) || null)

const fieldCountOf = m => {
  const n = userFields(m).length
  return t('project.console.dataLayer.fieldCount', { count: n }, n)
}
const identityOf = m => moduleTile(m)

const updatedOf = m =>
  t('project.console.card.updated', {
    when: relativeTime(m.updatedAt || m.createdAt, locale.value),
  })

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
    const { set = [] } = await listAll($ComposeAPI, 'moduleList', {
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
  sensitiveData.load().catch(() => {})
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

// A module's ⋮: Permissions and Delete, each by the module's own rights.
const itemMenu = useItemMenu()
const menuLabel = m => itemMenu.label(m.name)
const menuOf = itemMenu.registerMenu({
  type: 'corteza::compose:module',
  idOf: m => `${namespaceID.value}/${m.moduleID}`,
  nameOf: m => m.name,
  editable,
  canGrant: m => !!m.canGrant,
  canDelete: m => !!m.canDeleteModule,
  message: name => t('project.console.dataLayer.deleteConfirm', { name }),
  remove: async m => {
    await $ComposeAPI.moduleDelete({ namespaceID: namespaceID.value, moduleID: m.moduleID })
    modules.value = modules.value.filter(x => x.moduleID !== m.moduleID)
  },
})
</script>
