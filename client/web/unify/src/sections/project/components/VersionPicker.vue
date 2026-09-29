<template>
  <Button
    size="small"
    :severity="active ? 'contrast' : 'secondary'"
    :variant="active ? undefined : 'outlined'"
    icon-pos="right"
    icon="pi pi-chevron-down"
    :label="$t('project.console.topbar.versions')"
    data-test-id="version-picker"
    @click="onClick"
  />

  <Popover ref="popover">
    <div class="flex flex-col min-w-60">
      <div class="px-2 py-1 text-sm font-semibold text-muted-color">
        {{ $t('project.console.version.label') }}
      </div>
      <button
        v-for="v in versions"
        :key="v.id"
        type="button"
        class="flex items-center gap-3 px-2 py-2 rounded-lg text-left hover:bg-emphasis"
        :class="current && current.id === v.id ? 'bg-emphasis' : ''"
        :data-test-id="`version-${v.label}`"
        @click="pick(v)"
      >
        <i
          class="pi pi-check text-xs w-3"
          :class="current && current.id === v.id ? 'text-color' : 'invisible'"
        />
        <span class="flex-1 text-sm text-color">{{ v.label }}</span>
        <StatusPill :tone="VERSION_TONE[v.state]" :icon="VERSION_ICON[v.state]">
          {{ stateLabel(v.state) }}
        </StatusPill>
      </button>
    </div>
  </Popover>
</template>

<script setup>
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { VERSION_ICON, VERSION_TONE } from '../stores/console'
import StatusPill from './StatusPill.vue'

// The Versions button. Outside versions mode a click enters it; inside, it
// opens the list of every version with its state, the live one reading
// "Current". Picking one emits it.
const props = defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  active: { type: Boolean, default: false },
})

const emit = defineEmits(['select', 'enter'])

const { t } = useI18n()
const popover = ref(null)

const stateLabel = state =>
  state === 'active' ? t('project.console.version.current') : t(`project.console.version.${state}`)

const onClick = event => (props.active ? popover.value?.toggle(event) : emit('enter'))

const pick = v => {
  emit('select', v)
  popover.value?.hide()
}
</script>
