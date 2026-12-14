<template>
  <CPageHeader
    :title="title"
    :description="description"
    :icon="icon"
    :hue="hue"
    :resource="icon ? resource : ''"
    :bare="bare"
    :back="backTo ? backLabel || $t('general.label.back') : ''"
    back-test-id="editor-back"
    data-editor-toolbar
    @back="onBack"
  >
    <template v-if="$slots.tile" #tile>
      <slot name="tile" />
    </template>
    <template v-if="$slots.description || description" #description>
      <slot name="description">
        <CMarkdownLine :source="description" />
      </slot>
    </template>
    <template
      v-if="
        filled($slots.status) ||
        (!!savedAt && !dirty) ||
        filled($slots.save) ||
        !!menuItems.length ||
        (!inBand() && actionCount() > 0)
      "
      #actions
    >
      <slot name="status" />
      <div
        v-if="!inBand() && actionCount() > 0"
        class="flex flex-wrap items-center gap-2"
        data-toolbar-part="end"
      >
        <slot />
        <slot name="end" />
      </div>
      <CSavedAt :at="savedAt" :dirty="dirty" />
      <div
        v-if="filled($slots.save)"
        class="flex flex-wrap items-center gap-2"
        data-toolbar-part="save"
      >
        <slot name="save" />
      </div>
      <CItemMenu
        v-if="menuItems.length"
        :items="menuItems"
        :label="menuLabel || $t('general.label.actions')"
        test-id="editor-menu"
      />
    </template>
    <template v-if="inBand()" #toolbar>
      <div
        class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 w-full border-t border-surface"
        data-toolbar-part="band"
      >
        <div class="flex flex-wrap items-center gap-2" data-toolbar-part="start">
          <slot />
          <CManualScriptButtons
            v-if="scriptButtons.length"
            :resource-type="scripts!.resourceType"
            :ui-page="scripts!.uiPage"
            :ui-slot="scripts!.uiSlot || 'toolbar'"
            @click="emit('script', $event)"
          />
        </div>
        <div
          v-if="filled($slots.end)"
          class="ms-auto flex flex-wrap items-center gap-2"
          data-toolbar-part="end"
        >
          <slot name="end" />
        </div>
      </div>
    </template>
  </CPageHeader>
</template>

<script setup lang="ts">
import {
  Comment,
  Fragment,
  Text,
  computed,
  getCurrentInstance,
  inject,
  useSlots,
  type Slot,
  type VNode,
} from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirmDelete } from '../../composables/useConfirmDelete'
import { PermissionsKey, type PermissionDialogOptions } from '../../composables/usePermissions'
import type { RouteLocationRaw } from 'vue-router'
import CPageHeader from '../page/CPageHeader.vue'
import CMarkdownLine from '../CMarkdownLine.vue'
import CItemMenu from '../card/CItemMenu.vue'
import CSavedAt from './CSavedAt.vue'
import CManualScriptButtons from '../corredor/CManualScriptButtons.vue'
import type { ItemMenuItem } from '../card/itemMenu'

// The card an editor opens with, above its sections: pass it in the `toolbar`
// slot of CEditorSections so it stays put while they scroll. It is a
// CPageHeader: with `backTo`, an arrow back to where the editor was opened
// from (`true` leaves the going to the `back` handler); the resource's tile
// (`#tile`, else its own `icon`, on its `hue` or the `resource` kind's, or
// alone when `bare`; none when it has no icon of its own); its
// name as `title` and its `description` as one Markdown line under it; and at
// its top right the resource's status (`#status`), the time of the last save
// (`savedAt`, hidden while `dirty`), `#save` and the item's ⋮ (menuItems).
// The actions only this kind of item has go in the default slot and `#end`:
// up to two sit in the top row before Save; with more, or with the buttons
// of Corredor scripts (`scripts`, emitting `script`), they go in a band
// beneath, the default slot on the left and `#end` on the right.
const props = defineProps<{
  title?: string
  description?: string
  icon?: string
  hue?: string
  resource?: string
  bare?: boolean
  backTo?: RouteLocationRaw | boolean
  backLabel?: string
  savedAt?: Date | null
  dirty?: boolean
  menu?: ItemMenuItem[]
  menuLabel?: string
  copy?: { label: string } | null
  exportable?: boolean
  permissions?: PermissionDialogOptions | null
  remove?: { label: string; message?: string; header?: string; ask?: boolean } | null
  beforeRemove?: () => boolean | Promise<boolean>
  scripts?: { resourceType: string; uiPage: string; uiSlot?: string } | null
}>()

const emit = defineEmits<{
  back: []
  copy: []
  export: []
  remove: []
  script: [button: unknown]
}>()

const router = getCurrentInstance()?.appContext.config.globalProperties.$router
const { t } = useI18n()
const permissionsDialog = inject(PermissionsKey, null)
// An app without PrimeVue's ConfirmationService draws no Delete in the ⋮.
const confirmDelete = (() => {
  try {
    return useConfirmDelete().confirmDelete
  } catch {
    return null
  }
})()
const uiHooks = inject<{ Find: (..._args: unknown[]) => unknown[] } | null>('$UIHooks', null)

const scriptButtons = computed(() =>
  props.scripts && uiHooks
    ? uiHooks.Find(
        props.scripts.resourceType,
        props.scripts.uiPage,
        props.scripts.uiSlot || 'toolbar',
        'admin',
      ) || []
    : [],
)

// The ⋮ holds what every kind of item shares: a copy of the item (`copy`,
// emitting `copy`), its export (`exportable`, emitting `export`), any other
// `menu` items, its permissions (`permissions`, the dialog's options) and,
// last, its deletion (`remove`, asked first, then emitting `remove`).
const menuItems = computed<ItemMenuItem[]>(() => [
  ...(props.copy
    ? [{ key: 'copy', label: props.copy.label, icon: 'pi pi-copy', command: () => emit('copy') }]
    : []),
  ...(props.exportable
    ? [
        {
          key: 'export',
          label: t('general.export'),
          icon: 'pi pi-download',
          command: () => emit('export'),
        },
      ]
    : []),
  ...(props.menu || []),
  ...(props.permissions && permissionsDialog
    ? [
        {
          key: 'permissions',
          label: t('general.label.permissions'),
          icon: 'pi pi-lock',
          command: () => permissionsDialog.open(props.permissions as PermissionDialogOptions),
        },
      ]
    : []),
  ...(props.remove && (confirmDelete || props.remove.ask === false)
    ? [
        {
          key: 'delete',
          label: props.remove.label,
          icon: 'pi pi-trash',
          danger: true,
          command: () => askRemove(),
        },
      ]
    : []),
])

// `beforeRemove` may stop a deletion before it is asked, such as one the item
// cannot take yet; `ask: false` leaves the asking to the editor.
async function askRemove() {
  const remove = props.remove
  if (!remove) return
  if (props.beforeRemove && !(await props.beforeRemove())) return
  if (remove.ask === false) return emit('remove')
  confirmDelete?.({
    message: remove.message || remove.label,
    header: remove.header || remove.label,
    onConfirm: () => emit('remove'),
  })
}

function onBack() {
  emit('back')
  if (props.backTo && typeof props.backTo !== 'boolean') router?.push(props.backTo)
}

const slots = useSlots()

// How many things a slot draws: what a v-if left out counts for nothing.
function count(nodes: VNode[]): number {
  return nodes.reduce((n, node) => {
    if (node.type === Comment) return n
    if (node.type === Text) return n + (String(node.children ?? '').trim() ? 1 : 0)
    if (node.type === Fragment) return n + count((node.children as VNode[]) || [])
    return n + 1
  }, 0)
}

function filled(slot?: Slot): boolean {
  return !!slot && count(slot()) > 0
}

function actionCount(): number {
  return (slots.default ? count(slots.default()) : 0) + (slots.end ? count(slots.end()) : 0)
}

function inBand(): boolean {
  return scriptButtons.value.length > 0 || actionCount() > 2
}
</script>
