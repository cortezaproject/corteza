<template>
  <Button
    size="small"
    :severity="active ? undefined : 'secondary'"
    :variant="active ? undefined : 'outlined'"
    :aria-label="ariaLabel"
    :title="ariaLabel"
    data-test-id="version-picker"
    @click="onClick"
  >
    <template v-if="current">
      <i :class="VERSION_ICON[current.state]" class="text-xs" />
      <span class="whitespace-nowrap" data-test-id="topbar-version">
        {{ current.label }}
        <span class="version-picker__state">· {{ stateLabel(current.state) }}</span>
      </span>
    </template>
    <span v-else>{{ $t('project.console.topbar.versions') }}</span>
    <i v-if="active" class="pi pi-chevron-down text-xs" />
  </Button>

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
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { VERSION_ICON, VERSION_TONE } from '../stores/console'
import StatusPill from './StatusPill.vue'

// The Versions button, labelled with the open version and its state. Outside
// versions mode a click enters it; inside, it opens the list of every version
// with its state, the live one reading "Current". Picking one emits it. In a
// top bar narrower than 1000px the label keeps the version and its state icon.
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

const ariaLabel = computed(() =>
  props.current
    ? t('project.console.topbar.versionsOpen', {
        version: props.current.label,
        state: stateLabel(props.current.state),
      })
    : t('project.console.topbar.versions'),
)

const onClick = event => (props.active ? popover.value?.toggle(event) : emit('enter'))

const pick = v => {
  emit('select', v)
  popover.value?.hide()
}
</script>

<style scoped>
@container (max-width: 1000px) {
  .version-picker__state {
    display: none;
  }
}
</style>
