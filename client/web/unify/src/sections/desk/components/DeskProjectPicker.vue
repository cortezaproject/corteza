<template>
  <InputGroup :class="narrow ? 'flex-1 min-w-0' : 'w-auto'" data-test-id="desk-project-group">
    <CInputSelect
      :model-value="modelValue || EVERY"
      :options="projectOptions"
      option-label="label"
      option-value="value"
      size="small"
      :hide-search="false"
      auto-filter-focus
      reset-filter-on-hide
      :filter-placeholder="$t(`${D}.filters.searchProjects`)"
      :show-clear="!!modelValue"
      :class="narrow ? 'flex-1 min-w-0' : 'w-auto min-w-48 max-w-[22rem]'"
      :aria-label="$t(`${D}.filters.project`)"
      data-test-id="desk-project"
      @update:model-value="$emit('update:modelValue', $event === EVERY ? '' : $event || '')"
    >
      <template #option="{ option }">
        <span class="flex items-center gap-2 min-w-0">
          <CIconTile :icon="option.icon" :hue="option.hue" :tile="option.tile" lift size="xs" />
          <span class="text-body">{{ option.label }}</span>
        </span>
      </template>
      <template #value="{ value }">
        <span v-if="optionOf(value)" class="flex items-center gap-2 min-w-0">
          <CIconTile
            :icon="optionOf(value).icon"
            :hue="optionOf(value).hue"
            :tile="optionOf(value).tile"
            size="xs"
          />
          <span
            :ref="watchClip"
            v-tooltip.bottom="pickedClipped ? optionOf(value).label : null"
            class="text-body min-w-0 overflow-hidden whitespace-nowrap"
            :class="{ 'desk-project-fade': pickedClipped }"
            :data-clipped="pickedClipped || undefined"
            data-test-id="desk-project-label"
          >
            {{ optionOf(value).label }}
          </span>
        </span>
      </template>
    </CInputSelect>
    <Button
      v-if="openTarget"
      v-tooltip.bottom="openTarget.title"
      as="router-link"
      :to="openTarget.to"
      size="small"
      severity="secondary"
      variant="outlined"
      :aria-label="openTarget.title"
      target="_blank"
      rel="noopener"
      data-test-id="desk-open-project"
    >
      <i class="pi pi-external-link text-xs" />
    </Button>
  </InputGroup>
</template>

<script setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { components, resourceKind } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { projectColor, projectIcon, projectName } from '../../project/config/projects'
import { useConsoleStore } from '../../project/stores/console'

const { CIconTile, CInputSelect } = components

// The Service Desk's project picker: every project the viewer may see, by its
// chain's root, A–Z, each in its own icon and colour, or none picked; with a
// button opening the picked one when `openTarget` names where.
defineProps({
  // The picked project's root; empty for every project.
  modelValue: { type: String, default: '' },
  openTarget: { type: Object, default: null },
  narrow: { type: Boolean, default: false },
})

defineEmits(['update:modelValue'])

const D = 'project.console.desk'
// No project picked, as the select shows it: an empty value shows blank.
const EVERY = '*'

const { t, locale } = useI18n()
const store = useConsoleStore()

const chains = computed(() =>
  store.heads
    .map(p => ({
      root: store.rootOf(p),
      name: projectName(p, t),
      icon: projectIcon(p),
      hue: projectColor(p),
    }))
    .sort((a, b) =>
      a.name.localeCompare(b.name, locale.value, { sensitivity: 'base', numeric: true }),
    ),
)

const projectOptions = computed(() => [
  {
    value: EVERY,
    label: t(`${D}.filters.allProjects`),
    icon: resourceKind('system:project').icon,
    hue: resourceKind('system:project').hue,
    tile: 'soft',
  },
  ...chains.value.map(c => ({ value: c.root, label: c.name, icon: c.icon, hue: c.hue })),
])
const optionOf = value => projectOptions.value.find(o => o.value === value)

// Whether the picked name is cut off by the picker's width: one line, its end
// fading out and the whole name in a tooltip.
const pickedClipped = ref(false)
let clipObserver = null
let clipEl = null
const measureClip = () => {
  pickedClipped.value = !!clipEl && clipEl.scrollWidth > clipEl.clientWidth + 1
}
const watchClip = el => {
  if (el === clipEl) return
  clipObserver?.disconnect()
  clipEl = el || null
  if (!clipEl) return (pickedClipped.value = false)
  clipObserver = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(measureClip)
  clipObserver?.observe(clipEl)
  measureClip()
}
onBeforeUnmount(() => clipObserver?.disconnect())
</script>

<style scoped>
.desk-project-fade {
  mask-image: linear-gradient(to right, #000 calc(100% - 2.5rem), transparent);
}
</style>
