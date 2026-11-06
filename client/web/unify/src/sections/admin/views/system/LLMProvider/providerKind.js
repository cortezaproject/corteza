import { computed, watch } from 'vue'

// What kinds of AI provider can be connected and how each is reached, shared
// by the provider editor and the home page's setup wizard so the two cannot
// disagree.

export const PROVIDER_URLS = {
  mistral: 'https://api.mistral.ai/v1',
  anthropic: 'https://api.anthropic.com',
  openai: 'https://api.openai.com/v1',
}

// t is vue-i18n's.
export function providerOptions(t) {
  return [
    { label: 'Mistral', value: 'mistral' },
    { label: 'Anthropic', value: 'anthropic' },
    { label: 'OpenAI', value: 'openai' },
    { label: t('system.llmProviders.editor.info.providerOther'), value: 'other' },
  ]
}

// Only an OpenAI-compatible server of your own may need no key.
export const keyOptional = kind => kind === 'other'

// Keeps a provider's kind and prompt URL in step as the person edits either,
// on the record `provider` (a ref) holds. A record swapped in is taken as it
// is, so an existing provider opens clean and keeps its kind.
export function useProviderKind(provider) {
  // Prefill the prompt URL when the kind changes.
  watch(
    () => [provider.value, provider.value?.provider],
    ([record, kind], [prevRecord] = []) => {
      if (!record || record !== prevRecord || !kind) return
      const current = record.config?.promptURL || ''
      // Only an empty URL or another kind's default is replaced.
      if (!current || Object.values(PROVIDER_URLS).includes(current)) {
        if (!record.config) record.config = {}
        record.config.promptURL = PROVIDER_URLS[kind] || ''
      }
    },
  )

  // Switch the kind when a known kind's default URL is typed; any other URL
  // leaves the kind as chosen, since a proxy or regional endpoint speaks its API.
  watch(
    () => [provider.value, provider.value?.config?.promptURL],
    ([record, url], [prevRecord] = []) => {
      if (!record || record !== prevRecord || !url) return
      const matched = Object.entries(PROVIDER_URLS).find(([, u]) => u === url)
      if (matched) record.provider = matched[0]
    },
  )

  return { keyOptional: computed(() => keyOptional(provider.value?.provider)) }
}
