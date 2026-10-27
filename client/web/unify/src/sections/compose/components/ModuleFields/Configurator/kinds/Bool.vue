<template>
  <div class="flex flex-col gap-6">
    <CFormSection :columns="2">
      <CFormGroup :label="$t('field.kind.bool.checkedValueLabel')">
        <InputText
          v-model="field.options.trueLabel"
          :placeholder="$t('field.kind.bool.checkedValuePlaceholder')"
          class="w-full"
        />
      </CFormGroup>

      <CFormGroup :label="$t('field.kind.bool.uncheckedValueLabel')">
        <InputText
          v-model="field.options.falseLabel"
          :placeholder="$t('field.kind.bool.uncheckedValuePlaceholder')"
          class="w-full"
        />
      </CFormGroup>
    </CFormSection>

    <CInputToggleCard v-model="field.options.switch" :label="$t('field.kind.bool.toggleType')" />
  </div>
</template>

<script setup>
import { inject } from 'vue'

const field = inject('fieldDraft')
</script>
