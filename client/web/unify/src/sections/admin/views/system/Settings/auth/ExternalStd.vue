<template>
  <div class="flex flex-col gap-4">
    <CInputToggleCard
      v-model="model.enabled"
      :label="$t('system.settings.editor.external.standard.enabled')"
    />

    <CFormSection :columns="2">
      <CFormGroup :label="$t('system.settings.editor.external.standard.clientKey')">
        <InputText v-model="model.key" :required="model.enabled" class="w-full" />
      </CFormGroup>

      <CFormGroup :label="$t('system.settings.editor.external.standard.clientSecret')">
        <InputText v-model="model.secret" :required="model.enabled" class="w-full" />
      </CFormGroup>
    </CFormSection>

    <ExternalSecurity v-model="model.security" />
  </div>
</template>

<script setup>
import ExternalSecurity from './ExternalSecurity.vue'

const model = defineModel({ type: Object, required: true })
</script>
