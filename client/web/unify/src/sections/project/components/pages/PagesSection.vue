<template>
  <div v-if="!hasNamespace">
    <CEmptyState data-test-id="pg-no-namespace">
      {{ $t('project.console.pages.noNamespace') }}
    </CEmptyState>
  </div>

  <PageBuilder
    v-else-if="pageID"
    :project="project"
    :entry="entry"
    :loading="loading"
    :failed="failed"
    :blocks-offered="blocksOffered"
    :page-companion="designOffered"
    :view-href="viewHref"
    :compose-href="composeHref"
    :editable="editable"
    :save-details="saveDetails"
    :reload-pages="reloadPages"
    @back="showTree"
    @block="openBlock"
    @design="design"
  />
  <div v-else class="flex flex-col gap-3 lg:gap-4" data-test-id="pg-tree">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="pg-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="pg-read-only">
      {{ $t('project.console.pages.readOnly') }}
    </ReadOnlyNotice>

    <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
      <div
        v-if="editable && !loading && !failed"
        class="flex items-center gap-2"
        :class="{ 'border-t border-surface px-4 py-3': paneToolbar }"
        data-test-id="pg-toolbar"
      >
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          :loading="creating"
          data-test-id="pg-new"
          @click="createPage"
        />
        <span class="contents" data-test-id="pg-companion">
          <CompanionLauncher :flow="FLOW" :project="project" :editable="editable" />
        </span>
      </div>
    </Teleport>

    <CompanionBanner :flow="FLOW" :project="project">
      <Button
        v-if="designNext"
        :label="$t(`${BASE}.designPage`, { page: designNext.title })"
        size="small"
        class="shrink-0"
        data-test-id="pg-design-next"
        @click="design(designNext)"
      />
    </CompanionBanner>

    <CLoadingState v-if="loading" />

    <CEmptyState v-else-if="failed" data-test-id="pg-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!pages.length" data-test-id="pg-empty">
      <div class="flex flex-col items-center gap-3">
        <span>{{ $t(`${BASE}.empty`) }}</span>
      </div>
    </CEmptyState>

    <div v-else data-test-id="pg-rows">
      <PageTree
        :tree="tree"
        :projectID="project.projectID"
        :modules="modulesByID"
        :slug="namespaceID"
        :editable="editable"
        :busy="busy"
        :draggable="canMove"
        :persist="persistMove"
        :reload="reloadPages"
        :hint="$t(`${BASE}.${canMove ? 'treeHintDrag' : 'treeHint'}`)"
        @select="showPage"
        @toggle-visible="toggleVisible"
      />
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  buildTree,
  builderEntry,
  canViewPage,
  detailsPayload,
  isID,
  newPagePayload,
  nextPageNumber,
  pagePayload,
  parentPayload,
  visibilityPayload,
} from '../../config/pages'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { flowByKey } from '../../companion/flows'
import { blockFlowFor } from '../../companion/flows/blocks'
import { designTarget } from '../../companion/flows/pages'
import { useConsoleStore } from '../../stores/console'
import { useCompanionStore } from '../../stores/companion'
import SectionLead from '../shared/SectionLead.vue'
import PageBuilder from './PageBuilder.vue'
import PageTree from './PageTree.vue'
import { listAll } from '@/utils/listAll'

// Build › Pages: the pages of the shown version's namespace as a tree, or
// one of them in the builder (`?page=`, from a row). The tree shows each page
// as Compose's page tree does; a row's actions open it in Compose's page
// builder in a new tab. On the draft, New page adds a hidden "Page N", a
// row's actions show or hide it, a page is dragged by its grip to another
// place in the tree as in Compose, the companion (flow 6.1) maps the
// application's pages, and the builder's palette opens a block's own
// companion for the page shown. The Page companion (flow 6.2) designs one page
// from the builder's header, or from 6.1's banner on the page it led to;
// everything is read again after each apply.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
})

const mayEdit = useAreaCapability(() => props.project, 'build.pages', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

defineOptions({ inheritAttrs: false })

const FLOW = '6.1'
const DESIGN_FLOW = '6.2'
const BASE = 'project.console.pages'

const { CEmptyState, CLoadingState } = components
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const $ComposeAPI = inject('$ComposeAPI')
const $SystemAPI = inject('$SystemAPI', null)
const $AutomationAPI = inject('$AutomationAPI', null)
const $toast = inject('$toast', null)
const paneToolbar = inject('projectPaneToolbar', null)

const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => isID(namespaceID.value))

const pages = ref([])
const layouts = ref([])
const modules = ref([])
const namespace = ref(null)
const loading = ref(true)
const failed = ref(false)
const creating = ref(false)
const busy = ref([])

const tree = computed(() => buildTree(pages.value))

const modulesByID = computed(() =>
  Object.fromEntries(modules.value.map(m => [String(m.moduleID), m.name || m.handle])),
)

const countsLabel = computed(() => {
  const n = pages.value.length
  const visible = pages.value.filter(p => p.visible).length
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.visibleCount`, { count: visible })].join(
    ' · ',
  )
})

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const listed = { namespaceID: namespaceID.value, limit: 1000 }
    const [pageSet, layoutSet, moduleSet, ns] = await Promise.all([
      listAll($ComposeAPI, 'pageList', listed),
      listAll($ComposeAPI, 'pageLayoutListNamespace', listed),
      listAll($ComposeAPI, 'moduleList', listed),
      $ComposeAPI.namespaceRead({ namespaceID: namespaceID.value }).catch(() => null),
    ])
    pages.value = pageSet?.set || []
    layouts.value = layoutSet?.set || []
    modules.value = moduleSet?.set || []
    namespace.value = ns
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (hasNamespace.value) load()
  else loading.value = false
})

const companion = useCompanionStore()
const consoleStore = useConsoleStore()

watch(
  () => companion.applying,
  (now, was) => {
    if (was && !now && hasNamespace.value) load()
  },
)

const replacePage = page => {
  const at = pages.value.findIndex(p => String(p.pageID) === String(page.pageID))
  if (at < 0) pages.value = [...pages.value, page]
  else pages.value = pages.value.map((p, i) => (i === at ? page : p))
}

const createPage = async () => {
  if (creating.value) return
  creating.value = true
  try {
    const nameOf = n => t(`${BASE}.newName`, { n })
    const title = nameOf(nextPageNumber(pages.value, nameOf))
    const made = await $ComposeAPI.pageCreate(
      newPagePayload({ namespaceID: namespaceID.value, title }),
    )
    replacePage(made)
    showPage(made)
    const layout = await $ComposeAPI
      .pageLayoutList({ namespaceID: namespaceID.value, pageID: made.pageID })
      .catch(() => null)
    layouts.value = [...layouts.value, ...(layout?.set || [])]
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.createFailed`))(err)
  } finally {
    creating.value = false
  }
}

// Gives the page shown a new title, description, icon preset and labels. The
// rest of the page is read fresh so the update carries what is stored now;
// the stamp is the one the details were opened with, so a save over someone
// else's is refused as stale, unless `overwrite`.
const saveDetails = async (
  { id, title, description, icon, hue, labels, updatedAt },
  { overwrite = false } = {},
) => {
  const fresh = await $ComposeAPI.pageRead({ namespaceID: namespaceID.value, pageID: id })
  const saved = await $ComposeAPI.pageUpdate({
    ...detailsPayload(fresh, { title, description, icon, hue, labels }),
    updatedAt: overwrite ? null : updatedAt || null,
  })
  replacePage(saved)
  return saved
}

// Shows or hides a page, read fresh first so the update carries what is
// stored now.
const toggleVisible = async page => {
  const id = String(page.pageID)
  if (busy.value.includes(id)) return
  busy.value = [...busy.value, id]
  try {
    const fresh = await $ComposeAPI.pageRead({ namespaceID: namespaceID.value, pageID: id })
    replacePage(await $ComposeAPI.pageUpdate(visibilityPayload(fresh, !fresh.visible)))
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.visibilityFailed`))(err)
  } finally {
    busy.value = busy.value.filter(x => x !== id)
  }
}

// Pages are moved by drag on the draft, by whoever Compose lets reorder
// them: a reorder is answered with the namespace's page-create permission.
const canMove = computed(() => props.editable && !!namespace.value?.canCreatePage)

// The pages read again in place, the tree staying on screen.
const reloadPages = async () => {
  try {
    const set = await listAll($ComposeAPI, 'pageList', {
      namespaceID: namespaceID.value,
      limit: 1000,
    })
    pages.value = set?.set || []
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  }
}

// A drop's save, as Compose saves it: the page under its new parent when
// that changed (read fresh, sent whole), then the order of the level. A page
// dropped in the hidden section only leaves the menu, keeping its parent; a
// hidden page landing in the tree is back in the menu under the parent it
// landed on.
const persistMove = async (node, plan) => {
  const ns = namespaceID.value
  if (plan.hide) {
    const fresh = await $ComposeAPI.pageRead({ namespaceID: ns, pageID: node.key })
    await $ComposeAPI.pageUpdate(visibilityPayload(fresh, false))
    return
  }
  if (plan.show || String(node.data.selfID || '0') !== plan.parentKey) {
    const fresh = await $ComposeAPI.pageRead({ namespaceID: ns, pageID: node.key })
    await $ComposeAPI.pageUpdate(
      plan.show
        ? pagePayload(fresh, { selfID: String(plan.parentKey), visible: true })
        : parentPayload(fresh, plan.parentKey),
    )
  }
  await $ComposeAPI.pageReorder({ namespaceID: ns, selfID: plan.parentKey, pageIDs: plan.pageIDs })
}

// The page shown in the builder; none shows the tree.
const pageID = computed(() => String(route.query.page || ''))

const entry = computed(() =>
  pageID.value ? builderEntry(pages.value, layouts.value, modulesByID.value, pageID.value) : null,
)

const showPage = page => router.push({ query: { ...route.query, page: String(page.pageID) } })

const showTree = () => {
  const query = { ...route.query }
  delete query.page
  return router.push({ query })
}

const viewHref = computed(() =>
  canViewPage(entry.value?.page)
    ? router.resolve({
        name: 'page',
        params: { slug: namespaceID.value, pageID: String(entry.value.page.pageID) },
      }).href
    : '',
)

const composeHref = computed(() =>
  entry.value?.page?.canUpdatePage
    ? router.resolve({
        name: 'admin.pages.builder',
        params: { slug: namespaceID.value, pageID: String(entry.value.page.pageID) },
      }).href
    : '',
)

const openFlow = async (key, extra = {}) => {
  try {
    await companion.open(key, consoleStore.rootOf(props.project), {
      project: props.project,
      consoleStore,
      composeAPI: $ComposeAPI,
      systemAPI: $SystemAPI,
      automationAPI: $AutomationAPI,
      ...extra,
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.companion.openFailed'))(err)
  }
}

// Whether the palette's blocks open their companions: any one is offered here.
const blocksOffered = computed(
  () => !!blockFlowFor('Content')?.available({ project: props.project, editable: editable.value }),
)

// A palette block: its companion, for the page shown.
const openBlock = (kind, page) => {
  const f = blockFlowFor(kind)
  if (f) return openFlow(f.key, { pageID: String(page.pageID) })
}

const designOffered = computed(
  () => !!flowByKey(DESIGN_FLOW)?.available({ project: props.project, editable: editable.value }),
)

// The page 6.1's banner leads to: its landing page, else the first page it
// made; null while that page is not among the pages read.
const designNext = computed(() => {
  if (!designOffered.value) return null
  const b = companion.bannerFor(consoleStore.rootOf(props.project), FLOW)
  const id = b ? designTarget(b.applied) : ''
  return (id && pages.value.find(p => String(p.pageID) === id)) || null
})

// The page companion on `page`, shown in the builder.
const design = async page => {
  const id = String(page.pageID)
  if (pageID.value !== id) await router.push({ query: { ...route.query, page: id } })
  return openFlow(DESIGN_FLOW, { pageID: id })
}
</script>
