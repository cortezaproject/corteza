<template>
  <div class="flex flex-col gap-6">
    <CFormSection>
      <!-- Select type -->
      <CFormGroup :label="$t('field.kind.select.optionType.label')">
        <div class="flex flex-col gap-2">
          <div v-for="opt in selectTypeOptions" :key="opt.value" class="flex items-center gap-2">
            <RadioButton
              :input-id="`selectType-${opt.value}`"
              v-model="field.options.selectType"
              :value="opt.value"
            />
            <label :for="`selectType-${opt.value}`" class="cursor-pointer">{{ opt.label }}</label>
          </div>
        </div>
      </CFormGroup>

      <!-- Allow duplicates (only for types that allow it) -->
      <div v-if="showAllowDuplicates" class="flex items-center gap-2">
        <Checkbox
          :model-value="!field.options.isUniqueMultiValue"
          inputId="allowDuplicates"
          :binary="true"
          @update:model-value="field.options.isUniqueMultiValue = !$event"
        />
        <label for="allowDuplicates" class="cursor-pointer">
          {{ $t('field.kind.select.allow-duplicates') }}
        </label>
      </div>

      <!-- Display type -->
      <CFormGroup :label="$t('field.kind.select.displayType.label')">
        <div class="flex flex-col gap-2">
          <div class="flex items-center gap-2">
            <RadioButton inputId="displayText" v-model="field.options.displayType" value="text" />
            <label for="displayText" class="cursor-pointer">
              {{ $t('field.kind.select.displayType.text') }}
            </label>
          </div>
          <div class="flex items-center gap-2">
            <RadioButton inputId="displayBadge" v-model="field.options.displayType" value="badge" />
            <label for="displayBadge" class="cursor-pointer">
              {{ $t('field.kind.select.displayType.badge') }}
            </label>
          </div>
        </div>
      </CFormGroup>
    </CFormSection>

    <!-- Options list -->
    <CFormSection>
      <CFormGroup :label="$t('field.kind.select.optionsLabel')" required>
        <template #actions>
          <Button
            :label="$t('general.label.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            @click="addOption"
          />
        </template>

        <CFormList
          v-model="optionsList"
          :columns="[
            { label: $t('field.kind.select.options.value'), width: '1fr' },
            { label: $t('field.kind.select.options.label'), width: '1fr' },
          ]"
          :empty-message="$t('field.kind.select.optionsRequired')"
          fit-width
          @change="updateOptions"
        >
          <template #row="{ item: opt }">
            <InputText
              v-model="opt.value"
              :placeholder="$t('field.kind.select.options.value')"
              class="w-full"
              size="small"
              @change="updateOptions"
            />
            <InputText
              v-model="opt.text"
              :placeholder="opt.value || $t('field.kind.select.options.label')"
              class="w-full"
              size="small"
              @change="updateOptions"
            />
          </template>

          <!-- Badge color styling -->
          <template #extra="{ item: opt }">
            <div v-if="field.options.displayType === 'badge'" class="flex gap-4 pl-1">
              <div class="flex items-center gap-2">
                <label class="text-xs text-muted-color">
                  {{ $t('field.kind.select.options.style.textColor') }}
                </label>
                <CInputColorPicker
                  v-model="opt.style.textColor"
                  :default-value="DEFAULT_BADGE_TEXT_COLOR"
                  @update:model-value="updateOptions"
                />
              </div>
              <div class="flex items-center gap-2">
                <label class="text-xs text-muted-color">
                  {{ $t('field.kind.select.options.style.backgroundColor') }}
                </label>
                <CInputColorPicker
                  v-model="opt.style.backgroundColor"
                  :default-value="DEFAULT_BADGE_BG_COLOR"
                  @update:model-value="updateOptions"
                />
              </div>
            </div>
          </template>
        </CFormList>
      </CFormGroup>
    </CFormSection>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CInputColorPicker } = components

// Theme-independent defaults so badges are always visible
const DEFAULT_BADGE_TEXT_COLOR = '#FFFFFFFF'
const DEFAULT_BADGE_BG_COLOR = '#E56B5BFF'

const { t } = useI18n()

const field = inject('fieldDraft')

const selectTypeOptions = computed(() => {
  const allOptions = [
    { value: 'default', label: t('field.kind.select.optionType.default'), allowDuplicates: true },
    { value: 'multiple', label: t('field.kind.select.optionType.multiple'), onlyMulti: true },
    {
      value: 'each',
      label: t('field.kind.select.optionType.each'),
      allowDuplicates: true,
      onlyMulti: true,
    },
    {
      value: 'list',
      label: t(`field.kind.select.optionType.${field.value.isMulti ? 'checkbox' : 'radio'}`),
    },
  ]

  if (field.value.isMulti) return allOptions
  return allOptions.filter(o => !o.onlyMulti)
})

// Types where duplicates can be allowed
const duplicatesAllowedTypes = ['default', 'each']
const showAllowDuplicates = computed(() =>
  duplicatesAllowedTypes.includes(field.value.options.selectType),
)

const optionsList = ref([])

function makeOption(o = {}) {
  return {
    value: o.value || '',
    text: o.text || '',
    style: {
      textColor: o.style?.textColor || '',
      backgroundColor: o.style?.backgroundColor || '',
    },
  }
}

onMounted(() => {
  if (!field.value.options.selectType) {
    field.value.options.selectType = 'default'
  }
  if (!field.value.options.displayType) {
    field.value.options.displayType = 'text'
  }
  if (Array.isArray(field.value.options?.options)) {
    optionsList.value = field.value.options.options.map(makeOption)
  }
})

watch(
  () => field.value.options?.options,
  newOpts => {
    if (Array.isArray(newOpts) && newOpts.length !== optionsList.value.length) {
      optionsList.value = newOpts.map(makeOption)
    }
  },
  { deep: true },
)

function updateOptions() {
  if (!field.value.options) field.value.options = {}
  field.value.options.options = optionsList.value.map(o => ({
    value: o.value,
    text: o.text || o.value,
    style: {
      textColor: o.style?.textColor || '',
      backgroundColor: o.style?.backgroundColor || '',
    },
  }))
}

function addOption() {
  optionsList.value.push(makeOption())
  updateOptions()
}
</script>
