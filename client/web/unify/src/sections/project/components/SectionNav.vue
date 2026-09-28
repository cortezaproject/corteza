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
          class="w-full flex items-center gap-3 min-h-12 py-1 px-2 rounded-lg text-left transition-colors"
          :class="current === section.key ? 'bg-emphasis' : 'hover:bg-emphasis'"
          :data-test-id="`section-${section.key}`"
          @click="$emit('select', section.key)"
        >
          <span class="w-6 text-xs font-bold tabular-nums text-muted-color">
            {{ String(i + 1).padStart(2, '0') }}
          </span>
          <span class="w-9 h-9 rounded-lg grid place-items-center shrink-0" :class="tile(section)">
            <i :class="section.icon" />
          </span>
          <span class="text-base font-medium leading-tight text-color">
            {{ $t(section.labelKey) }}
          </span>
        </button>
        <div v-if="i < stage.sections.length - 1" class="h-3 ml-12 border-l border-surface" />
      </template>
    </template>

    <!-- Grouped, with counts -->
    <template v-else>
      <div v-for="group in groups" :key="group.key" class="mb-3">
        <div
          v-if="group.labelKey"
          class="px-2 pt-2 pb-1 text-xs font-bold tracking-widest uppercase text-muted-color"
        >
          {{ $t(group.labelKey) }}
        </div>
        <template v-for="(section, i) in group.sections" :key="section.key">
          <button
            type="button"
            class="w-full flex items-center gap-3 min-h-12 py-1 px-2 rounded-lg text-left transition-colors"
            :class="current === section.key ? 'bg-emphasis' : 'hover:bg-emphasis'"
            :data-test-id="`section-${section.key}`"
            @click="$emit('select', section.key)"
          >
            <span
              class="w-9 h-9 rounded-lg grid place-items-center shrink-0"
              :class="tile(section)"
            >
              <i :class="section.icon" />
            </span>
            <span class="flex-1 min-w-0 text-base font-medium leading-tight text-color">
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
          <div v-if="i < group.sections.length - 1" class="h-2 ml-6 border-l border-surface" />
        </template>
      </div>
    </template>
  </nav>
</template>

<script setup>
import { computed } from 'vue'
import { hue } from '../config/palette'

// Left section menu for one stage. Two shapes, chosen by `stage.nav`: the
// numbered steps most stages use, or grouped rows with count badges (Manage).
const props = defineProps({
  stage: { type: Object, required: true },
  current: { type: String, default: '' },
  counts: { type: Object, default: () => ({}) },
})

defineEmits(['select'])

const tile = section => {
  const h = hue(section.hue)
  return current(section) ? `${h.bg} ${h.text} ring-1 ${h.ring}` : `${h.bg} ${h.text}`
}
const current = section => props.current === section.key

const groups = computed(() =>
  (props.stage.groups || []).map(g => ({
    ...g,
    sections: props.stage.sections.filter(s => s.group === g.key),
  })),
)
</script>
