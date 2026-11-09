<template>
  <component
    :is="sticky ? CPanel : 'div'"
    :flush="sticky || undefined"
    :class="{ 'sticky bottom-0 z-10 shadow-[0_-6px_16px_rgba(0,0,0,0.08)]': sticky }"
    data-testid="pager-bar"
  >
    <div class="flex items-center flex-wrap gap-2 px-3 py-2">
      <div class="flex items-center text-sm">
        <span v-if="!hideTotal" class="whitespace-nowrap" data-testid="pager-count">
          {{ count }}
        </span>

        <Divider layout="vertical" />

        <div v-if="!hidePerPageOption" class="flex items-center gap-2 whitespace-nowrap">
          <span>
            {{ translations.recordsPerPage }}
          </span>
          <CInputSelect
            :model-value="pagination.limit"
            :options="perPageOptions"
            hide-search
            size="small"
            class="w-24"
            data-testid="pager-per-page"
            @update:model-value="perPage"
          />
        </div>
      </div>

      <CPager
        class="ml-auto"
        :has-prev="!!pagination.prevPage"
        :has-next="!!pagination.nextPage"
        :prev-label="translations.prevPagination"
        :next-label="translations.nextPagination"
        @first="goTo()"
        @prev="goTo('prevPage')"
        @next="goTo('nextPage')"
      />
    </div>
  </component>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CPanel from '../card/CPanel.vue'
import CInputSelect from '../input/CInputSelect.vue'
import CPager from './CPager.vue'

/**
 * A list's paging row: what the page shows, the per-page select and
 * First / Previous / Next. `pagination` is { page, limit, prevPage, nextPage,
 * total }; without a total the count names only the rows on the page
 * (`rows`). With a total and a `showingTotal` translation the count is that
 * string ("21 – 40 of 64") on every page. `sticky` pins the row to the bottom
 * of the scrolling pane as a card of its own, settling in place under the
 * list's end. Emits `page-change` with { pageCursor, page, limit? }.
 */
const props = defineProps({
  pagination: {
    type: Object,
    default: () => ({}),
  },
  rows: {
    type: Number,
    default: 0,
  },
  perPageOptions: {
    type: Array,
    default: () => [10, 20, 50, 100],
  },
  hideTotal: {
    type: Boolean,
    default: false,
  },
  hidePerPageOption: {
    type: Boolean,
    default: false,
  },
  sticky: {
    type: Boolean,
    default: false,
  },
  translations: {
    type: Object,
    default: () => ({}),
  },
})

const emit = defineEmits(['page-change'])

const { t } = useI18n()

const count = computed(() => {
  let { total, limit = 10, page = 1 } = props.pagination
  const from = (page - 1) * limit + 1

  if (total === undefined) {
    if (!props.rows) return ''
    const to = from + props.rows - 1
    return props.translations.showingRange
      ? t(props.translations.showingRange, { from, to })
      : `${from}–${to}`
  }

  total = isNaN(total) ? 0 : total
  const to = limit > 0 ? Math.min(page * limit, total) : total
  if (props.translations.showingTotal) {
    return t(props.translations.showingTotal, { from: total ? from : 0, to, count: total })
  }

  const data = total === 1 ? props.translations.resourceSingle : props.translations.resourcePlural

  if (total > limit && props.translations.showingPagination) {
    return t(props.translations.showingPagination, { from, to, count: total, data })
  }

  if (total <= limit && props.translations.singlePluralPagination) {
    return t(props.translations.singlePluralPagination, { count: total, data }, total)
  }

  return `${from} - ${to} of ${total}`
})

const goTo = direction => {
  const { page = 1 } = props.pagination
  if (!direction) {
    emit('page-change', { pageCursor: '', page: 1 })
  } else if (direction === 'prevPage') {
    emit('page-change', { pageCursor: props.pagination.prevPage, page: page - 1 })
  } else {
    emit('page-change', { pageCursor: props.pagination.nextPage, page: page + 1 })
  }
}

const perPage = value => {
  emit('page-change', { pageCursor: '', page: 1, limit: value })
}
</script>
