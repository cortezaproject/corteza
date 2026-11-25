<template>
  <div class="flex flex-col gap-3">
    <p v-if="!fields.length && !listNames.length" class="text-description m-0">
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

    <CFormGroup
      v-for="name in listNames"
      :key="name"
      :description="
        t('builder.templateVariables.listNote', {
          fields: detected.lists[name].join(', ') || '—',
        })
      "
      class="min-w-0"
    >
      <template #label>
        <span class="font-mono normal-case tracking-normal whitespace-normal break-words">
          {{ name }}
        </span>
      </template>
    </CFormGroup>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CFormGroup from './CFormGroup.vue'
import CInputTaqInputMap from './CInputTaqInputMap.vue'
import { loadIncludes, templateVariables, withoutServerFilled } from './templateVariables'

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

// The template whose variables are loading; an older load that finishes later is dropped
let loading = null

// The variables of everything the template renders: its own source, the
// partials it calls and its Header and Footer templates.
async function loadVariables(id) {
  loading = id
  detected.value = { fields: [], lists: {} }
  if (!id || id === '0' || !$SystemAPI) return
  try {
    const tpl = await $SystemAPI.templateRead({ templateID: String(id) })
    const { partials, header, footer } = await loadIncludes($SystemAPI, {
      templateID: tpl?.templateID,
      headerTemplateID: tpl?.meta?.headerTemplateID,
      footerTemplateID: tpl?.meta?.footerTemplateID,
    })
    if (loading !== id) return
    detected.value = withoutServerFilled(
      templateVariables([tpl?.template || '', header, footer], { partials }),
    )
  } catch {
    // Template not readable — leave the variable list empty.
  }
}

watch(() => props.templateId, loadVariables, { immediate: true })
</script>
