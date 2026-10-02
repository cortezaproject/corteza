<template>
  <div v-if="!hasNamespace" class="p-5">
    <CEmptyState data-test-id="pg-no-namespace">
      {{ $t('project.console.pages.noNamespace') }}
    </CEmptyState>
  </div>

  <PageBuilder
    v-else-if="sub === 'builder'"
    :project="project"
    :pages="pages"
    :layouts="layouts"
    :modules="modules"
    :loading="loading"
    :failed="failed"
    :editable="editable"
    :offered="copilotOffered"
    :blocks-offered="blocksOffered"
    @start="startMap"
    @open="openBuilder"
    @block="openBlock"
  />

  <div v-else class="p-5 flex flex-col gap-4" data-test-id="pg-tree">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="pg-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <div
      v-if="editable && !loading && !failed && (pages.length || copilotOffered)"
      class="flex items-center gap-2"
      data-test-id="pg-toolbar"
    >
      <Button
        v-if="pages.length"
        :label="$t(`${BASE}.new`)"
        icon="pi pi-plus"
        size="small"
        :loading="creating"
        data-test-id="pg-new"
        @click="createPage"
      />
      <span class="contents" data-test-id="pg-copilot">
        <CopilotLauncher :flow="FLOW" :project="project" :editable="editable" />
      </span>
    </div>

    <CopilotBanner :flow="FLOW" :project="project" />

    <div v-if="loading" class="flex justify-center py-10">
      <ProgressSpinner />
    </div>

    <CEmptyState v-else-if="failed" data-test-id="pg-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!pages.length" data-test-id="pg-empty">
      <div class="flex flex-col items-center gap-3">
        <span>{{ $t(`${BASE}.empty`) }}</span>
        <Button
          v-if="editable"
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          :loading="creating"
          data-test-id="pg-new"
          @click="createPage"
        />
      </div>
    </CEmptyState>

    <div v-else class="flex flex-col gap-2.5" data-test-id="pg-rows">
      <PageTreeRow
        v-for="node in tree"
        :key="node.page.pageID"
        :node="node"
        :modules="modulesByID"
        :editable="editable"
        :busy="busy"
        @toggle-visible="toggleVisible"
        @open="openBuilder"
      />
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  buildTree,
  isID,
  newPagePayload,
  nextPageNumber,
  visibilityPayload,
} from '../../config/pages'
import CopilotBanner from '../../copilot/CopilotBanner.vue'
import CopilotLauncher from '../../copilot/CopilotLauncher.vue'
import { flowByKey } from '../../copilot/flows'
import { blockFlowFor } from '../../copilot/flows/blocks'
import { useConsoleStore } from '../../stores/console'
import { useCopilotStore } from '../../stores/copilot'
import SectionLead from '../shared/SectionLead.vue'
import PageBuilder from './PageBuilder.vue'
import PageTreeRow from './PageTreeRow.vue'

// Build › Pages: the pages of the shown version's namespace, as the Page
// tree or the Page builder preview (`sub`). The tree shows each page with
// whether it is in the menu and, for a record page, its module; a title
// opens Human's page builder in a new tab. On the draft, New page adds a
// hidden "Page N", Visible/Hidden shows or hides a page, the co-pilot
// (flow 6.1) maps the application's pages, and a block of the builder's
// palette opens its own co-pilot for the page picked; everything is read
// again after each co-pilot apply.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  sub: { type: String, default: 'tree' },
})

const emit = defineEmits(['select-sub'])

defineOptions({ inheritAttrs: false })

const FLOW = '6.1'
const BASE = 'project.console.pages'

const { CEmptyState } = components
const { t } = useI18n()
const router = useRouter()
const $ComposeAPI = inject('$ComposeAPI')
const $SystemAPI = inject('$SystemAPI', null)
const $AutomationAPI = inject('$AutomationAPI', null)
const $toast = inject('$toast', null)

const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => isID(namespaceID.value))

const pages = ref([])
const layouts = ref([])
const modules = ref([])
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
    const namespace = { namespaceID: namespaceID.value, limit: 1000 }
    const [pageSet, layoutSet, moduleSet] = await Promise.all([
      $ComposeAPI.pageList(namespace),
      $ComposeAPI.pageLayoutListNamespace(namespace),
      $ComposeAPI.moduleList(namespace),
    ])
    pages.value = pageSet?.set || []
    layouts.value = layoutSet?.set || []
    modules.value = moduleSet?.set || []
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

const copilot = useCopilotStore()
const consoleStore = useConsoleStore()

const copilotOffered = computed(
  () => !!flowByKey(FLOW)?.available({ project: props.project, editable: props.editable }),
)

watch(
  () => copilot.applying,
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

const openBuilder = page => {
  const { href } = router.resolve({
    name: 'admin.pages.builder',
    params: { slug: namespaceID.value, pageID: String(page.pageID) },
  })
  window.open(href, '_blank')
}

const openFlow = async (key, extra = {}) => {
  try {
    await copilot.open(key, consoleStore.rootOf(props.project), {
      project: props.project,
      consoleStore,
      composeAPI: $ComposeAPI,
      systemAPI: $SystemAPI,
      automationAPI: $AutomationAPI,
      ...extra,
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.copilot.openFailed'))(err)
  }
}

// From the empty builder: the Page tree, with the page map co-pilot open.
const startMap = () => {
  emit('select-sub', 'tree')
  return openFlow(FLOW)
}

// Whether the palette's blocks open their co-pilots: any one is offered here.
const blocksOffered = computed(
  () => !!blockFlowFor('Content')?.available({ project: props.project, editable: props.editable }),
)

// A palette block: its co-pilot, for `page`.
const openBlock = (kind, page) => {
  const f = blockFlowFor(kind)
  if (f) return openFlow(f.key, { pageID: String(page.pageID) })
}
</script>
