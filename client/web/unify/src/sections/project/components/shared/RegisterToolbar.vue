<template>
  <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
    <div
      class="flex flex-col gap-2"
      :class="{ 'border-t border-surface px-3 py-3 lg:px-5': paneToolbar }"
      :data-test-id="`${testId}-toolbar`"
    >
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div
          class="w-full sm:w-auto sm:shrink-0 min-w-0 max-w-full"
          :data-test-id="`${testId}-toolbar-actions`"
        >
          <div class="flex flex-wrap gap-2">
            <slot name="actions" />
          </div>
        </div>
        <div
          v-if="searchable"
          class="w-full sm:w-auto sm:min-w-80 flex-1 flex flex-wrap items-center justify-end gap-2"
          :data-test-id="`${testId}-toolbar-tools`"
        >
          <div v-for="f in quick" :key="f.key" class="w-full sm:w-auto max-w-full overflow-x-auto">
            <CSegmented
              :model-value="filter[f.key] || ''"
              :options="quickChoices(f)"
              :aria-label="f.label"
              :test-id="`${testId}-filter-${f.key}`"
              @update:model-value="set(f.key, $event)"
            />
          </div>
          <div v-if="popover.length" class="flex min-w-0">
            <Button
              :label="$t('general.filter.label')"
              icon="pi pi-filter"
              severity="secondary"
              size="small"
              outlined
              :data-test-id="`${testId}-filter`"
              @click="panel.toggle($event)"
            />
          </div>
          <slot name="tools" />
          <CInputSearch
            :model-value="query"
            :placeholder="searchPlaceholder"
            size="small"
            class="flex-1 min-w-0 max-w-xl"
            :data-test-id="`${testId}-search`"
            @update:model-value="$emit('update:query', $event)"
          />
        </div>
      </div>

      <div
        v-if="searchable && chips.length"
        class="flex items-center flex-wrap gap-2"
        :data-test-id="`${testId}-chips`"
      >
        <Chip
          v-for="chip in chips"
          :key="chip.key"
          removable
          class="text-sm rounded-border"
          :data-test-id="`${testId}-chip-${chip.key}`"
          @remove="clear([chip.key])"
        >
          <span class="font-semibold text-primary">{{ chip.label }}</span>
          <span>{{ chip.value }}</span>
        </Chip>
        <Button
          v-if="chips.length"
          :label="$t('general.resourceList.filter.reset')"
          icon="pi pi-filter-slash"
          severity="secondary"
          text
          size="small"
          :data-test-id="`${testId}-reset`"
          @click="clear(chips.map(c => c.key))"
        />
      </div>

      <Popover ref="panel">
        <div class="flex flex-col gap-4 p-2 w-72" :data-test-id="`${testId}-filter-panel`">
          <CFormGroup
            v-for="f in popover"
            :key="f.key"
            :label="f.label"
            :input-id="`${testId}-filter-${f.key}`"
          >
            <CInputChoices
              v-if="f.multiple && f.checkbox"
              :model-value="filter[f.key] || []"
              :options="testedOptions(f, f.options)"
              multiple
              :input-id="`${testId}-filter-${f.key}`"
              :data-test-id="`${testId}-filter-${f.key}`"
              @update:model-value="set(f.key, $event)"
            >
              <template #option="{ option }">
                <IconLabel :icon="option.icon" :label="option.label" :count="option.count" />
              </template>
            </CInputChoices>
            <CInputSelect
              v-else-if="f.multiple"
              multiple
              :model-value="filter[f.key]"
              :input-id="`${testId}-filter-${f.key}`"
              :options="f.options"
              option-label="label"
              option-value="value"
              :placeholder="f.all"
              :hide-search="!f.filter"
              display="comma"
              size="small"
              class="w-full"
              :data-test-id="`${testId}-filter-${f.key}`"
              @update:model-value="set(f.key, $event)"
            />
            <CInputChoices
              v-else-if="f.radio"
              :model-value="filter[f.key] || RADIO_ALL"
              :options="testedOptions(f, radioChoices(f), RADIO_ALL)"
              :input-id="`${testId}-filter-${f.key}`"
              :data-test-id="`${testId}-filter-${f.key}`"
              @update:model-value="set(f.key, $event === RADIO_ALL ? '' : $event)"
            >
              <template #option="{ option }">
                <IconLabel :icon="option.icon" :label="option.label" :count="option.count" />
              </template>
            </CInputChoices>
            <DatePicker
              v-else-if="f.date"
              :model-value="filter[f.key] ? new Date(`${filter[f.key]}T00:00:00`) : null"
              :input-id="`${testId}-filter-${f.key}`"
              :placeholder="f.all"
              show-icon
              show-button-bar
              fluid
              size="small"
              :data-test-id="`${testId}-filter-${f.key}`"
              @update:model-value="set(f.key, $event ? dayOf($event) : '')"
            />
            <IconSelect
              v-else
              :model-value="filter[f.key]"
              :input-id="`${testId}-filter-${f.key}`"
              :options="f.options"
              :placeholder="f.all"
              show-clear
              size="small"
              class="w-full"
              :data-test-id="`${testId}-filter-${f.key}`"
              @update:model-value="set(f.key, $event)"
            />
          </CFormGroup>
        </div>
      </Popover>
    </div>
  </Teleport>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { clearKeys, dayOf, filterChips } from '../../config/registerFilters'
import IconLabel from './IconLabel.vue'
import IconSelect from './IconSelect.vue'

// A register's toolbar in the list idiom: create actions on the left; the
// Filter popover, any `tools` (a refresh) and the search on the right; the
// set filters as removable chips underneath, with Reset, on a row that exists
// only while a filter is set. A spec marked `quick` is a segmented switch
// beside the Filter button instead: All, when it names one, and its options,
// without counts; never a chip, and left alone by Reset. `filters` are specs as
// config/registerFilters.js describes; an option shows its `icon` and
// `count` when it has them. A radio spec lists its `all` choice, then its
// options; a multiple `checkbox` spec lists its options as checkboxes, and a
// multiple `filter` spec searches its list; a `date` spec picks a day. Below
// sm the actions and the tools take a row each. With nothing to search
// (`searchable` off) it is the actions alone. Inside the project shell it
// renders into the pane's header card, so it stays put while the register
// scrolls.
const paneToolbar = inject('projectPaneToolbar', null)

const props = defineProps({
  filters: { type: Array, default: () => [] },
  filter: { type: Object, default: () => ({}) },
  query: { type: String, default: '' },
  searchPlaceholder: { type: String, default: '' },
  testId: { type: String, required: true },
  searchable: { type: Boolean, default: true },
})

const emit = defineEmits(['update:filter', 'update:query'])

const { CInputSearch, CInputSelect, CSegmented } = components

const panel = ref(null)

const quick = computed(() => props.filters.filter(f => f.quick))
const popover = computed(() => props.filters.filter(f => !f.quick))

const chips = computed(() => filterChips(popover.value, props.filter))

// A radio spec's choices: `all` as the unset value, then its options.
const radioChoices = spec => [
  { value: '', label: spec.all, icon: spec.allIcon, count: spec.allCount },
  ...spec.options,
]

// A quick spec's choices: All when it names one, then its options, uncounted.
const quickChoices = spec =>
  (spec.all ? radioChoices(spec) : spec.options).map(({ count: _count, ...o }) => o)

// The `all` radio's value: PrimeVue drops an empty string as a radio's
// initial model, which would leave `all` unchecked when the panel opens.
const RADIO_ALL = '*'

// A filter's options, each tagged with the test id of its row; an empty value
// stands for every item and is tagged "all".
const testedOptions = (f, options, empty = '') =>
  options.map(o => ({
    ...o,
    value: o.value || empty,
    testId: `${props.testId}-filter-${f.key}-${o.value || 'all'}`,
  }))

const set = (key, value) => emit('update:filter', { ...props.filter, [key]: value ?? '' })

const clear = keys => emit('update:filter', clearKeys(popover.value, props.filter, keys))
</script>
