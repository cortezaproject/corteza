<template>
  <div class="flex flex-col gap-3">
    <div class="grid gap-4 md:grid-cols-3">
      <div
        v-for="f in fields"
        :key="f.key"
        :class="f.wide ? 'md:col-span-3' : ''"
        :data-test-id="`companion-field-${f.key}`"
      >
        <CFormGroup :input-id="inputId(f)" :label="f.label" :description="f.hint">
          <InputText
            v-if="f.type === 'text'"
            :id="inputId(f)"
            :model-value="f.value"
            :placeholder="f.placeholder"
            :invalid="!!f.error"
            size="small"
            class="w-full"
            data-test-id="companion-field-input"
            @update:model-value="change(f, $event)"
          />
          <Textarea
            v-else-if="f.type === 'textarea'"
            :id="inputId(f)"
            :model-value="f.value"
            :placeholder="f.placeholder"
            rows="2"
            auto-resize
            class="w-full text-sm"
            data-test-id="companion-field-input"
            @update:model-value="change(f, $event)"
          />
          <CInputSelect
            v-else-if="f.type === 'select'"
            :model-value="f.value === '' ? NONE : f.value"
            :options="selectOptions(f)"
            option-label="label"
            option-value="value"
            option-disabled="disabled"
            :placeholder="f.placeholder"
            :input-id="inputId(f)"
            :pt="WRAP"
            size="small"
            fluid
            class="w-full"
            data-test-id="companion-field-select"
            @update:model-value="change(f, $event === NONE ? '' : $event)"
          />
          <CInputSelect
            v-else-if="f.type === 'multiselect'"
            multiple
            :model-value="f.value"
            :options="f.options"
            option-label="label"
            option-value="value"
            :placeholder="f.placeholder"
            :input-id="inputId(f)"
            :invalid="!!f.error"
            size="small"
            fluid
            class="w-full"
            data-test-id="companion-field-multiselect"
            @update:model-value="change(f, $event)"
          />
          <CInputTags
            v-else-if="f.type === 'tags'"
            :model-value="f.value"
            :placeholder="f.placeholder"
            :test-id="`companion-field-${f.key}-tags`"
            @update:model-value="change(f, $event)"
          />
          <CInputLabel
            v-else-if="f.type === 'labels'"
            :model-value="f.value"
            :projectID="f.projectID"
            :data-test-id="`companion-field-${f.key}-labels`"
            @update:model-value="change(f, $event)"
          />
          <CInputUser
            v-else-if="f.type === 'user'"
            :model-value="f.value || null"
            :placeholder="f.placeholder"
            size="small"
            :data-test-id="`companion-field-${f.key}-user`"
            @update:model-value="change(f, $event || '')"
            @select="$emit('change', f.key, String($event.userID), $event.label)"
          />
          <ModelField
            v-else-if="f.type === 'model'"
            :model-value="f.value"
            :provider-id="f.providerID"
            :placeholder="f.placeholder"
            :fallback="$t('project.console.companion.fields.modelFallback')"
            :input-id="inputId(f)"
            @update:model-value="change(f, $event)"
          />
          <span
            v-if="f.error"
            class="text-xs font-medium"
            :class="ERROR"
            data-test-id="companion-field-error"
          >
            {{ f.error }}
          </span>
        </CFormGroup>
      </div>
    </div>
    <div
      v-if="warning"
      role="alert"
      class="flex items-start gap-2 rounded-lg border px-3 py-2.5 text-sm"
      :class="[WARN.bg, WARN.border]"
      data-test-id="companion-fields-warning"
    >
      <i class="pi pi-exclamation-triangle mt-0.5" :class="WARN.text" />
      <div class="flex flex-col gap-1 min-w-0 break-words">
        <span class="font-semibold" :class="WARN.text" data-test-id="companion-fields-warning-text">
          {{ warning.text }}
        </span>
        <span v-if="warning.note" class="text-color" data-test-id="companion-fields-warning-note">
          {{ warning.note }}
        </span>
      </div>
    </div>
    <p
      v-for="(n, i) in notes"
      :key="i"
      class="text-xs text-muted-color"
      data-test-id="companion-fields-note"
    >
      {{ n }}
    </p>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import ModelField from './ModelField.vue'

// Step kind `fields`: labelled inputs on a three-column grid, each a `text`,
// `textarea`, `select` (options may be `disabled`), `multiselect` (several of
// the options), `tags` (free entries), `labels` (catalogue labels, a
// labels object, offered for `projectID`),
// `user` (a person found by search; picking one also hands on their name) or
// `model` (an LLM provider's model, given `providerID`), with a hint and an
// optional error under it; a `wide` field takes the whole row. A `warning`
// ({ text, note }) stands out under the grid, and notes follow it.
defineProps({
  // [{ key, type, label, value, options, placeholder, hint, error, wide, providerID, projectID }]
  fields: { type: Array, required: true },
  notes: { type: Array, default: () => [] },
  warning: { type: Object, default: null },
})

const emit = defineEmits(['change'])

const { CInputLabel, CInputSelect, CInputTags, CInputUser } = components

const ERROR = hue('red').text
const WARN = hue('amber')

const inputId = f => `companion-field-${f.key}-input`

// A select's empty option ("any role", "per category") stands for '' — a
// value the select itself reads as nothing chosen, so it rides on a stand-in.
const NONE = '\u0000none'

const selectOptions = f => (f.options || []).map(o => (o.value === '' ? { ...o, value: NONE } : o))

// Long option labels wrap instead of ending in an ellipsis.
const WRAP = {
  label: { class: 'whitespace-normal break-words' },
  option: { class: 'whitespace-normal break-words' },
}

const change = (f, value) => emit('change', f.key, value)
</script>
