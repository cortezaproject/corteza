<template>
  <CPanel data-test-id="comply-regulators">
    <div class="flex flex-col gap-2.5">
      <div class="flex flex-wrap items-center gap-2" role="group" :aria-label="w(`band.title`)">
        <span class="text-xs font-bold uppercase tracking-wider text-muted-color me-1">
          {{ w(`band.title`) }}
        </span>
        <button
          type="button"
          :class="[CHIP, !modelValue ? ON : OFF]"
          :aria-pressed="!modelValue"
          data-test-id="comply-regulator-all"
          @click="$emit('update:modelValue', '')"
        >
          {{ w(`band.all`, { count: regulators.length }) }}
        </button>
        <button
          v-for="r in regulators"
          :key="r.key"
          type="button"
          :class="[CHIP, modelValue === r.key ? ON : OFF]"
          :aria-pressed="modelValue === r.key"
          :title="r.name"
          :data-test-id="`comply-regulator-${slug(r.key)}`"
          @click="$emit('update:modelValue', modelValue === r.key ? '' : r.key)"
        >
          <span class="whitespace-normal break-words text-start">{{ r.key }}</span>
          <span
            class="rounded-full px-1.5 text-xs font-bold tabular-nums"
            :class="modelValue === r.key ? 'bg-white/20' : 'bg-emphasis text-muted-color'"
            :aria-label="w(`band.areas`, { count: r.areas }, r.areas)"
            :data-test-id="`comply-regulator-count-${slug(r.key)}`"
          >
            {{ r.areas }}
          </span>
          <span
            v-if="r.attention"
            class="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0"
            :title="w(`band.attention`)"
            :data-test-id="`comply-regulator-attention-${slug(r.key)}`"
          />
        </button>
      </div>
      <p class="text-caption whitespace-normal break-words" data-test-id="comply-regulator-remit">
        {{ remit }}
      </p>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useComplyWords } from '../../composables/useComplyWords'

const { CPanel } = components

// The regulators a regime's evidence answers to, as one chip each with how
// many evidence areas answer to it and a dot when a record there needs a
// person. Picking one sets the same regulator filter the Filter popover holds;
// picking it again, or All, clears it. Under the chips, what the picked
// regulator covers.
const props = defineProps({
  regulators: { type: Array, required: true },
  modelValue: { type: String, default: '' },
})

defineEmits(['update:modelValue'])

const { w } = useComplyWords()

const CHIP =
  'inline-flex items-center gap-1.5 min-h-8 px-3 rounded-full border text-sm font-semibold transition-colors'
const ON = 'bg-primary border-primary text-primary-contrast'
const OFF = 'bg-transparent border-surface text-color hover:border-primary'

const slug = key =>
  String(key)
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')

const remit = computed(() => {
  const r = props.regulators.find(x => x.key === props.modelValue)
  return r ? w(`band.remit`, { name: r.name, remit: r.remit }) : w(`band.lead`)
})
</script>
