<template>
  <aside
    class="absolute inset-y-0 right-0 z-20 flex flex-col overflow-hidden bg-surface border border-surface rounded-xl shadow-xl"
    :class="wide ? 'left-0' : 'max-lg:left-0 lg:w-3/5 lg:min-w-[26rem] lg:max-w-[54rem]'"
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

    <div class="flex-1 min-h-0 flex flex-col p-4">
      <div v-if="loading" class="flex-1 grid place-items-center">
        <ProgressSpinner />
      </div>
      <CEmptyState v-else-if="!graph.nodes.length">
        {{ t('project.console.graph.empty') }}
      </CEmptyState>
      <ResourceGraph
        v-else
        :nodes="graph.nodes"
        :edges="graph.edges"
        fill
        class="flex-1 min-h-0"
        test-id="dependency-graph-view"
      />
    </div>
  </aside>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { dependencyGraph } from '../config/resourceGraph'
import ResourceGraph from './shared/ResourceGraph.vue'

// The project's resources and the links between them, in a card over the
// section's body: beside it, or across all of it while `wide`.
const props = defineProps({
  project: { type: Object, required: true },
  wide: { type: Boolean, default: false },
})

defineEmits(['close', 'update:wide'])

const { CEmptyState } = components
const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const graph = ref({ nodes: [], edges: [] })
const loading = ref(true)

const load = async () => {
  loading.value = true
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

onMounted(load)
watch(() => props.project.projectID, load)
</script>
