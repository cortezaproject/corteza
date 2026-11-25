<template>
  <template v-if="flat.length">
    <!-- nowrap: the topbar title wraps its text, which would stack an
         icon-only button's spacer into a tall column -->
    <Button
      v-tooltip.bottom="{ value: buttonLabel, showDelay: 500 }"
      icon="pi pi-ellipsis-v"
      severity="secondary"
      size="small"
      :text="card"
      :loading="preparing"
      :class="card ? '' : 'more-menu whitespace-nowrap'"
      aria-haspopup="true"
      :aria-expanded="open ? 'true' : 'false'"
      :aria-controls="`${testId}-menu`"
      :aria-label="buttonLabel"
      :data-test-id="testId"
      @click="toggle"
    />
    <Menu
      :id="`${testId}-menu`"
      ref="menu"
      :model="flat"
      popup
      @show="open = true"
      @hide="open = false"
    >
      <template #item="{ item, props: itemProps }">
        <a
          v-bind="itemProps.action"
          class="flex items-center gap-2"
          :class="{ 'text-red-600 dark:text-red-400': item.danger }"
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

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

// A project version's ⋮ More options menu: the groups moreMenuItems gives,
// separated by rules. A pick is emitted by the item's key; nothing shows
// while every group is empty. The topbar's sits after the version picker in
// its fill; a `card` one is a text button in a register card's corner.
// `prepare` runs before the menu opens, to load what its groups read.
const props = defineProps({
  groups: { type: Array, required: true },
  testId: { type: String, default: 'topbar-more' },
  card: { type: Boolean, default: false },
  label: { type: String, default: '' },
  prepare: { type: Function, default: null },
})

const emit = defineEmits(['select'])

const { t } = useI18n()
const menu = ref(null)
const open = ref(false)
const preparing = ref(false)

const buttonLabel = computed(() => props.label || t('project.console.topbar.more'))

const toggle = async event => {
  if (open.value || !props.prepare) return menu.value?.toggle(event)
  const target = event.currentTarget
  preparing.value = true
  try {
    await props.prepare()
  } finally {
    preparing.value = false
  }
  menu.value?.show(event, target)
}

const labelOf = item => {
  if (item.key === 'export') return t('project.console.version.export', { version: item.version })
  if (item.key === 'delete')
    return item.project
      ? t('project.console.version.deleteProject')
      : t('project.console.version.delete', { version: item.version })
  if (item.key === 'permissions') return t('project.console.topbar.permissions')
  return t(item.labelKey)
}

const flat = computed(() =>
  props.groups.flatMap((group, i) => [
    ...(i ? [{ separator: true }] : []),
    ...group.map(item => ({ ...item, label: labelOf(item), command: () => emit('select', item) })),
  ]),
)
</script>

<style scoped>
/* The version picker's fill and border, so the two read as one row of
   controls. */
.more-menu {
  background: var(--p-content-background);
  border-color: var(--p-content-border-color);
  color: var(--p-text-color);
}
.more-menu:not(:disabled):hover {
  background: var(--p-content-hover-background);
  border-color: var(--p-content-border-color);
  color: var(--p-text-color);
}
</style>
