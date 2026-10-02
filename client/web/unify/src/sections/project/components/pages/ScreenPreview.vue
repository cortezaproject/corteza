<template>
  <div class="flex flex-col gap-1.5">
    <div
      class="relative w-full rounded-lg border border-surface bg-surface overflow-hidden"
      :style="{ height: `${geometry.height}px` }"
      data-test-id="pgb-grid"
      :data-rows="geometry.rows"
    >
      <span
        v-for="n in 11"
        :key="n"
        class="absolute inset-y-0 border-l border-surface"
        :style="{ left: `${(n * 100) / 12}%` }"
      />
      <div
        v-for="c in geometry.cells"
        :key="c.blockID"
        class="absolute p-0.5"
        :style="{
          left: `${c.left}%`,
          width: `${c.width}%`,
          top: `${c.top}px`,
          height: `${c.height}px`,
        }"
        :data-test-id="`pgb-cell-${c.blockID}`"
        :data-kind="c.kind"
        :data-xywh="[c.x, c.y, c.w, c.h].join(',')"
        :data-lit="lits.length ? String(lit(c)) : undefined"
      >
        <div
          class="w-full h-full rounded-md border px-2 py-1.5 overflow-hidden flex flex-col gap-0.5"
          :class="[
            lit(c) ? [hue(spec(c.kind).hue).bg, hue(spec(c.kind).hue).border] : MUTED,
            lits.length && lit(c) ? LIT : '',
          ]"
        >
          <span
            class="flex items-center gap-1.5 text-xs font-bold"
            :class="lit(c) ? hue(spec(c.kind).hue).text : 'text-muted-color'"
            data-test-id="pgb-cell-label"
          >
            <i :class="spec(c.kind).icon" class="text-xs" />
            {{ c.kind }}
          </span>
          <span
            class="text-xs text-muted-color whitespace-normal break-words"
            data-test-id="pgb-cell-sub"
          >
            {{ subOf(c) }}
          </span>
        </div>
      </div>
    </div>
    <div class="flex justify-between px-0.5 text-xs text-muted-color" data-test-id="pgb-axis">
      <span>{{ $t('project.console.pages.builder.axisStart') }}</span>
      <span>12</span>
      <span>24</span>
      <span>36</span>
      <span>48</span>
    </div>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { blockSpec, previewGeometry } from '../../config/pages'

// A page's primary layout drawn to scale on the 48-column grid: one tile
// per placed block, named by its kind, with its title and width. With
// `highlight` (a block ID, or several), only those blocks are in colour.
const props = defineProps({
  // [{ blockID, kind, title, x, y, w, h }]
  placed: { type: Array, required: true },
  highlight: { type: [String, Array], default: '' },
})

const MUTED = 'bg-emphasis border-surface'
const LIT = ['ring-2 ring-inset', hue('purple').ring].join(' ')

const lits = computed(() => [props.highlight].flat().filter(Boolean))

const lit = c => !lits.value.length || lits.value.includes(c.blockID)

const { t } = useI18n()

const geometry = computed(() => previewGeometry(props.placed))

const spec = kind => blockSpec(kind)

const subOf = c =>
  [c.title, t('project.console.pages.builder.cols', { count: c.w }, c.w)]
    .filter(Boolean)
    .join(' · ')
</script>
