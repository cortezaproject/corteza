<template>
  <div class="flex flex-col gap-3">
    <p
      v-if="!fields.length && !listNames.length"
      class="text-sm text-muted-color m-0 whitespace-normal break-words"
    >
      {{ t('builder.templateVariables.none') }}
    </p>

    <CInputTaqInputMap
      v-if="fields.length"
      :model-value="modelValue"
      :fields="fields"
      :disabled="disabled"
      @update:model-value="$emit('update:modelValue', $event)"
      @toggle-row-reference="$emit('toggleRowReference', $event)"
    />

    <p
      v-for="name in listNames"
      :key="name"
      class="text-sm text-muted-color m-0 whitespace-normal break-words"
    >
      {{ t('builder.templateVariables.listNote', { name }) }}
    </p>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CInputTaqInputMap from './CInputTaqInputMap.vue'
import { templateVariables } from './templateVariables'

defineOptions({ inheritAttrs: false })

const { t } = useI18n()

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  // The selected template's ID, resolved from the step's template field.
  templateId: {
    type: [String, Number],
    default: null,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['update:modelValue', 'toggleRowReference'])

const $SystemAPI = inject('$SystemAPI')

const detected = ref({ fields: [], lists: {} })
// One field per detected variable; the generic map turns each into a row.
const fields = computed(() => detected.value.fields.map(field => ({ field })))
const listNames = computed(() => Object.keys(detected.value.lists))

async function loadVariables(id) {
  detected.value = { fields: [], lists: {} }
  if (!id || id === '0' || !$SystemAPI) return
  try {
    const tpl = await $SystemAPI.templateRead({ templateID: String(id) })
    detected.value = templateVariables(tpl?.template || '')
  } catch {
    // Template not readable — leave the variable list empty.
  }
}

watch(() => props.templateId, loadVariables, { immediate: true })
</script>
