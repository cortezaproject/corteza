<template>
  <div class="flex flex-col gap-4 p-3">
    <div>
      <h5 class="flex items-center gap-2 font-semibold text-primary mb-2">
        {{ $t('help.basic-controls-label') }}
        <i class="pi pi-mouse" />
      </h5>
      <DataTable
        :value="basicControls"
        :show-headers="false"
        class="border border-surface rounded-border"
      >
        <Column field="action" />
        <Column field="shortcut">
          <template #body="{ data }">
            <CKeysText :text="data.shortcut" />
          </template>
        </Column>
      </DataTable>
    </div>

    <div>
      <h5 class="flex items-center gap-2 font-semibold text-primary mb-2">
        {{ $t('help.keyboard-shortcuts-label') }}
        <i class="pi pi-th-large" />
      </h5>
      <DataTable
        :value="keyboardShortcuts"
        :show-headers="false"
        class="border border-surface rounded-border"
      >
        <Column field="action" />
        <Column field="shortcut">
          <template #body="{ data }">
            <CKeysText :text="data.shortcut" />
          </template>
        </Column>
      </DataTable>
    </div>
  </div>
</template>

<script>
import { components } from '@planetcrust/human-vue'

const BASIC = [
  ['select', 'left-click.label'],
  ['select-multiple', 'left-click.drag'],
  ['deselect', 'left-click.background'],
  ['pan', 'pan'],
  ['zoom-in/out', 'zoom'],
]

const SHORTCUTS = [
  'select-all',
  'add-selection',
  'delete-selected-elements',
  'reset-view-to-start-point',
  'undo',
  'redo',
  'cut',
  'copy',
  'paste',
  'save',
  'nudge',
  'hide-guides',
  'show-help',
]

export default {
  components: { CKeysText: components.CKeysText },

  computed: {
    basicControls() {
      return BASIC.map(([action, shortcut]) => ({
        action: this.$t(`help.basic-controls.action.${action}`),
        shortcut: this.$t(`help.basic-controls.shortcut.${shortcut}`),
      }))
    },

    keyboardShortcuts() {
      return SHORTCUTS.map(name => ({
        action: this.$t(`help.keyboard-shortcuts.action.${name}`),
        shortcut: this.$t(`help.keyboard-shortcuts.shortcut.${name}`),
      }))
    },
  },
}
</script>
