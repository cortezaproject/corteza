<template>
  <div class="flex flex-col gap-1.5" data-label-filter>
    <label :for="uid" class="text-xs font-semibold uppercase text-muted-color">
      {{ t('general.resourceLabels.filter.label') }}
    </label>
    <CInputSelect
      :input-id="uid"
      :model-value="labelKeys(modelValue)"
      :options="definitions"
      option-label="name"
      option-value="key"
      :placeholder="t('general.resourceLabels.filter.placeholder')"
      :loading="loading"
      multiple
      @update:model-value="$emit('update:modelValue', $event || [])"
    >
      <template #option="{ option }">
        <CLabel :name="option.name" :color="option.color" :icon="option.icon" small />
      </template>
    </CInputSelect>
    <small class="text-muted-color">{{ t('general.resourceLabels.filter.help') }}</small>
  </div>
</template>

<script setup lang="ts">
import { toRef, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import CLabel from './CLabel.vue'
import CInputSelect from '../input/CInputSelect.vue'
import { useLabelCatalogue } from '../../composables/useLabelCatalogue'
import { labelKeys } from './labels'

// The Labels filter of a list's Filter popover: the keys picked, of which a
// row must carry every one. Turn them into the list's `labels` parameter with
// labelFilterParam.
defineOptions({ name: 'CLabelFilter' })

const props = withDefaults(
  defineProps<{ modelValue?: string[] | string; projectID?: string | number | null }>(),
  { modelValue: () => [], projectID: null },
)
defineEmits<{ 'update:modelValue': [string[]] }>()

const { t } = useI18n()
const uid = useId()
const { definitions, loading } = useLabelCatalogue(toRef(props, 'projectID'))
</script>
