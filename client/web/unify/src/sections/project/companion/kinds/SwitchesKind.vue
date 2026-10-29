<template>
  <div class="flex flex-col gap-2">
    <div
      v-for="s in switches"
      :key="s.key"
      class="flex flex-col gap-2.5 p-3 rounded-lg ring-1 ring-inset"
      :class="s.on ? ON : 'bg-surface ring-surface'"
      :data-test-id="`companion-switch-${s.key}`"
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
          :disabled="s.locked"
          :input-id="`companion-switch-${s.key}-input`"
          class="shrink-0"
          data-test-id="companion-switch-toggle"
          @update:model-value="$emit('toggle', s.key)"
        />
      </label>
      <div v-if="s.input" class="max-w-md" :data-test-id="`companion-switch-${s.key}-input`">
        <CFormGroup :input-id="`companion-switch-${s.input.key}`" :label="s.input.label">
          <CInputSelect
            v-if="s.input.type === 'select'"
            :model-value="s.input.value"
            :options="s.input.options"
            option-label="label"
            option-value="value"
            :placeholder="s.input.placeholder"
            :input-id="`companion-switch-${s.input.key}`"
            :invalid="!!s.input.error"
            size="small"
            fluid
            data-test-id="companion-switch-select"
            @update:model-value="$emit('change', s.input.key, $event)"
          />
          <InputText
            v-else
            :id="`companion-switch-${s.input.key}`"
            :model-value="s.input.value"
            :placeholder="s.input.placeholder"
            :invalid="!!s.input.error"
            size="small"
            class="w-full"
            data-test-id="companion-switch-text"
            @update:model-value="$emit('change', s.input.key, $event)"
          />
          <span
            v-if="s.input.error"
            class="text-xs font-medium"
            :class="ERROR"
            data-test-id="companion-switch-error"
          >
            {{ s.input.error }}
          </span>
        </CFormGroup>
      </div>
    </div>
    <p v-if="note" class="text-xs text-muted-color" data-test-id="companion-switches-note">
      {{ note }}
    </p>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'

// Step kind `switches`: one row per on/off decision, with what it does and a
// tag; a switch that is on may carry one `input` (a `select` or a text box)
// that belongs to it. A `locked` switch cannot be turned.
defineProps({
  // [{ key, label, note, tag, on, locked, input: { key, type, label, value, options, placeholder, error } }]
  switches: { type: Array, required: true },
  note: { type: String, default: '' },
})

defineEmits(['toggle', 'change'])

const { CInputSelect, CPill } = components

const ON = [hue('purple').bg, hue('purple').ring].join(' ')
const ERROR = hue('red').text
</script>
