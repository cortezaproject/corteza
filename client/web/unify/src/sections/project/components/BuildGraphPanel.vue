<template>
  <Teleport to="#app-main" :disabled="!wide">
    <aside
      ref="panel"
      class="graph-panel absolute z-20 flex flex-col overflow-hidden bg-surface border border-surface rounded-xl shadow-xl"
      :class="
        wide
          ? 'top-0 inset-x-2 bottom-2 lg:inset-x-4 lg:bottom-4'
          : 'inset-y-0 end-0 max-lg:start-0 lg:w-[50vw] lg:min-w-[32rem] lg:max-w-full'
      "
      :style="!wide && width ? { width: `${width}px` } : undefined"
      :aria-label="t('project.console.graph.title')"
      data-test-id="dependency-graph"
    >
      <!-- Dragged to widen or narrow the half-screen panel from its start edge -->
      <CResizeHandle
        v-if="!wide"
        class="absolute inset-y-0 start-0 z-30 max-lg:hidden"
        data-test-id="dependency-graph-resize"
        @mousedown="startResize"
      />
      <div class="shrink-0 flex items-center gap-3 px-4 py-3 border-b border-surface">
        <CIconTile icon="pi pi-chart-scatter" hue="violet" size="sm" />
        <span class="flex-1 min-w-0 text-sm font-semibold text-color">
          {{ t('project.console.graph.title') }}
        </span>
        <Button
          :icon="wide ? 'pi pi-window-minimize' : 'pi pi-window-maximize'"
          :aria-label="t(wide ? 'project.console.graph.narrow' : 'project.console.graph.wide')"
          v-tooltip.bottom="t(wide ? 'project.console.graph.narrow' : 'project.console.graph.wide')"
          class="max-lg:hidden"
          severity="secondary"
          text
          rounded
          size="small"
          data-test-id="dependency-graph-wide"
          @click="$emit('update:wide', !wide)"
        />
        <Button
          icon="pi pi-times"
          :aria-label="t('general.label.close')"
          severity="secondary"
          text
          rounded
          size="small"
          data-test-id="dependency-graph-close"
          @click="$emit('close')"
        />
      </div>

      <div
        v-if="!loading && graph.nodes.length"
        class="shrink-0 flex flex-wrap items-center gap-2 px-4 py-2 border-b border-surface"
      >
        <CSegmented
          v-model="accessView"
          :options="accessViews"
          :aria-label="t('project.console.graph.access')"
          test-id="dependency-graph-access"
          data-test-id="dependency-graph-access"
        />
        <span class="flex-1" />
        <CPill v-if="problems" tone="negative" data-test-id="dependency-graph-problems">
          {{ t('project.console.graph.problems.count', { count: problems }, problems) }}
        </CPill>
        <IconField class="min-w-0 w-full sm:w-64">
          <InputIcon class="pi pi-search" />
          <InputText
            v-model="query"
            :placeholder="t('project.console.graph.search')"
            :aria-label="t('project.console.graph.search')"
            size="small"
            class="w-full"
            data-test-id="dependency-graph-search"
          />
        </IconField>
      </div>

      <div class="graph-body flex-1 min-h-0 flex flex-col">
        <div class="relative flex-1 min-h-[20rem] min-w-0 flex flex-col p-3">
          <CLoadingState v-if="loading" fill />
          <CEmptyState v-else-if="!graph.nodes.length">
            {{ t('project.console.graph.empty') }}
          </CEmptyState>
          <DependencyMap
            v-else
            :nodes="drawn.nodes"
            :edges="drawn.edges"
            :selected="selected"
            :query="query"
            :all-label="n => t(`project.console.graph.all.${n.kind}`)"
            quiet
            :link-counts="counts"
            class="flex-1 min-h-0"
            @select="selected = $event"
          />
          <!-- The picked resource, in a card over the map's bottom right -->
          <CPanel
            v-if="!loading && selectedNode"
            class="graph-detail absolute z-10 bottom-6 end-6 w-96 overflow-y-auto shadow-xl"
            data-test-id="dependency-detail-card"
          >
            <GraphDetail
              :graph="visible"
              :selected="selected"
              :project-id="String(project.projectID)"
              :open="item"
              @select="selected = $event"
              @open="open"
              @close="selected = null"
            />
          </CPanel>
        </div>
      </div>
    </aside>
  </Teleport>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  dependencyGraph,
  drawnGraph,
  linkCounts,
  openTarget,
  problemCount,
  sectionShowsAccess,
  withAccess,
} from '../config/resourceGraph'
import DependencyMap from './graph/DependencyMap.vue'
import GraphDetail from './graph/GraphDetail.vue'

// The project's resources and the links between them, in a card over the
// section's body beside it, or across the whole working area (`#app-main`,
// below the top bar and beside the sidebar, inset as the project screen's
// content is) while `wide`. It opens on `item`, the resource open in the
// section, and with end-user roles and end-users drawn when the section is
// about them.
const props = defineProps({
  project: { type: Object, required: true },
  wide: { type: Boolean, default: false },
  section: { type: String, default: '' },
  item: { type: String, default: null },
  // The half-screen panel's width in px, once dragged; null is half the screen.
  width: { type: Number, default: null },
})

const emit = defineEmits(['close', 'update:wide', 'update:width', 'problems'])

const { CEmptyState, CIconTile, CLoadingState, CPanel, CPill, CResizeHandle, CSegmented } =
  components
const { t } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const graph = ref({ nodes: [], edges: [] })
const loading = ref(true)
const selected = ref(null)
const query = ref('')
const access = ref(sectionShowsAccess(props.section))
// End-user roles and end-users, left off or drawn.
const accessViews = computed(() => [
  { value: 'off', icon: 'pi pi-chart-scatter', label: t('project.console.graph.accessOff') },
  { value: 'on', icon: 'pi pi-users', label: t('project.console.graph.accessOn') },
])
const accessView = computed({
  get: () => (access.value ? 'on' : 'off'),
  set: v => (access.value = v === 'on'),
})

const visible = computed(() => withAccess(graph.value, access.value))
const drawn = computed(() => drawnGraph(graph.value, { access: access.value }))
const counts = computed(() => linkCounts(visible.value.edges))
const selectedNode = computed(() => visible.value.nodes.find(n => n.id === selected.value))
const problems = computed(() => problemCount(graph.value))

watch(
  () => props.section,
  section => {
    access.value = sectionShowsAccess(section)
    selected.value = props.item
  },
)

watch(
  () => props.item,
  item => (selected.value = item),
)

const load = async () => {
  loading.value = true
  selected.value = null
  try {
    graph.value = dependencyGraph(
      await $SystemAPI.projectGraph({ projectID: String(props.project.projectID) }),
    )
  } catch (err) {
    graph.value = { nodes: [], edges: [] }
    $toast?.toastErrorHandler(t('project.console.graph.loadFailed'))(err)
  } finally {
    loading.value = false
    selected.value = props.item
    emit('problems', problems.value)
  }
}

// Its start edge follows the pointer, between 32rem and the section's width.
const MIN_WIDTH = 512
const panel = ref(null)
const startResize = down => {
  down.preventDefault()
  const { left, right } = panel.value.getBoundingClientRect()
  const rtl = getComputedStyle(panel.value).direction === 'rtl'
  const room = panel.value.offsetParent?.clientWidth || window.innerWidth
  const move = e => {
    const width = rtl ? e.clientX - left : right - e.clientX
    emit('update:width', Math.round(Math.max(MIN_WIDTH, Math.min(room, width))))
  }
  const stop = () => {
    document.removeEventListener('mousemove', move)
    document.removeEventListener('mouseup', stop)
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
  }
  document.body.style.userSelect = 'none'
  document.body.style.cursor = 'ew-resize'
  document.addEventListener('mousemove', move)
  document.addEventListener('mouseup', stop)
}

const open = node => {
  const target = openTarget(node, props.project.projectID)
  if (!target) return
  if (target.newTab) window.open(router.resolve(target.to).href, '_blank')
  else router.push(target.to)
}

onMounted(load)
watch(() => props.project.projectID, load)
</script>

<style scoped>
/* The picked resource's card grows up from the map's bottom right. Where
   the map is too narrow for it beside the zoom bar it sits above that bar,
   and on a phone-wide panel it spans the map. */
.graph-panel {
  container-type: inline-size;
}

.graph-detail {
  max-width: calc(100% - 3rem);
  max-height: calc(100% - 3rem);
}

@container (max-width: 60rem) {
  .graph-detail {
    bottom: 4.5rem;
    max-height: calc(100% - 6rem);
  }
}

@container (max-width: 39.99rem) {
  .graph-detail {
    inset-inline-start: 1.5rem;
    width: auto;
  }
}
</style>
