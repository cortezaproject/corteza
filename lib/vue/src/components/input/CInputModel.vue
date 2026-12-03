<template>
  <Select
    :aria-labelledby="groupLabel"
    :model-value="modelValue"
    @update:model-value="onSelect"
    :options="options"
    option-label="label"
    option-value="id"
    :placeholder="placeholder"
    :disabled="disabled || !llmProviderID || llmProviderID === '0'"
    :form-control="{ novalidate: true }"
    :loading="loading"
    :size="size"
    class="w-full"
    filter
    :filter-fields="['label', 'id', 'aliasText']"
    fluid
    showClear
    @show="onShow"
    :pt="{ overlay: { class: 'max-w-lg' } }"
  >
    <template #value="{ value, placeholder: empty }">
      <span v-if="value" class="flex flex-wrap items-center gap-2 min-w-0">
        <span class="min-w-0 whitespace-normal break-words">{{ labelOf(value) }}</span>
        <CPill
          v-if="contextOf(value)"
          tone="orange"
          :title="$t('general.llmModel.contextTitle', { size: contextOf(value) })"
          data-test-id="model-value-context"
        >
          {{ contextOf(value) }}
        </CPill>
      </span>
      <span v-else>{{ empty || '\u00a0' }}</span>
    </template>
    <template #option="{ option }">
      <div
        class="flex items-start gap-3 w-full min-w-0"
        :class="{ 'opacity-60': option.deprecated }"
        :data-test-id="`model-option-${option.id}`"
      >
        <div class="flex flex-col w-full min-w-0 whitespace-normal break-words">
          <span class="flex flex-wrap items-center gap-2">
            <span class="font-medium">{{ option.label }}</span>
            <CTypeChip v-if="option.tier" :label="tierName(option.tier)" class="!py-0" />
            <CPill v-if="option.deprecated" tone="attention">
              {{ $t('general.llmModel.deprecated') }}
            </CPill>
          </span>
          <small v-if="hintOf(option)" class="text-muted-color">{{ hintOf(option) }}</small>
          <span v-if="option.capabilities?.length" class="flex flex-wrap gap-1 mt-1">
            <CTypeChip
              v-for="c in option.capabilities"
              :key="c"
              :label="$t(`general.llmModel.capability.${c}`)"
              class="!py-0"
            />
          </span>
        </div>
        <CPill
          v-if="option.contextWindow"
          tone="orange"
          class="shrink-0"
          :title="$t('general.llmModel.contextTitle', { size: tokens(option.contextWindow) })"
        >
          {{ tokens(option.contextWindow) }}
        </CPill>
      </div>
    </template>
  </Select>
</template>

<script setup>
import { useGroupLabel } from './formGroupLabel'
import CPill from '../chip/CPill.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import { useI18n } from 'vue-i18n'
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'

// The label of the form group this sits in, which names its dropdown.
const groupLabel = useGroupLabel()

defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: {
    type: String,
    default: null,
  },
  llmProviderID: {
    type: [String, Number],
    default: null,
  },
  placeholder: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  size: {
    type: String,
    default: null,
  },
})

const emit = defineEmits(['update:modelValue'])

const $SystemAPI = inject('$SystemAPI')

const listed = ref([])
const loading = ref(false)
const selectedModel = ref(null)

let cancelCurrentRequest = null

// The models an agent can run on, with the current one kept in view when they
// lack it: an alias the provider folds into another model, shown with that
// model's details, one the provider says is not for agents, or one it no
// longer lists.
const options = computed(() => {
  const id = props.modelValue
  const offered = listed.value.filter(m => !m.notForAgents || m.id === id)
  if (!id || !listed.value.length || offered.some(m => m.id === id)) return offered
  const of = listed.value.find(m => m.aliases?.includes(id))
  const kept = of ? { ...of, id, label: id, aliases: [], aliasText: of.id } : { id, label: id }
  return [kept, ...offered]
})

function getOptionLabel(model) {
  if (!model) return ''
  if (typeof model === 'string') return model
  return model.label || model.name || model.model || model.id || ''
}

const { t } = useI18n()

// A token count as people say it: 262144 and 256000 are both 256K, 1048576 and
// 1000000 both 1M, 1500000 is 1.5M.
function tokens(n) {
  if (!n) return ''
  const decimal = n % 1000 === 0
  const [unit, suffix] = n >= 1e6 ? [decimal ? 1e6 : 1048576, 'M'] : [decimal ? 1000 : 1024, 'K']
  return `${Number((n / unit).toFixed(1))}${suffix}`
}

const optionOf = id => options.value.find(m => m.id === id)
const labelOf = id => optionOf(id)?.label || id
const contextOf = id => tokens(optionOf(id)?.contextWindow)

// A tier is the provider's model line, a name: "opus" reads "Opus".
const tierName = tier => tier.charAt(0).toUpperCase() + tier.slice(1)

// The line under a model's name: what the provider says it is for, or, for a
// model listed by its display name, its id and how long an answer it gives.
function hintOf(m) {
  const parts = []
  if (m.description) parts.push(m.description)
  else if (m.label && m.label !== m.id) parts.push(m.id)
  if (m.maxOutput) parts.push(t('general.llmModel.output', { size: tokens(m.maxOutput) }))
  if (m.replacement) parts.push(t('general.llmModel.replacedBy', { model: m.replacement }))
  return parts.join(' · ')
}

async function fetchModels() {
  if (!props.llmProviderID || props.llmProviderID === '0' || !$SystemAPI) {
    listed.value = []
    return
  }

  if (cancelCurrentRequest) {
    cancelCurrentRequest()
    cancelCurrentRequest = null
  }

  loading.value = true
  try {
    const { response, cancel } = $SystemAPI.llmProviderModelsCancellable({
      llmProviderID: props.llmProviderID,
    })
    cancelCurrentRequest = cancel

    const result = await response()
    const rawModels = Array.isArray(result) ? result : result.models || result.set || []

    // Largest context first; models of one size keep the provider's order.
    listed.value = rawModels
      .map(m => {
        const isStr = typeof m === 'string'
        const id = isStr ? m : m.model || m.name || m.id
        const label = getOptionLabel(m)
        return isStr ? { id, label } : { ...m, id, label, aliasText: (m.aliases || []).join(' ') }
      })
      .sort((a, b) => (b.contextWindow || 0) - (a.contextWindow || 0))
  } catch (e) {
    if (e?.message !== 'canceled') {
      listed.value = []
    }
  } finally {
    loading.value = false
    cancelCurrentRequest = null
  }
}

function onShow() {
  if (listed.value.length === 0 && props.llmProviderID && props.llmProviderID !== '0') {
    fetchModels()
  }
}

function onSelect(modelID) {
  emit('update:modelValue', modelID || null)
}

// Ensure the specific string/model value gets emitted if available
function restoreSelection() {
  if (!props.modelValue) {
    selectedModel.value = null
    return
  }

  const match = options.value.find(m => {
    if (typeof m === 'string') return m === props.modelValue
    return (m.model || m.name || m.id) === props.modelValue
  })

  selectedModel.value = match || null
}

// Changing provider invalidates the chosen model, since the new provider
// serves a different set. The provider ARRIVING is a different event: on an
// existing resource it lands after the model does, and clearing then wipes a
// stored model the user never touched.
watch(
  () => props.llmProviderID,
  (newVal, oldVal) => {
    if (newVal === oldVal) return

    if (oldVal && oldVal !== '0') {
      selectedModel.value = null
      emit('update:modelValue', null)
    }
    fetchModels()
  },
)

watch(
  () => props.modelValue,
  () => {
    restoreSelection()
  },
)

watch(options, () => {
  restoreSelection()
})

onMounted(() => {
  if (props.llmProviderID && props.llmProviderID !== '0') {
    fetchModels()
  }
})

onBeforeUnmount(() => {
  if (cancelCurrentRequest) {
    cancelCurrentRequest()
  }
})
</script>
