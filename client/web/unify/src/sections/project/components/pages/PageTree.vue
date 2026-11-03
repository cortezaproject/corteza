<template>
  <div ref="treeEl" class="page-tree-host relative" data-test-id="pg-tree-nodes">
    <PageTreeMenu
      :nodes="nodes"
      :title="$t(`${BASE}.menuPages`)"
      :hint="hint"
      :empty-label="$t(`${BASE}.emptyMenu`)"
      :empty-hint="$t(`${BASE}.emptyMenuHint`)"
      :none-label="$t(`${BASE}.emptyMenu`)"
      :target="rootTarget"
      data-test-id="pg-menu"
    />
    <PageTreeHidden
      :ref="setHiddenEl"
      :nodes="hidden"
      :carrying="!!drag"
      :target="hideTarget"
      :hint="$t(`${BASE}.hiddenHint`)"
      :drop-hint="$t(`${BASE}.dropToHide`)"
      :empty-hint="$t(`${BASE}.hiddenEmpty`)"
      :none-label="$t(`${BASE}.hiddenNone`)"
    />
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
import PageTreeDragLayer from '../../../compose/views/Admin/Pages/PageTreeDragLayer.vue'
import PageTreeHidden from '../../../compose/views/Admin/Pages/PageTreeHidden.vue'
import PageTreeMenu from '../../../compose/views/Admin/Pages/PageTreeMenu.vue'
import { splitHidden, usePageTreeDrag } from '../../../compose/views/Admin/Pages/usePageTreeDrag'
import { composeTreeNodes } from '../../config/pages'

// The Page tree, in the two cards Compose's page tree draws: the pages in
// the menu, and the pages it leaves out below them: a row opens the page here; its
// actions open it in Compose's page builder (new tab) and, on the draft,
// show or hide it in the menu. When `draggable`, a page is carried by its
// grip as in Compose's page tree, into the hidden section to hide it or out
// of it to show it; `persist(node, plan)` saves where it lands and
// `reload()` reads the pages back, after a failure too.
const props = defineProps({
  // buildTree() output
  tree: { type: Array, required: true },
  // the project version whose own labels the rows show next to the global ones
  projectID: { type: [String, Number], default: '' },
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
  // what a click and a drag do, under the menu card's title
  hint: { type: String, default: '' },
})

const emit = defineEmits(['select', 'toggle-visible'])

const BASE = 'project.console.pages.tree'

const { t } = useI18n()
const router = useRouter()

const split = computed(() => splitHidden(composeTreeNodes(props.tree)))
const nodes = computed(() => split.value.visible)
const hidden = computed(() => split.value.hidden)

const { treeEl, hiddenEl, drag, carriedKey, targetKey, hideTarget, rootTarget, onGripDown } =
  usePageTreeDrag({
    nodes,
    persist: (node, plan) => props.persist(node, plan),
    reload: () => props.reload(),
  })
// The section's element, from the component the template renders
const setHiddenEl = c => (hiddenEl.value = c?.$el ?? c ?? null)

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
  projectID: computed(() => props.projectID),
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
})
</script>

<style scoped>
/* The guide lines Compose's branch draws between rows */
.page-tree-host {
  --page-tree-guide: var(--p-content-border-color);
  display: flex;
  flex-direction: column;
  gap: 1rem;
  width: 100%;
}
</style>
