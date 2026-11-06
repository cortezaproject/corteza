<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body">{{ $t('home.wizard.aiProvider.lead') }}</p>

    <CNotice v-if="done" tone="positive">{{ $t('home.wizard.aiProvider.done') }}</CNotice>

    <template v-else>
      <CFormGroup
        :label="$t('system.llmProviders.editor.info.provider')"
        input-id="wizard-provider"
      >
        <CInputSelect
          v-model="draft.provider"
          input-id="wizard-provider"
          :options="options"
          option-label="label"
          option-value="value"
        />
      </CFormGroup>

      <CFormGroup
        v-if="draft.provider === 'other'"
        :label="$t('system.llmProviders.editor.config.promptURL')"
        :description="$t('system.llmProviders.editor.config.promptURLHelp')"
        input-id="wizard-prompt-url"
      >
        <InputText id="wizard-prompt-url" v-model="draft.config.promptURL" class="w-full" />
      </CFormGroup>

      <CFormGroup
        :label="$t('system.llmProviders.editor.info.apiKey')"
        :description="keyOptional ? $t('system.llmProviders.editor.info.apiKeyOptional') : ''"
        input-id="wizard-api-key"
      >
        <InputText
          id="wizard-api-key"
          v-model="apiKey"
          type="password"
          autocomplete="off"
          class="w-full"
        />
      </CFormGroup>

      <CNotice v-if="problem" tone="attention" class="whitespace-normal break-words">
        {{ problem }}
      </CNotice>

      <div>
        <Button
          :label="$t('home.wizard.aiProvider.connect')"
          :loading="saving"
          :disabled="!ready"
          data-test-id="home-wizard-ai-connect"
          @click="connect"
        />
      </div>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PROVIDER_URLS,
  providerOptions,
  useProviderKind,
} from '../../../admin/views/system/LLMProvider/providerKind'

const { CInputSelect, CNotice } = components

// Connects the instance's first AI provider, made the default one, with the
// same kinds and URLs as Administration › LLM providers.
defineProps({ done: { type: Boolean, default: false } })
const emit = defineEmits(['saved'])

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const options = computed(() => providerOptions(t))
// The first kind, as in Administration › LLM providers › New.
const first = options.value[0]?.value || ''
const draft = ref({ provider: first, config: { promptURL: PROVIDER_URLS[first] || '' } })
const { keyOptional } = useProviderKind(draft)
const apiKey = ref('')
const saving = ref(false)
const problem = ref('')

const ready = computed(
  () =>
    !!draft.value.provider &&
    !!draft.value.config.promptURL &&
    (keyOptional.value || apiKey.value.trim().length > 0),
)

async function connect() {
  saving.value = true
  problem.value = ''
  try {
    const label = options.value.find(o => o.value === draft.value.provider)?.label || ''
    const created = await $SystemAPI.llmProviderCreate({
      provider: draft.value.provider,
      status: 'active',
      meta: { short: label },
      config: { ...draft.value.config, default: true },
      apiKey: apiKey.value.trim(),
    })
    apiKey.value = ''
    if (created?.status && created.status !== 'active') {
      problem.value = t('home.wizard.aiProvider.notActive', {
        reason: created.statusReason || created.status,
      })
    }
    emit('saved')
  } catch (e) {
    problem.value = e?.message || String(e)
  } finally {
    saving.value = false
  }
}
</script>
