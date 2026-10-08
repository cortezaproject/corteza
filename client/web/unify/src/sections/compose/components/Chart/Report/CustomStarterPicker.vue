<template>
  <Dialog
    :visible="visible"
    :header="$t('chart.edit.custom.starter.dialog.title')"
    modal
    dismissable-mask
    class="w-full max-w-4xl"
    data-testid="custom-chart-starter-dialog"
    @update:visible="$emit('update:visible', $event)"
  >
    <div class="flex flex-col gap-6">
      <p class="text-sm text-muted-color">
        {{
          fresh
            ? $t('chart.edit.custom.starter.dialog.fresh')
            : $t('chart.edit.custom.starter.dialog.description', { count: dimensionCount })
        }}
      </p>

      <section v-for="family in families" :key="family.id" class="flex flex-col gap-2">
        <h3 class="font-medium text-muted-color text-sm uppercase tracking-wide">
          {{ $t(`chart.edit.custom.starter.family.${family.id}`) }}
        </h3>

        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
          <div
            v-for="s in family.starters"
            :key="s.id"
            class="relative flex flex-col rounded-border border border-surface overflow-hidden"
            :class="s.misfit ? '' : 'hover:border-primary'"
          >
            <button
              type="button"
              class="flex flex-col gap-2 p-2 h-full text-left cursor-pointer disabled:cursor-not-allowed"
              :disabled="!!s.misfit"
              v-tooltip.bottom="$t(`chart.edit.custom.starter.${s.id}.description`)"
              :data-testid="`custom-chart-starter-${s.id}`"
              @click="$emit('pick', s)"
            >
              <CustomStarterThumb :starter="s" :class="s.misfit ? 'opacity-40 grayscale' : ''" />
              <span class="font-medium text-sm whitespace-normal break-words">
                {{ $t(`chart.edit.custom.starter.${s.id}.label`) }}
              </span>
            </button>

            <div class="absolute top-1.5 right-1.5 flex items-center gap-1">
              <span
                v-if="s.misfit"
                tabindex="0"
                role="img"
                class="flex items-center justify-center w-6 h-6 rounded-border bg-surface-0 dark:bg-surface-900 text-orange-500"
                :aria-label="s.misfit"
                v-tooltip.top="s.why"
                :data-testid="`custom-chart-starter-misfit-${s.id}`"
              >
                <i class="pi pi-exclamation-triangle text-xs" />
              </span>
              <a
                :href="echartsOptionDocs(s.docs)"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-center w-6 h-6 rounded-border bg-surface-0 dark:bg-surface-900 text-muted-color hover:text-primary"
                :aria-label="$t('chart.edit.custom.starter.docs')"
                v-tooltip.top="$t('chart.edit.custom.starter.docs')"
                :data-testid="`custom-chart-starter-docs-${s.id}`"
              >
                <i class="pi pi-external-link text-xs" />
              </a>
            </div>
          </div>
        </div>
      </section>
    </div>
  </Dialog>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CustomStarterThumb from './CustomStarterThumb.vue'
import {
  customChartStarterFamilies,
  customChartStarters,
  echartsOptionDocs,
  starterMisfit,
} from '../../../lib/custom-chart'

const { t } = useI18n()

const props = defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  // How many dimensions report 1 has; it decides which starters fit.
  dimensionCount: {
    type: Number,
    default: 0,
  },
  // How many value columns report 1 has: its metrics, or count without one.
  valueCount: {
    type: Number,
    default: 1,
  },
  // Report 1 is still as it was added, so a starter gives it what it needs and
  // every one fits.
  fresh: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['update:visible', 'pick'])

// Each family's starters, the ones that fit report 1 first.
const families = computed(() =>
  customChartStarterFamilies.map(id => ({
    id,
    starters: customChartStarters
      .filter(s => s.family === id)
      .map(s => ({
        ...s,
        misfit: props.fresh
          ? ''
          : starterMisfit(t, s, props.dimensionCount, true, props.valueCount),
        why: props.fresh ? '' : starterMisfit(t, s, props.dimensionCount, false, props.valueCount),
      }))
      .sort((a, b) => Number(!!a.misfit) - Number(!!b.misfit)),
  })),
)
</script>
