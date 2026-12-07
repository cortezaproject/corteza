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
          autocomplete="new-password"
          class="w-full"
        />
      </CFormGroup>

      <CNotice v-if="problem" tone="attention" class="whitespace-normal break-words">
        {{ problem }}
      </CNotice>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PROVIDER_URLS,
  providerOptions,
  useProviderKind,
} from '../../../admin/views/system/LLMProvider/providerKind'

const { CInputSelect, CNotice } = components

// Connects the instance's first AI provider, made the default one, with the
// same kinds and URLs as Administration › LLM providers. A provider whose key
// the vendor rejected is saved inactive; connecting again updates that one,
// and the step stays open, with the reason, until one is active. Its action
// runs from the wizard's footer.
const props = defineProps({ done: { type: Boolean, default: false } })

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
// The inactive default an earlier try left, which connecting again updates.
const pendingID = ref('')

onMounted(async () => {
  try {
    const { set = [] } = (await $SystemAPI.llmProviderList({})) || {}
    const p = set.find(p => p.config?.default && p.status !== 'active')
    if (!p) return
    pendingID.value = p.llmProviderID
    draft.value = { provider: p.provider, config: { promptURL: p.config.promptURL || '' } }
  } catch {
    // nothing to pick up again; Connect creates a new provider
  }
})

const ready = computed(
  () =>
    !!draft.value.provider &&
    !!draft.value.config.promptURL &&
    (keyOptional.value || apiKey.value.trim().length > 0),
)

// true once the provider is active
async function connect() {
  saving.value = true
  problem.value = ''
  try {
    const label = options.value.find(o => o.value === draft.value.provider)?.label || ''
    const payload = {
      provider: draft.value.provider,
      status: 'active',
      meta: { short: label },
      config: { ...draft.value.config, default: true },
      apiKey: apiKey.value.trim(),
    }
    const saved = pendingID.value
      ? await $SystemAPI.llmProviderUpdate({ ...payload, llmProviderID: pendingID.value })
      : await $SystemAPI.llmProviderCreate(payload)
    apiKey.value = ''
    if (saved?.status && saved.status !== 'active') {
      pendingID.value = saved.llmProviderID
      problem.value = t('home.wizard.aiProvider.notActive', {
        reason: saved.statusReason || saved.status,
      })
      return false
    }
    return true
  } catch (e) {
    problem.value = e?.message || String(e)
    return false
  } finally {
    saving.value = false
  }
}

defineExpose({
  action: computed(() => ({
    offered: !props.done,
    ready: ready.value,
    busy: saving.value,
    label: t('home.wizard.aiProvider.continue'),
    lastLabel: t('home.wizard.aiProvider.finish'),
    run: connect,
  })),
})
</script>
