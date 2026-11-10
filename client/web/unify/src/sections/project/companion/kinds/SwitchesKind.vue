<template>
  <div class="flex flex-col gap-2">
    <div
      v-for="s in rows"
      :key="s.key"
      class="flex flex-col gap-2.5 rounded-lg ring-1 ring-inset"
      :class="[s.on ? ON : 'bg-surface ring-surface', s.sub ? 'ml-10 px-2.5 py-2' : 'p-3']"
      :data-test-id="`companion-switch-${s.key}`"
      :data-state="s.on ? 'on' : 'off'"
    >
      <div class="flex items-start gap-3">
        <button
          v-if="s.subs"
          type="button"
          class="shrink-0 w-7 h-7 mt-0.5 grid place-items-center rounded-md border border-surface bg-surface text-muted-color hover:text-color"
          :title="s.openLabel"
          :aria-label="s.openLabel"
          :aria-expanded="s.open ? 'true' : 'false'"
          :data-test-id="`companion-switch-open-${s.key}`"
          @click="$emit('open', s.key)"
        >
          <i :class="s.open ? 'pi pi-chevron-down' : 'pi pi-chevron-right'" class="text-xs" />
        </button>
        <label class="flex-1 min-w-0 flex items-center gap-3 cursor-pointer">
          <span class="flex-1 min-w-0">
            <span class="flex items-center gap-2 flex-wrap">
              <span class="text-sm text-color" :class="s.sub ? 'font-medium' : 'font-semibold'">
                {{ s.label }}
              </span>
              <CPill v-if="s.tag" :tone="TONES[s.tagTone] || 'neutral'">{{ s.tag }}</CPill>
            </span>
            <span class="block text-caption mt-0.5">
              {{ s.note }}
            </span>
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
      </div>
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
import { computed } from 'vue'

// Step kind `switches`: one row per on/off decision, with what it does and a
// tag; a switch that is on may carry one `input` (a `select` or a text box)
// that belongs to it. A `locked` switch cannot be turned. A switch with `subs`
// has a chevron that opens them under it, each a switch of its own; `open`
// says whether they show, and the chevron emits `open` with the switch's key;
// open, they list as rows of their own, indented under it.
const props = defineProps({
  // [{ key, label, note, tag, tagTone, on, locked, input: { key, type, label, value, options,
  //    placeholder, error }, subs: [{ key, label, note, tag, tagTone, on }], open, openLabel }]
  switches: { type: Array, required: true },
  note: { type: String, default: '' },
})

defineEmits(['toggle', 'change', 'open'])

// The switches, each followed by its sub-switches while it is open.
const rows = computed(() =>
  props.switches.flatMap(s => [
    s,
    ...(s.subs && s.open ? s.subs.map(sub => ({ ...sub, sub: true })) : []),
  ]),
)

const { CInputSelect, CPill } = components

const ON = [hue('purple').bg, hue('purple').ring].join(' ')
const ERROR = hue('red').text

// A tag's tone by what it says.
const TONES = { required: 'red', suggested: 'purple', neutral: 'neutral' }
</script>
