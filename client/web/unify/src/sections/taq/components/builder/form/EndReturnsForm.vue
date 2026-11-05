<template>
  <div class="flex flex-col gap-3" data-test-id="taq-end-returns">
    <div class="font-semibold text-muted-color text-sm uppercase tracking-wide">
      {{ $t('builder.endReturns.title') }}
    </div>

    <p class="text-xs text-muted-color m-0">
      {{ $t('builder.endReturns.hint') }}
    </p>

    <CEmptyState v-if="!rows.length" size="sm">
      {{ $t('builder.endReturns.empty') }}
    </CEmptyState>

    <div v-else class="flex flex-col gap-2">
      <div class="flex gap-2 text-xs font-semibold text-muted-color uppercase tracking-wide">
        <span class="w-32 shrink-0">{{ $t('builder.endReturns.name') }}</span>
        <span class="flex-1">{{ $t('builder.endReturns.value') }}</span>
      </div>

      <div
        v-for="(row, index) in rows"
        :key="index"
        class="flex flex-col gap-1"
        data-test-id="taq-end-returns-row"
      >
        <div class="flex items-center gap-2">
          <InputText
            :model-value="row.target"
            size="small"
            class="w-32 shrink-0"
            :invalid="!!nameErrors[index]"
            :placeholder="$t('builder.endReturns.namePlaceholder')"
            :aria-label="$t('builder.endReturns.name')"
            @update:model-value="rename(index, $event)"
          />

          <div class="flex-1 min-w-0">
            <CReferenceChip
              v-if="row.scope"
              :label="row.expr"
              size="small"
              readonly
              @click="pickReference(row)"
              @clear="clearReference(index)"
            />
            <div v-else class="flex items-center gap-1">
              <InputText
                :model-value="row.value"
                size="small"
                class="w-full"
                :placeholder="$t('builder.endReturns.valuePlaceholder')"
                :aria-label="$t('builder.endReturns.value')"
                @update:model-value="setValue(index, $event)"
              />
              <Button
                icon="pi pi-link"
                text
                rounded
                size="small"
                severity="secondary"
                :title="$t('builder.form.referenceToggle')"
                :aria-label="$t('builder.form.referenceToggle')"
                @click.stop="pickReference(row)"
              />
            </div>
          </div>

          <Button
            icon="pi pi-trash"
            size="small"
            severity="danger"
            text
            class="shrink-0"
            :aria-label="$t('builder.endReturns.remove')"
            @click="removeRow(index)"
          />
        </div>
        <div v-if="nameErrors[index]" class="text-xs text-red-500 whitespace-normal break-words">
          {{ nameErrors[index] }}
        </div>
      </div>
    </div>

    <Button
      icon="pi pi-plus"
      size="small"
      severity="secondary"
      outlined
      class="w-full"
      :label="$t('builder.endReturns.add')"
      data-test-id="taq-end-returns-add"
      @click="addRow"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { components } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import CReferenceChip from './CReferenceChip.vue'
import { RETURNS_ARGUMENT, literalType, nextReturnName, returnRows } from './end-returns'

const { CEmptyState } = components

const { t } = useI18n()

const props = defineProps({
  // The End step's arguments: one per returned value, named by its target.
  arguments: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['update:arguments', 'toggleReference'])

const rows = computed(() => returnRows(props.arguments))

const nameErrors = computed(() => {
  const errors = {}
  const seen = new Map()
  rows.value.forEach((row, i) => {
    const name = (row.target || '').trim()
    if (!name) {
      errors[i] = t('builder.endReturns.errors.nameRequired')
      return
    }
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) {
      errors[i] = t('builder.endReturns.errors.nameInvalid')
      return
    }
    if (seen.has(name)) {
      errors[i] = t('builder.endReturns.errors.nameDuplicate')
      const first = seen.get(name)
      if (!errors[first]) errors[first] = t('builder.endReturns.errors.nameDuplicate')
    } else {
      seen.set(name, i)
    }
  })
  return errors
})

function emitRows(next) {
  emit('update:arguments', next)
}

function patchRow(index, patch) {
  emitRows(rows.value.map((r, i) => (i === index ? { ...r, ...patch } : r)))
}

function addRow() {
  emitRows([
    ...rows.value,
    {
      argumentName: RETURNS_ARGUMENT,
      target: nextReturnName(rows.value),
      type: 'String',
      value: '',
    },
  ])
}

function removeRow(index) {
  emitRows(rows.value.filter((_, i) => i !== index))
}

function rename(index, name) {
  patchRow(index, { target: name })
}

function setValue(index, value) {
  patchRow(index, { value, type: literalType(value), scope: undefined, expr: undefined })
}

function clearReference(index) {
  patchRow(index, { value: '', type: 'String', scope: undefined, expr: undefined })
}

function pickReference(row) {
  emit('toggleReference', { name: RETURNS_ARGUMENT, types: ['Any'], target: row.target })
}

// A reference picked in the panel for the row named target
function onReferenceSelect(_argumentName, { scope, source, types }, target) {
  const index = rows.value.findIndex(r => r.target === target)
  if (index === -1) return
  patchRow(index, { scope, expr: source, type: types?.[0] || 'Any', value: undefined })
}

defineExpose({ onReferenceSelect })
</script>
