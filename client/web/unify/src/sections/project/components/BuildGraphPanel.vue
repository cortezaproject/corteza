<template>
  <Teleport to="#app-main" :disabled="!wide">
    <aside
      class="graph-panel absolute z-20 flex flex-col overflow-hidden bg-surface border border-surface rounded-xl shadow-xl"
      :class="
        wide
          ? 'top-0 inset-x-2 bottom-2 lg:inset-x-4 lg:bottom-4'
          : 'inset-y-0 right-0 max-lg:left-0 lg:w-[50vw] lg:min-w-[32rem] lg:max-w-full'
      "
      :aria-label="t('project.console.graph.title')"
      data-test-id="dependency-graph"
    >
      <div class="shrink-0 flex items-center gap-3 px-4 py-3 border-b border-surface">
        <i class="pi pi-sitemap text-violet-700 dark:text-violet-300" />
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
        <CInputSwitchInline
          v-model="access"
          :label="t('project.console.graph.access')"
          test-id="dependency-graph-access"
        />
        <button
          type="button"
          class="rounded-full"
          data-test-id="dependency-graph-problems"
          @click="selected = null"
        >
          <CPill :tone="problemCount ? 'negative' : 'positive'">
            {{ t('project.console.graph.problems.count', { count: problemCount }, problemCount) }}
          </CPill>
        </button>
        <span class="flex-1" />
        <Button
          :label="t('project.console.graph.fit')"
          :aria-label="t('project.console.graph.fit')"
          v-tooltip.bottom="t('project.console.graph.fit')"
          icon="pi pi-expand"
          class="graph-fit"
          severity="secondary"
          outlined
          size="small"
          data-test-id="dependency-graph-fit"
          @click="map?.fit()"
        />
      </div>

      <div class="graph-body flex-1 min-h-0 flex flex-col">
        <div class="flex-1 min-h-[20rem] min-w-0 flex flex-col p-3">
          <CLoadingState v-if="loading" fill />
          <CEmptyState v-else-if="!graph.nodes.length">
            {{ t('project.console.graph.empty') }}
          </CEmptyState>
          <DependencyMap
            v-else
            ref="map"
            :nodes="drawn.nodes"
            :edges="drawn.edges"
            :selected="selected"
            :query="query"
            :focus-kinds="focusKinds"
            :all-label="n => t(`project.console.graph.all.${n.kind}`)"
            class="flex-1 min-h-0"
            @select="selected = $event"
          />
        </div>
        <div
          v-if="!loading && graph.nodes.length"
          class="graph-detail shrink-0 overflow-y-auto border-surface p-4"
        >
          <GraphDetail
            :graph="visible"
            :selected="selectedNode ? selected : null"
            :project-id="String(project.projectID)"
            @select="selected = $event"
            @open="open"
          />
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
  openTarget,
  sectionKinds,
  sectionShowsAccess,
  withAccess,
} from '../config/resourceGraph'
import DependencyMap from './graph/DependencyMap.vue'
import GraphDetail from './graph/GraphDetail.vue'

// The project's resources and the links between them, in a card over the
// section's body beside it, or across the whole working area (`#app-main`,
// below the top bar and beside the sidebar, inset as the project screen's
// content is) while `wide`. It opens with
// the kinds of `section` picked out, and with end-user roles and end-users
// drawn when the section is about them.
const props = defineProps({
  project: { type: Object, required: true },
  wide: { type: Boolean, default: false },
  section: { type: String, default: '' },
})

defineEmits(['close', 'update:wide'])

const { CEmptyState, CInputSwitchInline, CLoadingState, CPill } = components
const { t } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const graph = ref({ nodes: [], edges: [] })
const loading = ref(true)
const selected = ref(null)
const query = ref('')
const access = ref(sectionShowsAccess(props.section))
const map = ref(null)

const focusKinds = computed(() => sectionKinds(props.section))
const visible = computed(() => withAccess(graph.value, access.value))
const drawn = computed(() => drawnGraph(graph.value, { access: access.value }))
const selectedNode = computed(() => visible.value.nodes.find(n => n.id === selected.value))
const problemCount = computed(() =>
  visible.value.nodes.reduce((sum, n) => sum + n.problems.length, 0),
)

watch(
  () => props.section,
  section => {
    access.value = sectionShowsAccess(section)
    selected.value = null
  },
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
  }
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
/* A narrow panel stacks the detail under the map, so the map keeps the
   panel's width; a wide one puts it in a column beside. */
.graph-panel {
  container-type: inline-size;
}

.graph-detail {
  max-height: 40%;
  border-top-width: 1px;
}

@container (max-width: 47.99rem) {
  .graph-fit :deep(.p-button-label) {
    display: none;
  }
}

@container (min-width: 64rem) {
  .graph-body {
    flex-direction: row;
  }

  .graph-detail {
    width: 20rem;
    max-height: none;
    border-top-width: 0;
    border-left-width: 1px;
  }
}
</style>
