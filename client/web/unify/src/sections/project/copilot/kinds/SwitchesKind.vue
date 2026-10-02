<template>
  <div class="flex flex-col gap-2">
    <div
      v-for="s in switches"
      :key="s.key"
      class="flex flex-col gap-2.5 p-3 rounded-lg ring-1 ring-inset"
      :class="s.on ? ON : 'bg-surface ring-surface'"
      :data-test-id="`copilot-switch-${s.key}`"
      :data-state="s.on ? 'on' : 'off'"
    >
      <label class="flex items-center gap-3 cursor-pointer">
        <span class="flex-1 min-w-0">
          <span class="flex items-center gap-2 flex-wrap">
            <span class="text-sm font-semibold text-color">{{ s.label }}</span>
            <CPill v-if="s.tag" tone="neutral">{{ s.tag }}</CPill>
          </span>
          <span class="block text-xs text-muted-color mt-0.5">{{ s.note }}</span>
        </span>
        <ToggleSwitch
          :model-value="s.on"
          :input-id="`copilot-switch-${s.key}-input`"
          class="shrink-0"
          data-test-id="copilot-switch-toggle"
          @update:model-value="$emit('toggle', s.key)"
        />
      </label>
      <div v-if="s.input" class="max-w-md" :data-test-id="`copilot-switch-${s.key}-input`">
        <FormField :id="`copilot-switch-${s.input.key}`" :label="s.input.label">
          <Select
            v-if="s.input.type === 'select'"
            :model-value="s.input.value"
            :options="s.input.options"
            option-label="label"
            option-value="value"
            :placeholder="s.input.placeholder"
            :input-id="`copilot-switch-${s.input.key}`"
            :invalid="!!s.input.error"
            size="small"
            fluid
            data-test-id="copilot-switch-select"
            @update:model-value="$emit('change', s.input.key, $event)"
          />
          <InputText
            v-else
            :id="`copilot-switch-${s.input.key}`"
            :model-value="s.input.value"
            :placeholder="s.input.placeholder"
            :invalid="!!s.input.error"
            size="small"
            class="w-full"
            data-test-id="copilot-switch-text"
            @update:model-value="$emit('change', s.input.key, $event)"
          />
          <span
            v-if="s.input.error"
            class="text-xs font-medium"
            :class="ERROR"
            data-test-id="copilot-switch-error"
          >
            {{ s.input.error }}
          </span>
        </FormField>
      </div>
    </div>
    <p v-if="note" class="text-xs text-muted-color" data-test-id="copilot-switches-note">
      {{ note }}
    </p>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import FormField from '../../components/shared/FormField.vue'

// Step kind `switches`: one row per on/off decision, with what it does and a
// tag; a switch that is on may carry one `input` (a `select` or a text box)
// that belongs to it.
defineProps({
  // [{ key, label, note, tag, on, input: { key, type, label, value, options, placeholder, error } }]
  switches: { type: Array, required: true },
  note: { type: String, default: '' },
})

defineEmits(['toggle', 'change'])

const { CPill } = components

const ON = [hue('purple').bg, hue('purple').ring].join(' ')
const ERROR = hue('red').text
</script>
