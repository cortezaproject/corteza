<template>
  <nav
    class="w-72 shrink-0 bg-surface border border-surface rounded-xl p-2 overflow-auto"
    data-test-id="section-nav"
  >
    <!-- Numbered steps, in order -->
    <template v-if="stage.nav !== 'groups'">
      <template v-for="(section, i) in stage.sections" :key="section.key">
        <button
          type="button"
          class="w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-left transition-colors"
          :class="rowClass(section)"
          :data-test-id="`section-${section.key}`"
          :data-state="stepState(i)"
          @click="$emit('select', section.key)"
        >
          <span
            class="w-6 h-6 rounded-full grid place-items-center shrink-0 text-xs font-bold tabular-nums"
            :class="numberClass(i)"
          >
            {{ String(i + 1).padStart(2, '0') }}
          </span>
          <span
            class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
            :class="hue(section.hue).solid"
          >
            <i :class="section.icon" />
          </span>
          <span
            class="flex-1 min-w-0 text-base leading-tight text-color"
            :class="isCurrent(section) ? 'font-semibold' : 'font-medium'"
          >
            {{ $t(section.labelKey) }}
          </span>
        </button>
        <div
          v-if="i < stage.sections.length - 1"
          class="h-2.5 ml-6 border-l-2"
          :class="i < currentIndex ? 'border-teal-600' : 'border-surface'"
        />
        <div
          v-if="isCurrent(section) && section.subs?.length"
          class="mt-0.5 mb-1.5 ml-5 pl-2.5 border-l border-surface flex flex-col gap-0.5"
          :data-test-id="`section-subs-${section.key}`"
        >
          <button
            v-for="(sub, j) in section.subs"
            :key="sub.key"
            type="button"
            class="w-full flex items-center gap-2.5 py-1.5 px-2.5 rounded-md text-left text-sm transition-colors"
            :class="
              isCurrentSub(section, j, sub)
                ? 'bg-emphasis font-semibold text-color'
                : 'text-muted-color hover:bg-emphasis'
            "
            :aria-current="isCurrentSub(section, j, sub) ? 'page' : undefined"
            :data-test-id="`section-sub-${sub.key}`"
            @click="$emit('select-sub', sub.key)"
          >
            <i :class="sub.icon" class="text-xs" />
            {{ $t(sub.labelKey) }}
          </button>
        </div>
      </template>
    </template>

    <!-- Grouped, with counts -->
    <template v-else>
      <div v-for="group in groups" :key="group.key" class="mb-3">
        <div
          v-if="group.labelKey"
          class="px-3 pt-3 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
        >
          {{ $t(group.labelKey) }}
        </div>
        <template v-for="(section, i) in group.sections" :key="section.key">
          <button
            type="button"
            class="w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-left transition-colors"
            :class="rowClass(section)"
            :data-test-id="`section-${section.key}`"
            @click="$emit('select', section.key)"
          >
            <span
              class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
              :class="hue(section.hue).solid"
            >
              <i :class="section.icon" />
            </span>
            <span
              class="flex-1 min-w-0 text-base leading-tight text-color"
              :class="isCurrent(section) ? 'font-semibold' : 'font-medium'"
            >
              {{ $t(section.labelKey) }}
            </span>
            <span
              v-if="counts[section.key] != null"
              class="text-xs font-semibold rounded-full px-2 py-0.5 bg-emphasis text-muted-color"
              :data-test-id="`section-count-${section.key}`"
            >
              {{ counts[section.key] }}
            </span>
          </button>
          <div v-if="i < group.sections.length - 1" class="h-2.5 ml-6 border-l-2 border-surface" />
        </template>
      </div>
    </template>
  </nav>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed } from 'vue'

// Left section menu for one stage. Two shapes, chosen by `stage.nav`: the
// numbered steps most stages use, where steps above the current one read as
// passed, or grouped rows with count badges (Manage, Operations). Each row
// carries its section's solid hue tile. The current step lists its
// sub-items, if it has any, under itself.
const props = defineProps({
  stage: { type: Object, required: true },
  current: { type: String, default: '' },
  // The current section's sub-item; its first when empty.
  currentSub: { type: String, default: '' },
  counts: { type: Object, default: () => ({}) },
})

defineEmits(['select', 'select-sub'])

const isCurrent = section => props.current === section.key

const isCurrentSub = (section, i, sub) =>
  props.currentSub ? props.currentSub === sub.key : i === 0

const currentIndex = computed(() => props.stage.sections.findIndex(s => s.key === props.current))

const stepState = i =>
  i === currentIndex.value ? 'active' : i < currentIndex.value ? 'done' : 'ahead'

const rowClass = section =>
  isCurrent(section)
    ? 'bg-teal-50 border-teal-200 dark:bg-teal-950/30 dark:border-teal-800/60'
    : 'border-transparent hover:bg-emphasis'

const numberClass = i => {
  if (i === currentIndex.value) return 'bg-primary text-primary-contrast'
  if (i < currentIndex.value)
    return 'bg-teal-50 text-teal-700 dark:bg-teal-950/40 dark:text-teal-300'
  return 'bg-emphasis text-muted-color'
}

const groups = computed(() =>
  (props.stage.groups || []).map(g => ({
    ...g,
    sections: props.stage.sections.filter(s => s.group === g.key),
  })),
)
</script>
