<template>
  <CValueUnset v-if="displayLabel === notSet" class="min-w-0" :title="displayLabel">
    {{ displayLabel }}
  </CValueUnset>
  <span
    v-else
    class="min-w-0 whitespace-normal break-words text-color-emphasis"
    :title="displayLabel"
  >
    {{ displayLabel }}
  </span>
</template>

<script setup>
import { inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CValueUnset } = components

const { t } = useI18n()

const props = defineProps({
  modelValue: { type: [String, Number], default: null },
})

const $SystemAPI = inject('$SystemAPI')
const notSet = t('builder.preview.notSet')
const displayLabel = ref(notSet)

async function resolve(agentID) {
  if (!agentID || agentID === '0') {
    displayLabel.value = t('builder.preview.notSet')
    return
  }

  try {
    const agent = await $SystemAPI.agentRead({ agentID: String(agentID) })
    displayLabel.value = agent.meta?.short || agent.handle || String(agentID)
  } catch {
    displayLabel.value = String(agentID)
  }
}

watch(() => props.modelValue, resolve, { immediate: false })
onMounted(() => resolve(props.modelValue))
</script>
