<template>
  <div class="flex flex-col gap-1" data-test-id="oauth-redirect-field">
    <label class="block text-xs font-medium">
      {{ $t('system.oauthApps.editor.redirectLabel') }}
    </label>
    <div class="flex items-center gap-2">
      <InputText :model-value="url" readonly class="w-full font-mono text-xs" />
      <Button
        icon="pi pi-copy"
        severity="secondary"
        outlined
        size="small"
        v-tooltip.bottom="$t('general.label.copy')"
        @click="copy"
      />
    </div>
  </div>
</template>

<script setup>
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'

// The redirect URI to register with a provider, read-only with a copy button.
const props = defineProps({
  url: { type: String, default: '' },
})

const { t } = useI18n()
const $toast = inject('$toast')

async function copy() {
  try {
    await navigator.clipboard.writeText(props.url)
    $toast.toastSuccess(t('general.label.copied'))
  } catch {
    // Clipboard may be blocked; the field is selectable as a fallback.
  }
}
</script>
