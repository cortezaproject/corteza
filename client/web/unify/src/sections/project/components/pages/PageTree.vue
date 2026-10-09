<template>
  <div ref="treeEl" class="page-tree-host relative" data-test-id="pg-tree-nodes">
    <PageTreeBranch :nodes="nodes" parent-id="0" :depth="0" root class="page-tree" />
    <PageTreeDragLayer :drag="drag" />
  </div>

  <Menu ref="menu" :model="items" popup data-test-id="pg-actions-menu">
    <template #item="{ item, props: itemProps }">
      <a
        v-if="item.url"
        v-bind="itemProps.action"
        :href="item.url"
        target="_blank"
        rel="noopener"
        :data-test-id="item.testId"
      >
        <span :class="item.icon" />
        <span class="ml-2">{{ item.label }}</span>
      </a>
      <a v-else v-bind="itemProps.action" :data-test-id="item.testId">
        <span :class="item.icon" />
        <span class="ml-2">{{ item.label }}</span>
      </a>
    </template>
  </Menu>
</template>

<script setup>
import { computed, provide, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import PageTreeBranch from '../../../compose/views/Admin/Pages/PageTreeBranch.vue'
import PageTreeDragLayer from '../../../compose/views/Admin/Pages/PageTreeDragLayer.vue'
import { usePageTreeDrag } from '../../../compose/views/Admin/Pages/usePageTreeDrag'
import { composeTreeNodes } from '../../config/pages'

// The Page tree, drawn by Compose's own page tree branch: a row opens the
// page here; its actions open it in Compose's page builder (new tab) and, on
// the draft, show or hide it in the menu. When `draggable`, a page is carried
// by its grip as in Compose's page tree; `persist(node, plan)` saves where it
// lands and `reload()` reads the pages back, after a failure too.
const props = defineProps({
  // buildTree() output
  tree: { type: Array, required: true },
  // moduleID → name
  modules: { type: Object, default: () => ({}) },
  // the namespace's ID, as Compose's routes take it
  slug: { type: String, required: true },
  editable: { type: Boolean, default: false },
  // IDs of pages being saved
  busy: { type: Array, default: () => [] },
  draggable: { type: Boolean, default: false },
  persist: { type: Function, default: async () => {} },
  reload: { type: Function, default: async () => {} },
})

const emit = defineEmits(['select', 'toggle-visible'])

const BASE = 'project.console.pages.tree'

const { t } = useI18n()
const router = useRouter()

const nodes = computed(() => composeTreeNodes(props.tree))

const { treeEl, drag, carriedKey, targetKey, onGripDown } = usePageTreeDrag({
  nodes,
  persist: (node, plan) => props.persist(node, plan),
  reload: () => props.reload(),
})

const menu = ref(null)
const items = ref([])

const moduleName = page => props.modules[String(page.moduleID)] || String(page.moduleID)

const composeBuilderHref = page =>
  router.resolve({
    name: 'admin.pages.builder',
    params: { slug: props.slug, pageID: String(page.pageID) },
  }).href

const actionItems = page => {
  const out = []
  if (page.canUpdatePage) {
    out.push({
      label: t(`${BASE}.openInCompose`),
      icon: 'pi pi-external-link',
      url: composeBuilderHref(page),
      testId: 'pg-action-compose',
    })
  }
  if (props.editable) {
    out.push({
      label: t(`${BASE}.${page.visible ? 'hide' : 'show'}`),
      icon: `pi ${page.visible ? 'pi-eye-slash' : 'pi-eye'}`,
      disabled: props.busy.includes(String(page.pageID)),
      command: () => emit('toggle-visible', page),
      testId: 'pg-action-visibility',
    })
  }
  return out
}

provide('pageTree', {
  canDrag: computed(() => props.draggable),
  carriedKey,
  targetKey,
  onGripDown,
  onSelect: node => node?.data && emit('select', node.data),
  actionItems,
  showActionsMenu: (event, page) => {
    items.value = actionItems(page)
    menu.value?.show(event, event.currentTarget)
  },
  recordPageLabel: page =>
    props.modules[String(page.moduleID)]
      ? t('page.list.recordPageOf', { module: moduleName(page) })
      : t('page.list.recordPage'),
  recordModuleName: moduleName,
  // The section's description says what Hidden means, once
  hiddenTooltip: '',
})
</script>

<style scoped>
/* The guide lines Compose's branch draws between rows */
.page-tree-host {
  --page-tree-guide: var(--p-content-border-color);
  width: 100%;
  max-width: 48rem;
}

/* Rows reach the same right edge, whatever their title's length */
.page-tree-host :deep(.tree-root),
.page-tree-host :deep(.tree-branch) {
  align-items: stretch;
}

.page-tree-host :deep(.page-row) {
  display: flex;
  width: 100%;
}
</style>
