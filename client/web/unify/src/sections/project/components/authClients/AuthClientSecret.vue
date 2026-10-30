<template>
  <CPanel class="flex flex-col gap-2 border-l-4 border-l-amber-500" data-test-id="ac-secret">
    <div class="flex items-start gap-2">
      <i class="pi pi-key text-amber-600 mt-1" />
      <div class="flex-1 min-w-0">
        <div class="text-item-title whitespace-normal break-words">
          {{ $t(`${BASE}.title`, { name }) }}
        </div>
        <p class="text-sm text-muted-color whitespace-normal break-words">
          {{ $t(`${BASE}.hint`) }}
        </p>
      </div>
    </div>
    <div class="flex items-center gap-2">
      <code
        class="flex-1 min-w-0 rounded-md border border-surface px-2 py-1.5 text-xs break-all"
        data-test-id="ac-secret-value"
      >
        {{ secret }}
      </code>
      <Button
        :label="copied ? $t(`${BASE}.copied`) : $t(`${BASE}.copy`)"
        :icon="copied ? 'pi pi-check' : 'pi pi-copy'"
        severity="secondary"
        size="small"
        data-test-id="ac-secret-copy"
        @click="copy"
      />
      <Button
        :label="$t(`${BASE}.dismiss`)"
        size="small"
        data-test-id="ac-secret-dismiss"
        @click="$emit('dismiss')"
      />
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { ref } from 'vue'

// A client secret, shown this once: nothing reads it back, so it is copied
// now or the secret is regenerated later.
const props = defineProps({
  name: { type: String, default: '' },
  secret: { type: String, required: true },
})

defineEmits(['dismiss'])

const BASE = 'project.console.authClients.secret'
const { CPanel } = components

const copied = ref(false)

const copy = async () => {
  try {
    await navigator.clipboard.writeText(props.secret)
    copied.value = true
  } catch {
    copied.value = false
  }
}
</script>
