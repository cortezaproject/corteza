<template>
  <div class="flex flex-col gap-3">
    <p v-if="note" class="text-xs text-muted-color" data-test-id="companion-journey-note">
      {{ note }}
    </p>

    <div class="flex flex-col gap-2">
      <div
        v-for="(r, i) in rows"
        :key="r.key"
        class="flex flex-col gap-2.5 px-3 py-2.5 rounded-lg border border-surface bg-surface"
        :data-test-id="`companion-journey-${i}`"
      >
        <div class="flex items-center gap-2.5 flex-wrap">
          <span class="w-16 shrink-0 text-xs font-bold uppercase tracking-wider text-muted-color">
            {{ r.tag }}
          </span>
          <InputText
            :model-value="r.name"
            size="small"
            class="flex-1 min-w-40"
            :placeholder="labels.name"
            :aria-label="labels.name"
            :invalid="!r.name.trim()"
            data-test-id="companion-journey-name"
            @update:model-value="$emit('name', i, $event)"
          />
          <CInputSelect
            :model-value="r.type"
            :options="types"
            option-value="value"
            :show-clear="false"
            size="small"
            class="w-48"
            :aria-label="labels.type"
            data-test-id="companion-journey-type"
            @update:model-value="$event && $emit('type', i, $event)"
          />
          <Button
            v-tooltip.bottom="labels.remove"
            :aria-label="labels.remove"
            icon="pi pi-trash"
            size="small"
            severity="danger"
            variant="outlined"
            data-test-id="companion-journey-delete"
            @click="$emit('remove', i)"
          />
        </div>

        <label v-if="r.type === 'static_message'" class="flex flex-col gap-1 sm:pl-20">
          <span class="text-xs font-bold uppercase tracking-wide text-muted-color">
            {{ labels.message }}
          </span>
          <Textarea
            :model-value="r.message"
            :placeholder="labels.messagePlaceholder"
            rows="2"
            auto-resize
            class="w-full text-sm"
            data-test-id="companion-journey-message"
            @update:model-value="$emit('message', i, $event)"
          />
        </label>

        <div v-else-if="r.type === 'form'" class="flex flex-col gap-2 sm:pl-20">
          <span class="text-xs font-bold uppercase tracking-wide text-muted-color">
            {{ labels.fields }}
          </span>
          <p v-if="!r.fields.length" class="text-xs text-muted-color">{{ labels.noFields }}</p>
          <div
            v-for="(f, k) in r.fields"
            :key="f.key"
            class="flex items-center gap-2 flex-wrap"
            :data-test-id="`companion-journey-field-${k}`"
          >
            <InputText
              :model-value="f.label"
              size="small"
              class="flex-1 min-w-40"
              :placeholder="labels.fieldLabel"
              :aria-label="labels.fieldLabel"
              :invalid="!f.label.trim()"
              data-test-id="companion-journey-field-label"
              @update:model-value="$emit('field', i, k, { label: $event })"
            />
            <CInputSelect
              :model-value="f.type"
              :options="fieldTypes"
              option-label="label"
              option-value="value"
              size="small"
              class="w-36"
              :aria-label="labels.fieldType"
              data-test-id="companion-journey-field-type"
              @update:model-value="$emit('field', i, k, { type: $event })"
            />
            <label class="inline-flex items-center gap-2 shrink-0">
              <ToggleSwitch
                :model-value="f.required"
                data-test-id="companion-journey-field-required"
                @update:model-value="$emit('field', i, k, { required: $event })"
              />
              <span class="text-xs text-muted-color">{{ labels.required }}</span>
            </label>
            <Button
              v-tooltip.bottom="labels.removeField"
              :aria-label="labels.removeField"
              icon="pi pi-times"
              size="small"
              severity="secondary"
              variant="text"
              data-test-id="companion-journey-field-remove"
              @click="$emit('removeField', i, k)"
            />
          </div>
          <AddRow
            :placeholder="labels.addFieldPlaceholder"
            :label="labels.addField"
            test-id="companion-journey-field-add"
            @add="$emit('addField', i, $event)"
          />
          <label class="flex items-center gap-2 flex-wrap">
            <span class="text-xs font-bold uppercase tracking-wide text-muted-color">
              {{ labels.submit }}
            </span>
            <InputText
              :model-value="r.submitLabel"
              size="small"
              class="w-48"
              :placeholder="labels.submitPlaceholder"
              data-test-id="companion-journey-submit"
              @update:model-value="$emit('submit', i, $event)"
            />
          </label>
        </div>

        <p v-else class="text-xs text-muted-color sm:pl-20">{{ labels.conversation }}</p>

        <span
          v-if="r.error"
          class="text-xs font-medium sm:pl-20"
          :class="ERROR"
          data-test-id="companion-journey-error"
        >
          {{ r.error }}
        </span>
      </div>
    </div>

    <AddRow
      v-if="add"
      :placeholder="add.placeholder"
      :label="add.label"
      test-id="companion-journey-add"
      accent
      @add="$emit('add', $event)"
    />
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import AddRow from './AddRow.vue'

// Step kind `journey`: one editable row per step — its name, its type and
// remove — with what the step holds under it: a Message's text, or a Form's
// fields (label, type, required) and its button. A row to add one more
// step follows.
defineProps({
  note: { type: String, default: '' },
  // [{ key, tag, name, type, message, fields: [{ key, label, type, required }], submitLabel, error }]
  rows: { type: Array, required: true },
  // [{ value, label, icon }]
  types: { type: Array, default: () => [] },
  // [{ value, label }]
  fieldTypes: { type: Array, default: () => [] },
  // { placeholder, label }
  add: { type: Object, default: null },
  // { name, type, remove, message, messagePlaceholder, fields, noFields, fieldLabel,
  //   fieldType, required, removeField, addField, addFieldPlaceholder, submit,
  //   submitPlaceholder, conversation }
  labels: { type: Object, default: () => ({}) },
})

defineEmits([
  'name',
  'type',
  'remove',
  'add',
  'message',
  'submit',
  'addField',
  'field',
  'removeField',
])

const { CInputSelect } = components

const ERROR = hue('red').text
</script>
