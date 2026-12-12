<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-muted-color">
      {{ $t('system.apigw.editor.filters.webhookAuth.description') }}
    </p>

    <CFormGroup
      :label="$t('system.apigw.editor.filters.webhookAuth.method')"
      :description="$t('system.apigw.editor.filters.webhookAuth.methodHelp')"
      input-id="webhook-auth-method"
    >
      <CInputSelect
        id="webhook-auth-method"
        v-model="typeParam.value"
        :options="methodOptions"
        option-label="label"
        option-value="value"
        data-test-id="webhook-auth-method"
      />
    </CFormGroup>

    <template v-if="method">
      <CFormGroup
        :label="$t('system.apigw.editor.filters.webhookAuth.secret')"
        input-id="webhook-auth-secret"
      >
        <Password
          v-model="method.secret"
          input-id="webhook-auth-secret"
          :input-props="{ autocomplete: 'new-password' }"
          toggle-mask
          :feedback="false"
          input-class="w-full"
          class="w-full"
          data-test-id="webhook-auth-secret"
        />
      </CFormGroup>

      <CFormGroup
        v-if="typeParam.value === 'query'"
        :label="$t('system.apigw.editor.filters.webhookAuth.param')"
        :description="$t('system.apigw.editor.filters.webhookAuth.paramHelp')"
        input-id="webhook-auth-param"
      >
        <InputText
          id="webhook-auth-param"
          v-model="method.param"
          data-test-id="webhook-auth-param"
        />
      </CFormGroup>

      <CFormGroup
        v-else
        :label="$t('system.apigw.editor.filters.webhookAuth.header')"
        :description="$t(`system.apigw.editor.filters.webhookAuth.headerHelp.${typeParam.value}`)"
        input-id="webhook-auth-header"
      >
        <InputText
          id="webhook-auth-header"
          v-model="method.header"
          data-test-id="webhook-auth-header"
        />
      </CFormGroup>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { WEBHOOK_AUTH_METHODS } from './webhookAuth'

const { CInputSelect } = components

const { t } = useI18n()

const props = defineProps({
  filter: {
    type: Object,
    required: true,
  },
})

const methodOptions = ['hmac', 'bearer', 'query', 'noop'].map(value => ({
  value,
  label: t(`system.apigw.editor.filters.webhookAuth.methods.${value}`),
}))

const param = label => props.filter.params.find(p => p.label === label)

const typeParam = computed(() => param('type'))

// The settings of the picked method; None has none
const method = computed(() =>
  WEBHOOK_AUTH_METHODS.includes(typeParam.value.value) ? param(typeParam.value.value).value : null,
)
</script>
