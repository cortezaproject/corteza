<template>
  <div
    class="flex flex-col gap-3 rounded-md border border-surface-200 dark:border-surface-700 bg-surface-50 dark:bg-surface-800 p-3"
    data-test-id="oauth-setup-guide"
  >
    <div class="flex items-center justify-between gap-2">
      <span class="font-medium text-sm">{{ $t('system.oauthApps.editor.setupTitle') }}</span>
      <a
        v-if="blueprint?.docsURL"
        :href="blueprint.docsURL"
        target="_blank"
        rel="noopener"
        class="text-xs text-primary hover:underline whitespace-nowrap"
      >
        {{ $t('system.oauthApps.editor.docsLink') }}
        <i class="pi pi-external-link text-[10px]" />
      </a>
    </div>

    <Button
      v-if="blueprint?.consoleURL"
      :label="$t('system.oauthApps.editor.openConsole', { provider: providerName })"
      icon="pi pi-external-link"
      severity="secondary"
      outlined
      size="small"
      class="self-start"
      @click="openURL(blueprint.consoleURL)"
    />

    <ol
      v-if="blueprint?.setupSteps?.length"
      class="list-decimal ms-4 flex flex-col gap-1.5 text-sm text-muted-color"
    >
      <li v-for="(step, i) in blueprint.setupSteps" :key="i">{{ step }}</li>
    </ol>
    <p v-else class="text-sm text-muted-color">
      {{ $t('system.oauthApps.editor.genericStep') }}
    </p>
  </div>
</template>

<script setup>
// The steps to get a provider's client ID and secret, from its catalog blueprint.
defineProps({
  blueprint: { type: Object, default: null },
  providerName: { type: String, default: '' },
})

function openURL(url) {
  if (url) window.open(url, '_blank', 'noopener')
}
</script>
