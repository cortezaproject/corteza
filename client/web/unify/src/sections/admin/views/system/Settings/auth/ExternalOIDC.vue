<template>
  <div class="flex flex-col gap-4">
    <CInputToggleCard
      v-model="model.enabled"
      :label="$t('system.settings.editor.external.oidc.enabled')"
      :description="$t('system.settings.editor.external.oidc.enabledDescription')"
    />

    <CFormSection :columns="2">
      <CFormGroup
        :label="$t('system.settings.editor.external.oidc.handle')"
        :required="model.enabled"
      >
        <InputText v-model="model.handle" :disabled="!fresh" class="w-full" />
      </CFormGroup>

      <CFormGroup
        :label="$t('system.settings.editor.external.oidc.issuer')"
        :description="$t('system.settings.editor.external.oidc.issuerHint')"
        :required="model.enabled"
      >
        <InputText v-model="model.issuer" placeholder="https://issuer.tld" class="w-full" />
      </CFormGroup>

      <CFormGroup
        :label="$t('system.settings.editor.external.oidc.clientKey')"
        :required="model.enabled"
      >
        <InputText v-model="model.key" autocomplete="off" class="w-full" />
      </CFormGroup>

      <CFormGroup
        :label="$t('system.settings.editor.external.oidc.clientSecret')"
        :required="model.enabled"
      >
        <InputText v-model="model.secret" autocomplete="off" class="w-full" />
      </CFormGroup>

      <CFormGroup
        :label="$t('system.settings.editor.external.oidc.scope')"
        :description="$t('system.settings.editor.external.oidc.scopeHint')"
        class="md:col-span-2"
      >
        <InputText
          v-model="model.scope"
          :placeholder="$t('system.settings.editor.external.oidc.scopePlaceholder')"
          class="w-full"
        />
      </CFormGroup>
    </CFormSection>

    <ExternalSecurity v-model="model.security" />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import ExternalSecurity from './ExternalSecurity.vue'

const model = defineModel({ type: Object, required: true })

const fresh = computed(() => {
  return Object.prototype.hasOwnProperty.call(model.value, 'fresh') && model.value.fresh
})
</script>
