<template>
  <CPagerBar
    v-if="pages.visible.value"
    ref="bar"
    sticky
    :pagination="pages.pagination.value"
    :per-page-options="PER_PAGE"
    :translations="{
      showingTotal: 'general.resourceList.pagination.showingTotal',
      recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
      prevPagination: $t('general.resourceList.pagination.prev'),
      nextPagination: $t('general.resourceList.pagination.next'),
    }"
    :data-test-id="`${testId}-pager`"
    @page-change="turn"
  />
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { nextTick, useTemplateRef } from 'vue'

// A register's pager: the sticky paging row at the foot of the register
// column, shown while the register holds more than one smallest page. `pages`
// is what useClientPages returns over the register's filtered list. Turning a
// page brings the register's top back into view.
const props = defineProps({
  pages: { type: Object, required: true },
  testId: { type: String, required: true },
})

const PER_PAGE = [20, 50, 100]

const { CPagerBar } = components
const bar = useTemplateRef('bar')

const turn = async change => {
  props.pages.onPageChange(change)
  await nextTick()
  bar.value?.$el?.parentElement?.scrollIntoView?.({ block: 'start' })
}
</script>
