<template>
  <div class="flex flex-col gap-4" data-label-form>
    <div class="flex flex-col gap-1.5">
      <label :for="`${uid}-name`" class="text-xs font-semibold uppercase text-muted-color">
        {{ t('general.resourceLabels.form.name') }}
      </label>
      <InputText
        :id="`${uid}-name`"
        :model-value="modelValue.name"
        :invalid="!!error"
        :placeholder="t('general.resourceLabels.form.namePlaceholder')"
        size="small"
        fluid
        data-label-form-name
        @update:model-value="patch({ name: $event || '' })"
        @keydown.enter.prevent="$emit('submit')"
      />
      <small v-if="error" class="text-red-600 dark:text-red-400">{{ error }}</small>
    </div>

    <div class="flex flex-col gap-1.5">
      <span class="text-xs font-semibold uppercase text-muted-color">
        {{ t('general.resourceLabels.form.colour') }}
      </span>
      <div class="flex flex-wrap gap-2" role="radiogroup">
        <button
          v-for="c in LABEL_HUES"
          :key="c"
          type="button"
          role="radio"
          :aria-checked="modelValue.color === c"
          :aria-label="t(`general.resourceLabels.hues.${c}`)"
          :title="t(`general.resourceLabels.hues.${c}`)"
          class="w-7 h-7 rounded-full border border-transparent focus-visible:outline-2 focus-visible:outline-offset-2"
          :class="[tile(c), modelValue.color === c ? 'ring-2 ring-primary' : '']"
          :data-hue-swatch="c"
          @click="patch({ color: c })"
        />
      </div>
    </div>

    <div class="flex flex-col gap-1.5">
      <span class="text-xs font-semibold uppercase text-muted-color">
        {{ t('general.resourceLabels.form.icon') }}
      </span>
      <div
        class="grid grid-cols-[repeat(auto-fill,minmax(2rem,1fr))] gap-1"
        :class="{ 'max-h-32 overflow-y-auto': compact }"
        data-label-form-icons
      >
        <button
          type="button"
          :aria-pressed="!modelValue.icon"
          :aria-label="t('general.resourceLabels.form.noIcon')"
          :title="t('general.resourceLabels.form.noIcon')"
          class="h-8 rounded-md border border-dashed flex items-center justify-center focus-visible:outline-2"
          :class="
            !modelValue.icon
              ? 'border-primary bg-emphasis text-color'
              : 'border-surface text-muted-color hover:text-color'
          "
          data-icon-option="none"
          @click="patch({ icon: '' })"
        >
          <i class="pi pi-ban" aria-hidden="true" />
        </button>
        <button
          v-for="i in LABEL_ICONS"
          :key="i"
          type="button"
          :aria-pressed="modelValue.icon === i"
          :aria-label="i.replace('pi pi-', '')"
          :title="i.replace('pi pi-', '')"
          class="h-8 rounded-md border flex items-center justify-center focus-visible:outline-2"
          :class="
            modelValue.icon === i
              ? 'border-primary text-primary bg-primary/10'
              : 'border-surface text-muted-color hover:text-color'
          "
          :data-icon-option="i"
          @click="patch({ icon: i })"
        >
          <i :class="i" aria-hidden="true" />
        </button>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <span class="text-xs font-semibold uppercase text-muted-color">
        {{ t('general.resourceLabels.form.preview') }}
      </span>
      <CLabel
        :name="modelValue.name || t('general.resourceLabels.form.namePlaceholder')"
        :color="modelValue.color"
        :icon="modelValue.icon"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onMounted, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import CLabel from './CLabel.vue'
import { tile } from '../../utils/hues'
import { LABEL_HUES, LABEL_ICONS } from './labels'

// The fields of a label: its name, one of the label hues and an icon or none,
// with the pill it makes. The parent saves it; Enter in the name asks it to.
// `compact` scrolls the icons in a short box, for a narrow popover; a
// dialog shows them all.
defineOptions({ name: 'CLabelForm' })

export interface LabelDraft {
  name: string
  color: string
  icon: string
}

const props = defineProps<{ modelValue: LabelDraft; error?: string; compact?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [LabelDraft]; submit: [] }>()

const { t } = useI18n()
const uid = useId()

// Focus the name without scrolling: inside a popover, a scroll closes it.
onMounted(() =>
  nextTick(() => document.getElementById(`${uid}-name`)?.focus({ preventScroll: true })),
)

const patch = (p: Partial<LabelDraft>) => emit('update:modelValue', { ...props.modelValue, ...p })
</script>
