<template>
  <Button
    size="small"
    class="self-center"
    aria-haspopup="true"
    aria-controls="topbar-view-menu"
    data-test-id="topbar-view"
    @click="menu.toggle($event)"
  >
    <i class="pi pi-external-link" />
    <span>{{ $t('project.console.topbar.view') }}</span>
    <i class="pi pi-chevron-down text-xs" />
  </Button>
  <Menu id="topbar-view-menu" ref="menu" :model="items" popup>
    <template #item="{ item, props: itemProps }">
      <a
        v-bind="itemProps.action"
        :href="item.url"
        target="_blank"
        rel="noopener"
        class="flex items-center gap-2"
        :data-test-id="item.testId"
      >
        <i :class="item.icon" />
        <span>{{ item.label }}</span>
      </a>
    </template>
  </Menu>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

// The topbar's View menu: where the project runs, each opened in a new tab.
// Today that is the project's compose namespace.
const props = defineProps({
  namespaceHref: { type: String, default: '' },
})

const { t } = useI18n()
const menu = ref(null)

const items = computed(() => [
  {
    label: t('project.console.topbar.namespace'),
    icon: 'pi pi-server',
    url: props.namespaceHref || undefined,
    disabled: !props.namespaceHref,
    testId: 'topbar-view-namespace',
  },
])
</script>
