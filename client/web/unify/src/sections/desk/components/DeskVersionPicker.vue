<template>
  <Button
    size="small"
    severity="secondary"
    variant="outlined"
    :aria-label="ariaLabel"
    :title="ariaLabel"
    aria-haspopup="listbox"
    :aria-expanded="open ? 'true' : 'false'"
    v-bind="$attrs"
    @click="popover?.toggle($event)"
  >
    <i :class="iconOf(picked)" class="text-xs" />
    <span class="whitespace-nowrap" data-test-id="desk-version-label">{{ picked?.label }}</span>
    <i class="pi pi-chevron-down text-xs" />
  </Button>

  <Popover ref="popover" @show="open = true" @hide="open = false">
    <div
      class="flex flex-col min-w-60"
      role="listbox"
      :aria-label="label"
      data-test-id="desk-version-menu"
    >
      <div class="px-2 py-1 text-sm font-semibold text-muted-color">{{ label }}</div>
      <template v-for="(option, index) in options" :key="option.value">
        <div
          v-if="index > 0 && option.state && !options[index - 1].state"
          class="my-1 border-t border-surface"
          role="separator"
        />
        <button
          type="button"
          role="option"
          :aria-selected="option.value === modelValue ? 'true' : 'false'"
          class="flex items-center gap-3 px-2 py-2 rounded-lg text-start hover:bg-emphasis"
          :class="option.value === modelValue ? 'bg-emphasis' : ''"
          :data-test-id="`desk-version-option-${option.value}`"
          @click="pick(option)"
        >
          <i
            class="pi pi-check text-xs w-3"
            :class="option.value === modelValue ? 'text-color' : 'invisible'"
          />
          <span class="flex-1 whitespace-nowrap text-sm text-color">
            {{ option.name || option.label }}
          </span>
          <StatusPill
            v-if="option.state"
            :tone="VERSION_TONE[option.state]"
            :icon="VERSION_ICON[option.state]"
          >
            {{ $t(`project.console.version.${option.state}`) }}
          </StatusPill>
        </button>
      </template>
    </div>
  </Popover>
</template>

<script setup>
import { computed, ref } from 'vue'
import StatusPill from '../../project/components/StatusPill.vue'
import { VERSION_ICON, VERSION_TONE } from '../../project/stores/console'

// The Service Desk's version scope, drawn like the project console's version
// button: the picked option on one line under its state's icon, and a list
// of the scope options (Live versions, every version) above the versions
// themselves, each named with its state as a pill. An option is
// `{ value, label, name?, state? }`: `label` is how it reads picked, `name`
// how a version reads beside its pill.
defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: { type: String, default: '' },
  options: { type: Array, required: true },
  // The list's heading and the button's accessible name
  label: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue'])

const popover = ref(null)
const open = ref(false)

const picked = computed(
  () => props.options.find(o => o.value === props.modelValue) || props.options[0],
)

const iconOf = option => VERSION_ICON[option?.state] || 'pi pi-filter'

const ariaLabel = computed(() =>
  picked.value ? `${props.label}: ${picked.value.label}` : props.label,
)

function pick(option) {
  emit('update:modelValue', option.value)
  popover.value?.hide()
}
</script>
