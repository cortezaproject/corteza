<template>
  <div class="flex flex-col gap-4">
    <CInputToggleCard
      v-model="model.enabled"
      :label="$t('system.settings.editor.external.standard.enabled')"
      :description="$t('system.settings.editor.external.standard.enabledDescription')"
    />

    <CFormSection :columns="2">
      <CFormGroup
        :label="$t('system.settings.editor.external.standard.clientKey')"
        :required="model.enabled"
      >
        <InputText v-model="model.key" autocomplete="off" class="w-full" />
      </CFormGroup>

      <CFormGroup
        :label="$t('system.settings.editor.external.standard.clientSecret')"
        :required="model.enabled"
      >
        <InputText v-model="model.secret" autocomplete="off" class="w-full" />
      </CFormGroup>
    </CFormSection>

    <ExternalSecurity v-model="model.security" />
  </div>
</template>

<script setup>
import ExternalSecurity from './ExternalSecurity.vue'

const model = defineModel({ type: Object, required: true })
</script>
