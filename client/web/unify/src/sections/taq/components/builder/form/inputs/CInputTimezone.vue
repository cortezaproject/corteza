<template>
  <CInputSelect
    :model-value="modelValue || browserZone"
    :options="zones"
    option-label="label"
    option-value="value"
    :placeholder="t('builder.timezone.pick')"
    :disabled="disabled"
    :hide-search="false"
    show-clear
    class="w-full"
    @update:model-value="emit('update:modelValue', $event)"
  />
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { IANA_TIMEZONES } from '@/sections/taq/composables/timezones'

const { CInputSelect } = components

// DynamicInput passes a server-side `options` list (empty here) and a generic
// placeholder that would otherwise fall through and clobber our own zone list.
defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])
const { t } = useI18n()

function resolveBrowserZone() {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

const browserZone = resolveBrowserZone()
const zones = IANA_TIMEZONES.map(z => ({ label: z, value: z }))

// A fresh step defaults to the user's own zone so the event shows at the time
// they picked. Only fires when nothing is set yet, so an existing value stays.
onMounted(() => {
  if (!props.modelValue) {
    emit('update:modelValue', browserZone)
  }
})
</script>
