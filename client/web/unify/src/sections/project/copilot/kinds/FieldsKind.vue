<template>
  <div class="flex flex-col gap-3">
    <div class="grid gap-4 md:grid-cols-3">
      <div
        v-for="f in fields"
        :key="f.key"
        :class="f.wide ? 'md:col-span-3' : ''"
        :data-test-id="`copilot-field-${f.key}`"
      >
        <FormField :id="inputId(f)" :label="f.label" :hint="f.hint">
          <InputText
            v-if="f.type === 'text'"
            :id="inputId(f)"
            :model-value="f.value"
            :placeholder="f.placeholder"
            :invalid="!!f.error"
            size="small"
            class="w-full"
            data-test-id="copilot-field-input"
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
            data-test-id="copilot-field-input"
            @update:model-value="change(f, $event)"
          />
          <Select
            v-else-if="f.type === 'select'"
            :model-value="f.value"
            :options="f.options"
            option-label="label"
            option-value="value"
            option-disabled="disabled"
            :placeholder="f.placeholder"
            :input-id="inputId(f)"
            size="small"
            fluid
            class="w-full"
            data-test-id="copilot-field-select"
            @update:model-value="change(f, $event)"
          />
          <MultiSelect
            v-else-if="f.type === 'multiselect'"
            :model-value="f.value"
            :options="f.options"
            option-label="label"
            option-value="value"
            :placeholder="f.placeholder"
            :input-id="inputId(f)"
            :invalid="!!f.error"
            display="chip"
            size="small"
            fluid
            class="w-full"
            data-test-id="copilot-field-multiselect"
            @update:model-value="change(f, $event)"
          />
          <TagInput
            v-else-if="f.type === 'tags'"
            :model-value="f.value"
            :placeholder="f.placeholder"
            :test-id="`copilot-field-${f.key}-tags`"
            @update:model-value="change(f, $event)"
          />
          <CInputUser
            v-else-if="f.type === 'user'"
            :model-value="f.value || null"
            :placeholder="f.placeholder"
            size="small"
            :data-test-id="`copilot-field-${f.key}-user`"
            @update:model-value="change(f, $event || '')"
            @select="$emit('change', f.key, String($event.userID), $event.label)"
          />
          <ModelField
            v-else-if="f.type === 'model'"
            :model-value="f.value"
            :provider-id="f.providerID"
            :placeholder="f.placeholder"
            :fallback="$t('project.console.copilot.fields.modelFallback')"
            :input-id="inputId(f)"
            @update:model-value="change(f, $event)"
          />
          <span
            v-if="f.error"
            class="text-xs font-medium"
            :class="ERROR"
            data-test-id="copilot-field-error"
          >
            {{ f.error }}
          </span>
        </FormField>
      </div>
    </div>
    <p
      v-for="(n, i) in notes"
      :key="i"
      class="text-xs text-muted-color"
      data-test-id="copilot-fields-note"
    >
      {{ n }}
    </p>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import FormField from '../../components/shared/FormField.vue'
import TagInput from '../../components/shared/TagInput.vue'
import ModelField from './ModelField.vue'

// Step kind `fields`: labelled inputs on a three-column grid, each a `text`,
// `textarea`, `select` (options may be `disabled`), `multiselect` (several of
// the options), `tags` (free entries),
// `user` (a person found by search; picking one also hands on their name) or
// `model` (an LLM provider's model, given `providerID`), with a hint and an
// optional error under it; a `wide` field takes the whole row. Notes follow
// the grid.
defineProps({
  // [{ key, type, label, value, options, placeholder, hint, error, wide, providerID }]
  fields: { type: Array, required: true },
  notes: { type: Array, default: () => [] },
})

const emit = defineEmits(['change'])

const { CInputUser } = components

const ERROR = hue('red').text

const inputId = f => `copilot-field-${f.key}-input`

const change = (f, value) => emit('change', f.key, value)
</script>
