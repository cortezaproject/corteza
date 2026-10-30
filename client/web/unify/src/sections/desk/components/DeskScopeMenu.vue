<template>
  <Button
    size="small"
    :severity="primary ? undefined : 'secondary'"
    :variant="primary ? undefined : 'outlined'"
    :aria-label="label"
    :title="label"
    :data-test-id="testId"
    @click="popover.toggle($event)"
  >
    <slot name="icon" />
    <span
      class="max-w-72 whitespace-normal break-words text-left"
      :class="{ 'hidden md:inline': compact }"
    >
      {{ current?.label }}
    </span>
    <i class="pi pi-chevron-down text-xs" />
  </Button>

  <Popover ref="popover">
    <div
      class="flex flex-col min-w-60 max-w-96 max-h-96 overflow-auto"
      role="listbox"
      :aria-label="label"
    >
      <div class="px-2 py-1 text-sm font-semibold text-muted-color" aria-hidden="true">
        {{ label }}
      </div>
      <button
        v-for="o in options"
        :key="o.value"
        type="button"
        role="option"
        :aria-selected="o.value === modelValue"
        class="flex items-center gap-3 px-2 py-2 rounded-lg text-left hover:bg-emphasis"
        :class="o.value === modelValue ? 'bg-emphasis' : ''"
        :data-test-id="`${testId}-option`"
        @click="pick(o)"
      >
        <i
          class="pi pi-check text-xs w-3"
          :class="o.value === modelValue ? 'text-color' : 'invisible'"
        />
        <span class="flex-1 text-body">{{ o.label }}</span>
      </button>
    </div>
  </Popover>
</template>

<script setup>
import { computed, ref } from 'vue'

// A top-bar pill naming the picked option, in the look of the project
// console's version picker, opening the list of `options` with the picked one
// checked. `primary` draws it filled; `compact` keeps only its icon below md.
const props = defineProps({
  modelValue: { type: String, default: '' },
  options: { type: Array, required: true },
  label: { type: String, required: true },
  primary: { type: Boolean, default: false },
  compact: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

const emit = defineEmits(['update:modelValue'])

const popover = ref(null)
const current = computed(() => props.options.find(o => o.value === props.modelValue))

const pick = o => {
  popover.value.hide()
  if (o.value !== props.modelValue) emit('update:modelValue', o.value)
}
</script>
