<template>
  <div class="flex flex-col gap-3">
    <div
      v-if="pager"
      class="flex items-center gap-3 flex-wrap px-3 py-2 rounded-lg ring-1 ring-inset"
      :class="PAGER"
      data-test-id="companion-pager"
    >
      <span
        class="shrink-0 text-xs font-bold uppercase tracking-wider"
        :class="ACCENT"
        data-test-id="companion-pager-step"
      >
        {{ pager.step }}
      </span>
      <span
        class="flex-1 min-w-24 text-base font-bold text-color whitespace-normal break-words"
        data-test-id="companion-pager-title"
      >
        {{ pager.title }}
      </span>
      <Button
        :label="pager.prevLabel"
        size="small"
        severity="secondary"
        variant="outlined"
        :disabled="!pager.canPrev"
        data-test-id="companion-pager-prev"
        @click="$emit('prev')"
      />
      <Button
        :label="pager.nextLabel"
        size="small"
        severity="secondary"
        :disabled="!pager.canNext"
        data-test-id="companion-pager-next"
        @click="$emit('next')"
      />
    </div>

    <p v-if="note" class="text-xs text-muted-color" data-test-id="companion-rows-note">
      {{ note }}
    </p>

    <div class="flex flex-col gap-2">
      <div
        v-for="(r, i) in rows"
        :key="r.key"
        class="flex items-center gap-2.5 flex-wrap px-3 py-2 rounded-lg border border-surface bg-surface"
        :data-test-id="`companion-row-${i}`"
      >
        <span class="w-16 shrink-0 text-xs font-bold uppercase tracking-wider text-muted-color">
          {{ r.tag }}
        </span>
        <span v-tooltip.bottom="r.locked ? labels.locked : undefined" class="flex-1 min-w-40 flex">
          <InputText
            :model-value="r.label"
            size="small"
            class="w-full"
            :readonly="r.locked"
            :disabled="r.locked"
            :placeholder="labels.name"
            :aria-label="labels.name"
            data-test-id="companion-row-name"
            @update:model-value="$emit('label', i, $event)"
          />
        </span>
        <CInputSelect
          :model-value="r.kind"
          :options="kinds"
          option-value="value"
          option-look="chip"
          :show-clear="false"
          size="small"
          class="w-48"
          :aria-label="labels.kind"
          data-test-id="companion-row-kind"
          @update:model-value="$event && $emit('kind', i, $event)"
        />
        <CInputSelect
          v-if="r.kind === 'Record'"
          :model-value="r.target"
          :options="r.targets"
          option-value="value"
          option-look="chip"
          :show-clear="false"
          :placeholder="labels.noTarget"
          size="small"
          class="w-48"
          :aria-label="labels.target"
          data-test-id="companion-row-target"
          @update:model-value="$emit('target', i, $event || '')"
        />
        <label v-if="r.multiAllowed" class="inline-flex items-center gap-2 shrink-0">
          <ToggleSwitch
            :model-value="r.multi"
            data-test-id="companion-row-multi"
            @update:model-value="$emit('multi', i, $event)"
          />
          <span class="text-xs text-muted-color">{{ labels.multi }}</span>
        </label>
        <Button
          v-if="r.removable"
          v-tooltip.bottom="labels.remove"
          :aria-label="labels.remove"
          icon="pi pi-trash"
          size="small"
          severity="danger"
          variant="outlined"
          data-test-id="companion-row-delete"
          @click="$emit('remove', i)"
        />
        <div v-if="r.kind === 'Select'" class="basis-full flex flex-col gap-1">
          <span class="text-xs font-semibold text-muted-color">{{ labels.options }}</span>
          <TagInput
            :model-value="r.options || []"
            :placeholder="labels.optionsPlaceholder"
            test-id="companion-row-options"
            @update:model-value="$emit('options', i, $event)"
          />
        </div>
      </div>
    </div>

    <AddRow
      v-if="add"
      :placeholder="add.placeholder"
      :label="add.label"
      test-id="companion-rows-add"
      accent
      @add="$emit('add', $event)"
    />
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import TagInput from '../../components/shared/TagInput.vue'
import AddRow from './AddRow.vue'

// Step kind `rows`: one editable row per item — its name (read-only when
// `locked`), its kind, for a relation the module it points at, for a choice
// field its options, Multiple where the kind allows it, and remove — under
// an optional pager through several groups, with a row to add one more.
defineProps({
  // { step, title, canPrev, canNext, prevLabel, nextLabel }
  pager: { type: Object, default: null },
  note: { type: String, default: '' },
  // [{ key, tag, label, locked, kind, target, targets, options, multi, multiAllowed, removable }]
  rows: { type: Array, required: true },
  // Field kinds as type chips: [{ value, label, icon }]
  kinds: { type: Array, default: () => [] },
  // { placeholder, label }
  add: { type: Object, default: null },
  // { name, locked, kind, target, noTarget, multi, remove, options, optionsPlaceholder }
  labels: { type: Object, default: () => ({}) },
})

defineEmits(['prev', 'next', 'label', 'kind', 'target', 'multi', 'options', 'remove', 'add'])

const { CInputSelect } = components

const PAGER = [hue('purple').bg, hue('purple').ring].join(' ')
const ACCENT = hue('purple').text
</script>
