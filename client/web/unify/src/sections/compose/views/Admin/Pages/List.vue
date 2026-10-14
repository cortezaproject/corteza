<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('page.navigation.page') }}</span>
  </Teleport>

  <CViewContainer class="flex flex-col">
    <Card class="flex-1 overflow-auto min-w-0 w-full" :pt="{ body: { class: 'p-0' } }">
      <template #header>
        <!-- Header: Create + permissions on the left, search on the right -->
        <div class="flex items-center justify-between gap-3 p-3 border-b">
          <div class="flex items-center gap-2">
            <CRouterLinkButton
              v-if="namespace?.canCreatePage"
              :to="{ name: 'admin.pages.create' }"
              :label="$t('page.createLabel')"
              icon="pi pi-plus"
              size="small"
            />
            <CPermissionsButton
              v-if="namespace?.canGrant"
              v-tooltip.bottom="$t('general.label.permissions')"
              :resource="`corteza::compose:page/${namespace.namespaceID}/*`"
            />
          </div>

          <CInputSearch
            v-model="filterValue"
            :placeholder="$t('page.searchPlaceholder')"
            size="small"
            class="w-80"
          />
        </div>
      </template>

      <template #content>
        <div
          class="p-3 flex flex-col gap-2 [--page-tree-guide:var(--p-surface-300)] dark:[--page-tree-guide:var(--p-surface-600)]"
        >
          <p v-if="canDrag && treeNodes.length" class="text-xs text-muted-color">
            {{ $t('page.instructions') }}
          </p>

          <div v-if="shownNodes.length || shownHidden.length" ref="treeEl" class="relative">
            <PageTreeBranch
              v-if="shownNodes.length"
              :nodes="shownNodes"
              parent-id="0"
              :depth="0"
              root
              class="page-tree"
            />

            <!-- The pages the navigation leaves out, apart from the tree. While
                 a page is carried it is the place to drop it to hide it. -->
            <section
              v-if="shownHidden.length || drag"
              ref="hiddenEl"
              class="page-tree-hidden flex flex-col gap-3 transition-colors"
              :class="{
                'page-tree-hidden-droppable': drag,
                'page-tree-hidden-target': hideTarget,
              }"
              data-test-id="page-tree-hidden"
            >
              <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                <h3
                  class="m-0 text-xs font-semibold uppercase tracking-wide text-muted-color flex items-center gap-2"
                >
                  <span class="pi pi-eye-slash text-xs" aria-hidden="true" />
                  {{ $t('page.list.hiddenPages') }}
                  <span v-if="shownHidden.length" class="font-normal">
                    {{ shownHidden.length }}
                  </span>
                </h3>
                <span class="text-xs text-muted-color">
                  {{ $t('page.list.hiddenPagesHint') }}
                  <template v-if="canDrag">· {{ $t('page.list.dropToHide') }}</template>
                </span>
              </div>
              <PageTreeBranch
                v-if="shownHidden.length"
                :nodes="shownHidden"
                :parent-id="HIDDEN_PARENT"
                :depth="0"
                flat
              />
            </section>

            <PageTreeDragLayer :drag="drag" />
          </div>

          <div v-else-if="!loading" class="flex items-center justify-center h-32 text-muted-color">
            {{ treeNodes.length ? $t('general.label.noResults') : $t('page.noPages') }}
          </div>
        </div>
      </template>
    </Card>
  </CViewContainer>

  <!-- One popup shared by every node's actions button -->
  <Menu ref="actionsMenuRef" :model="currentMenuItems" popup>
    <template #item="{ item, props: menuProps }">
      <router-link v-if="item.route" v-slot="{ href, navigate }" :to="item.route" custom>
        <a v-ripple :href="href" v-bind="menuProps.action" @click="navigate">
          <span :class="item.icon" />
          <span class="ml-2">{{ item.label }}</span>
        </a>
      </router-link>
      <a v-else v-ripple v-bind="menuProps.action" :class="item.class">
        <span :class="item.icon" />
        <span class="ml-2">{{ item.label }}</span>
      </a>
    </template>
  </Menu>

  <!-- Make sub-page of… -->
  <Dialog
    :visible="!!moveUnder"
    :header="moveUnder ? $t('page.list.makeSubPageOfTitle', { page: moveUnder.page.title }) : ''"
    modal
    :style="{ width: '28rem' }"
    @update:visible="v => !v && (moveUnder = null)"
  >
    <CFormGroup v-if="moveUnder" :label="$t('page.list.parentPage')">
      <Select
        v-model="moveUnder.targetID"
        :options="moveUnder.targets"
        option-label="label"
        option-value="value"
        class="w-full"
        data-test-id="page-move-target"
      />
    </CFormGroup>
    <template #footer>
      <Button
        :label="$t('general.label.cancel')"
        severity="secondary"
        text
        size="small"
        @click="moveUnder = null"
      />
      <Button
        :label="$t('page.list.move')"
        icon="pi pi-check"
        size="small"
        data-test-id="page-move-confirm"
        @click="confirmMoveUnder"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { compose, NoID } from '@planetcrust/human-js'
import {
  components,
  useConfirmDelete,
  useModuleStore,
  usePageStore,
  usePermissions,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, provide, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import PageTreeBranch from './PageTreeBranch.vue'
import PageTreeDragLayer from './PageTreeDragLayer.vue'
import { HIDDEN_PARENT, findNode, usePageTreeDrag } from './usePageTreeDrag'

const { CInputSearch, CPermissionsButton, CRouterLinkButton, CViewContainer } = components
const { t } = useI18n()
const router = useRouter()
const $toast = inject('$toast')
const pageStore = usePageStore()
const moduleStore = useModuleStore()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()

const props = defineProps({
  namespace: {
    type: Object,
    required: true,
  },
})

const treeNodes = ref([])
const filterValue = ref('')
const loading = ref(false)

// A drop reorders the pages under a parent, which the backend answers with the
// namespace's page-create permission at the root level (onReorder) — without it
// no drop can land, so the tree is not draggable at all.
const canReorder = computed(() => !!props.namespace?.canCreatePage)

// A drop reorders the siblings it lands among, so a filtered tree is never
// draggable: it would reorder the pages the search hides.
const canDrag = computed(() => canReorder.value && !filterValue.value.trim())

// A page stays when its title matches, with everything beneath it; otherwise
// it stays only as the path down to a match.
function filterNodes(nodes, query) {
  return nodes.flatMap(node => {
    if (node.label.toLocaleLowerCase().includes(query)) return [node]
    const children = filterNodes(node.children || [], query)
    return children.length ? [{ ...node, children }] : []
  })
}

// The tree ignores a hidden page: it is left out and its sub-pages take its
// place, the same rule going on through them. The hidden pages themselves
// list flat, in tree order, with no sub-pages of their own.
function splitHidden(nodes, hidden) {
  return nodes.flatMap(node => {
    if (!node.data.visible) hidden.push({ ...node, children: [] })
    const children = splitHidden(node.children, hidden)
    return node.data.visible ? [{ ...node, children }] : children
  })
}

const split = computed(() => {
  const hidden = []
  const visible = splitHidden(treeNodes.value, hidden)
  return { visible, hidden }
})
const visibleNodes = computed(() => split.value.visible)
const hiddenNodes = computed(() => split.value.hidden)

const query = computed(() => filterValue.value.trim().toLocaleLowerCase())
const shownNodes = computed(() =>
  query.value ? filterNodes(visibleNodes.value, query.value) : visibleNodes.value,
)
const shownHidden = computed(() =>
  query.value ? filterNodes(hiddenNodes.value, query.value) : hiddenNodes.value,
)

const actionsMenuRef = ref()
const currentMenuItems = ref([])

function recordPageLabel(page) {
  const module = moduleStore.getByID(page.moduleID)
  return module?.name
    ? t('page.list.recordPageOf', { module: module.name })
    : t('page.list.recordPage')
}

function hasChildren(page) {
  return !!findNode(treeNodes.value, page.pageID)?.children?.length
}

function viewRoute(page) {
  return page.isRecordPage
    ? { name: 'page.record', params: { pageID: page.pageID, recordID: NoID } }
    : { name: 'page', params: { pageID: page.pageID } }
}

function actionItems(page) {
  const items = []
  const params = { pageID: page.pageID }

  if (page.canUpdatePage) {
    items.push(
      {
        label: t('general.label.pageBuilder'),
        icon: 'pi pi-wrench',
        route: { name: 'admin.pages.builder', params },
      },
      {
        label: t('page.list.settings'),
        icon: 'pi pi-cog',
        route: { name: 'admin.pages.edit', params },
      },
    )
  }

  items.push({ label: t('page.view'), icon: 'pi pi-eye', route: viewRoute(page) })

  if (props.namespace?.canCreatePage) {
    items.push({
      label: t('page.list.addSubPage'),
      icon: 'pi pi-plus',
      route: { name: 'admin.pages.create', query: { parent: page.pageID } },
    })
  }

  if (canReorder.value && moveTargets(page).length) {
    items.push({
      label: t('page.list.makeSubPageOf'),
      icon: 'pi pi-sitemap',
      command: () => openMoveUnder(page),
    })
  }

  if (props.namespace?.canGrant || page.canGrant) {
    const namespaceID = props.namespace.namespaceID
    const target = page.title || page.handle || page.pageID
    items.push({ separator: true })

    if (props.namespace?.canGrant) {
      items.push({
        label: t('page.list.pagePermissions'),
        icon: 'pi pi-lock',
        command: () =>
          openPermissions({
            title: target,
            target,
            resource: `corteza::compose:page/${namespaceID}/${page.pageID}`,
          }),
      })
    }

    if (page.canGrant) {
      items.push({
        label: t('page.list.layoutPermissions'),
        icon: 'pi pi-lock',
        command: () =>
          openPermissions({
            title: target,
            target,
            resource: `corteza::compose:page-layout/${namespaceID}/${page.pageID}/*`,
            allSpecific: true,
          }),
      })
    }
  }

  if (page.canDeletePage) {
    items.push({ separator: true })

    if (hasChildren(page)) {
      items.push(
        {
          label: t('page.list.deleteKeepSubPages'),
          icon: 'pi pi-trash',
          class: 'text-red-500',
          command: () => onConfirmDelete(page, 'rebase'),
        },
        {
          label: t('page.list.deleteWithSubPages'),
          icon: 'pi pi-trash',
          class: 'text-red-500',
          command: () => onConfirmDelete(page, 'cascade'),
        },
      )
    } else {
      items.push({
        label: t('general.label.delete'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => onConfirmDelete(page, 'abort'),
      })
    }
  }

  return items
}

function showActionsMenu(event, page) {
  currentMenuItems.value = actionItems(page)
  actionsMenuRef.value?.show(event, event.currentTarget)
}

function onConfirmDelete(page, strategy) {
  confirmDelete({
    message: t(
      strategy === 'cascade' ? 'page.list.deleteWithSubPagesConfirm' : 'page.edit.deleteConfirm',
    ),
    header: page.title || page.handle,
    onConfirm: () => handleDelete(page, strategy),
  })
}

async function handleDelete(page, strategy) {
  try {
    await pageStore.delete({
      namespaceID: props.namespace.namespaceID,
      pageID: page.pageID,
      strategy,
    })
    $toast.toastSuccess(t('notification.page.deleted'))
  } catch (e) {
    console.error('Failed to delete page:', e)
    $toast.toastErrorHandler(t('notification.page.deleteFailed'))(e)
  }
  await reloadTree()
}

// "Make sub-page of…": the pages this one may go under — not itself, nothing
// beneath it, and not the parent it already has. Top level counts as a
// parent.
const moveUnder = ref(null)

function moveTargets(page) {
  const out = []
  if (page.selfID !== NoID) out.push({ value: NoID, label: t('page.edit.noParent') })
  const walk = (nodes, depth) => {
    for (const node of nodes) {
      if (node.key === page.pageID) continue
      if (node.key !== page.selfID) {
        out.push({ value: node.key, label: `${'\u2003'.repeat(depth)}${node.label}` })
      }
      walk(node.children, depth + 1)
    }
  }
  walk(treeNodes.value, 0)
  return out
}

function openMoveUnder(page) {
  const targets = moveTargets(page)
  moveUnder.value = { page, targets, targetID: targets[0]?.value ?? NoID }
}

// The page goes last among its new siblings
async function confirmMoveUnder() {
  const { page, targetID } = moveUnder.value
  moveUnder.value = null
  const namespaceID = props.namespace.namespaceID
  const siblings =
    targetID === NoID ? treeNodes.value : findNode(treeNodes.value, targetID)?.children

  try {
    page.selfID = targetID
    page.namespaceID = namespaceID
    await pageStore.update(page)
    await pageStore.reorder({
      namespaceID,
      selfID: targetID,
      pageIDs: [...(siblings ?? []).map(n => n.key), page.pageID],
    })
    $toast.toastSuccess(t('page.list.moved'))
  } catch (e) {
    console.error('Failed to move page:', e)
    $toast.toastErrorHandler(t('page.pageMoveFailed'))(e)
  }
  await reloadAll()
}

// Convert the API page tree (recursive children) to keyed nodes
function toTreeNodes(pages) {
  if (!pages || !Array.isArray(pages)) return []

  return pages
    .sort((a, b) => (a.weight || 0) - (b.weight || 0))
    .map(p => {
      const page = new compose.Page(p)
      return {
        key: page.pageID,
        label: page.title || page.handle || page.pageID,
        data: page,
        children: toTreeNodes(p.children),
      }
    })
}

async function reloadTree() {
  const pages = await pageStore.loadTree({
    namespaceID: props.namespace.namespaceID,
  })
  treeNodes.value = toTreeNodes(pages)
}

onMounted(async () => {
  loading.value = true
  try {
    await reloadTree()
  } catch (e) {
    console.error('Failed to load page tree:', e)
    $toast.toastDanger(t('notification.page.listFailed'))
  } finally {
    loading.value = false
  }
})

// A click opens the builder, or the page itself for whoever may not change it
function onSelect(node) {
  const page = node?.data
  if (!page) return
  router.push(
    page.canUpdatePage
      ? { name: 'admin.pages.builder', params: { pageID: page.pageID } }
      : viewRoute(page),
  )
}

// A landing: the new parent when it changed, then the order of the level. A
// page dropped in the hidden section only leaves the navigation, keeping its
// parent; a hidden page landing in the tree is back in the navigation under
// the parent it landed on.
async function persistDrop(node, plan) {
  const namespaceID = props.namespace.namespaceID
  node.data.namespaceID = namespaceID
  if (plan.hide) {
    node.data.visible = false
    await pageStore.update(node.data)
    return
  }
  if (plan.show || node.data.selfID !== plan.parentKey) {
    node.data.selfID = plan.parentKey
    node.data.visible = true
    await pageStore.update(node.data)
  }
  await pageStore.reorder({ namespaceID, selfID: plan.parentKey, pageIDs: plan.pageIDs })
}

// The server's order either way: the new one after a save, and after a
// failure whatever it kept, rather than the drop it rejected. The flat list
// too, so the sidebar follows.
async function reloadAll() {
  try {
    await reloadTree()
    await pageStore.load({ namespaceID: props.namespace.namespaceID })
  } catch (e) {
    console.error('Failed to reload the page tree:', e)
    $toast.toastDanger(t('notification.page.listFailed'))
  }
}

// Carrying a page by its grip; see usePageTreeDrag
const pageTreeDrag = usePageTreeDrag({
  nodes: visibleNodes,
  persist: persistDrop,
  reload: reloadAll,
})
const { treeEl, hiddenEl, drag, carriedKey, targetKey, hideTarget, onGripDown } = pageTreeDrag

// What every level of the tree shares; the branch component reads it
provide('pageTree', {
  canDrag,
  carriedKey,
  targetKey,
  onGripDown,
  onSelect,
  actionItems,
  showActionsMenu,
  recordPageLabel,
})
</script>

<style scoped>
/* The hidden section sits under a rule below the tree. While a page is
 * carried it is boxed as a place to drop it, the box drawn out into the
 * body's padding so nothing inside moves, and it lights up like a target row
 * when the page is over it. */
.page-tree-hidden {
  margin-top: 1.25rem;
  padding-top: 1rem;
  border-top: 1px solid var(--p-content-border-color);
}

.page-tree-hidden-droppable {
  margin: 1.25rem -0.75rem 0;
  padding: 1rem 0.75rem 0.75rem;
  border: 1px dashed var(--page-tree-guide);
  border-radius: 0.375rem;
}

.page-tree-hidden-target {
  border-style: solid;
  border-color: var(--p-primary-color);
  box-shadow: inset 0 0 0 1px var(--p-primary-color);
  background: color-mix(in srgb, var(--p-primary-color) 8%, var(--p-content-background));
}
</style>
