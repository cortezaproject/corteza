<template>
  <template v-if="model.length">
    <Button
      icon="pi pi-ellipsis-v"
      severity="secondary"
      size="small"
      text
      aria-haspopup="true"
      :aria-expanded="open ? 'true' : 'false'"
      :aria-controls="`${testId}-menu`"
      :aria-label="label"
      :data-test-id="testId"
      @click.stop="menu?.toggle($event)"
      @keydown.stop
    />
    <Menu
      :id="`${testId}-menu`"
      ref="menu"
      :model="model"
      popup
      @show="open = true"
      @hide="open = false"
    >
      <template #item="{ item, props: itemProps }">
        <a
          v-bind="itemProps.action"
          class="flex items-center gap-2"
          :class="{ 'text-red-600 dark:text-red-400': item.danger }"
          :title="item.hint"
          :data-test-id="`${testId}-${item.key}`"
        >
          <i
            :class="[item.icon, item.danger ? '' : 'text-muted-color']"
            class="w-5 text-center"
            aria-hidden="true"
          />
          <span class="whitespace-normal break-words">{{ item.label }}</span>
        </a>
      </template>
    </Menu>
  </template>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import Button from 'primevue/button'
import Menu from 'primevue/menu'

// An item's ⋮ menu, for a register card's `menu` slot or a list row's last
// cell: a text button opening a popup of the item's actions. Danger items
// (Delete, Uninstall) come last, set apart by a rule; a `hint` shows on
// hover. A pick runs the item's `command` and is emitted by the item; nothing
// shows without items.
export interface ItemMenuItem {
  key: string
  label: string
  icon?: string
  danger?: boolean
  hint?: string
  command?: () => void
}

const props = withDefaults(
  defineProps<{
    items: ItemMenuItem[]
    label: string
    testId?: string
  }>(),
  { testId: 'item-menu' },
)

const emit = defineEmits<{ (e: 'select', item: ItemMenuItem): void }>()

const menu = ref<InstanceType<typeof Menu> | null>(null)
const open = ref(false)

const pick = (item: ItemMenuItem) => () => {
  item.command?.()
  emit('select', item)
}

const model = computed(() => {
  const plain = props.items.filter(i => !i.danger)
  const danger = props.items.filter(i => i.danger)
  const entry = (i: ItemMenuItem) => ({ ...i, command: pick(i) })
  return [
    ...plain.map(entry),
    ...(plain.length && danger.length ? [{ separator: true }] : []),
    ...danger.map(entry),
  ]
})
</script>
