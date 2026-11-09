<template>
  <div class="flex flex-col gap-2" data-test-id="change-type">
    <span
      id="change-type-label"
      class="font-semibold text-muted-color text-sm uppercase tracking-wide"
    >
      {{ $t(`${BASE}.label`) }}
    </span>
    <div
      class="grid grid-cols-1 sm:grid-cols-2 gap-2"
      role="radiogroup"
      aria-labelledby="change-type-label"
    >
      <button
        v-for="type in CHANGE_TYPES"
        :key="type"
        type="button"
        role="radio"
        :aria-checked="type === modelValue"
        class="flex items-start gap-3 rounded-lg border px-3 py-2.5 text-left transition-colors"
        :class="
          type === modelValue ? 'border-primary bg-emphasis' : 'border-surface hover:bg-emphasis'
        "
        :data-test-id="`change-type-${type}`"
        @click="$emit('update:modelValue', type)"
      >
        <i
          class="pi text-sm mt-1"
          :class="
            type === modelValue ? 'pi-check-circle text-primary' : 'pi-circle text-muted-color'
          "
          aria-hidden="true"
        />
        <span class="flex-1 min-w-0 flex flex-col gap-0.5">
          <span class="text-item-title">{{ $t(`${BASE}.${type}.name`) }}</span>
          <span class="text-caption whitespace-normal break-words">
            {{ $t(`${BASE}.${type}.what`) }}
          </span>
          <span class="text-xs font-semibold text-color">
            {{ $t(`${BASE}.target`, { target: targetOf(type) }) }}
          </span>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useChangeTypes } from '../../composables/useChangeTypes'
import { CHANGE_TYPES } from '../../config/approvals'
import { useConsoleStore } from '../../stores/console'

// The change type a gate request is raised as: normal, or an emergency the
// same approvers decide to the desk's shorter target. Each card says what
// the type means and the target it runs to.
defineProps({
  modelValue: { type: String, default: 'normal' },
})
defineEmits(['update:modelValue'])

const BASE = 'project.console.gates.changeType'

const store = useConsoleStore()
const { targetOf } = useChangeTypes()

onMounted(() => {
  if (!store.deskSettingsLoaded) store.loadDeskSettings().catch(() => {})
})
</script>
