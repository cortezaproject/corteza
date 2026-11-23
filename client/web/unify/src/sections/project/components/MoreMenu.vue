<template>
  <template v-if="flat.length">
    <Button
      icon="pi pi-ellipsis-h"
      severity="secondary"
      variant="text"
      size="small"
      class="self-center"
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
          :data-test-id="`topbar-more-${item.key}`"
        >
          <i :class="item.icon" class="w-5 text-center text-muted-color" aria-hidden="true" />
          <span class="whitespace-normal break-words">{{ item.label }}</span>
        </a>
      </template>
    </Menu>
  </template>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

// The topbar's ⋯ More options menu, left of Operations: the groups
// moreMenuItems gives, separated by rules. A pick is emitted by the item's
// key; nothing shows while every group is empty.
const props = defineProps({
  groups: { type: Array, required: true },
})

const emit = defineEmits(['select'])

const { t } = useI18n()
const menu = ref(null)

const labelOf = item =>
  item.key === 'export'
    ? t('project.console.version.export', { version: item.version })
    : item.key === 'permissions'
      ? t('project.console.topbar.permissions')
      : t(item.labelKey)

const flat = computed(() =>
  props.groups.flatMap((group, i) => [
    ...(i ? [{ separator: true }] : []),
    ...group.map(item => ({ ...item, label: labelOf(item), command: () => emit('select', item) })),
  ]),
)
</script>
