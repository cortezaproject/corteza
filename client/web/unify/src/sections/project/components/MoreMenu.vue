<template>
  <template v-if="flat.length">
    <!-- nowrap: the topbar title wraps its text, which would stack an
         icon-only button's spacer into a tall column -->
    <Button
      icon="pi pi-ellipsis-v"
      severity="secondary"
      size="small"
      class="more-menu whitespace-nowrap"
      aria-haspopup="true"
      aria-controls="topbar-more-menu"
      :aria-label="$t('project.console.topbar.more')"
      v-tooltip.bottom="{ value: $t('project.console.topbar.more'), showDelay: 500 }"
      data-test-id="topbar-more"
      @click="menu.toggle($event)"
    />
    <Menu id="topbar-more-menu" ref="menu" :model="flat" popup>
      <template #item="{ item, props: itemProps }">
        <a
          v-bind="itemProps.action"
          class="flex items-center gap-2"
          :class="{ 'text-red-600 dark:text-red-400': item.danger }"
          :data-test-id="`topbar-more-${item.key}`"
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

// The topbar's ⋮ More options menu, after the version picker: the groups
// moreMenuItems gives, separated by rules. A pick is emitted by the item's
// key; nothing shows while every group is empty.
const props = defineProps({
  groups: { type: Array, required: true },
})

const emit = defineEmits(['select'])

const { t } = useI18n()
const menu = ref(null)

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
