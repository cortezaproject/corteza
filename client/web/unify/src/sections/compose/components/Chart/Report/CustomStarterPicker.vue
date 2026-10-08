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
        {{ $t('chart.edit.custom.starter.dialog.description', { count: dimensionCount }) }}
      </p>

      <section v-for="family in families" :key="family.id" class="flex flex-col gap-2">
        <h3 class="font-medium text-muted-color text-sm uppercase tracking-wide">
          {{ $t(`chart.edit.custom.starter.family.${family.id}`) }}
        </h3>

        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
          <div
            v-for="s in family.starters"
            :key="s.id"
            class="flex flex-col gap-2 rounded-border border border-surface p-3"
            :class="s.misfit ? 'opacity-70' : 'hover:border-primary'"
          >
            <button
              type="button"
              class="flex items-start gap-3 text-left disabled:cursor-not-allowed"
              :disabled="!!s.misfit"
              :data-testid="`custom-chart-starter-${s.id}`"
              @click="$emit('pick', s)"
            >
              <i
                :class="[s.icon, 'text-xl mt-0.5', s.misfit ? 'text-muted-color' : 'text-primary']"
              />
              <span class="flex flex-col gap-1 min-w-0">
                <span class="font-medium whitespace-normal break-words">
                  {{ $t(`chart.edit.custom.starter.${s.id}.label`) }}
                </span>
                <span class="text-sm text-muted-color whitespace-normal break-words">
                  {{ $t(`chart.edit.custom.starter.${s.id}.description`) }}
                </span>
              </span>
            </button>

            <div class="flex flex-wrap items-center gap-2 mt-auto">
              <Tag
                v-if="s.misfit"
                v-tooltip.bottom="s.why"
                severity="warn"
                class="whitespace-normal break-words text-left"
                :value="s.misfit"
              />
              <a
                :href="echartsOptionDocs(s.docs)"
                target="_blank"
                rel="noopener noreferrer"
                class="text-sm text-primary hover:underline ml-auto"
                :data-testid="`custom-chart-starter-docs-${s.id}`"
              >
                {{ $t('chart.edit.custom.starter.docs') }}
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
        misfit: starterMisfit(t, s, props.dimensionCount, true),
        why: starterMisfit(t, s, props.dimensionCount),
      }))
      .sort((a, b) => Number(!!a.misfit) - Number(!!b.misfit)),
  })),
)
</script>
