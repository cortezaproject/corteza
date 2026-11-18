<template>
  <Button
    size="small"
    severity="secondary"
    class="version-picker"
    :aria-label="ariaLabel"
    :title="ariaLabel"
    data-test-id="version-picker"
    @click="onClick"
  >
    <template v-if="current">
      <span class="whitespace-nowrap font-semibold" data-test-id="topbar-version">
        {{ current.label }}
      </span>
      <StatusPill :tone="VERSION_TONE[current.state]" :icon="VERSION_ICON[current.state]">
        {{ stateLabel(current.state) }}
      </StatusPill>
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
        class="flex items-center gap-3 px-2 py-2 rounded-lg text-start hover:bg-emphasis"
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
      <div v-if="start || (exportable && current)" class="mt-1 pt-1 border-t border-surface">
        <Button
          v-if="start"
          :label="$t('project.console.version.start', { version: start })"
          icon="pi pi-plus"
          severity="secondary"
          text
          size="small"
          class="w-full justify-start"
          data-test-id="version-start"
          @click="startVersion"
        />
        <Button
          v-if="exportable && current"
          :label="$t('project.console.version.export', { version: current.label })"
          icon="pi pi-download"
          severity="secondary"
          text
          size="small"
          class="w-full justify-start"
          data-test-id="version-export"
          @click="exportVersion"
        />
      </div>
    </div>
  </Popover>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { VERSION_ICON, VERSION_TONE } from '../stores/console'
import StatusPill from './StatusPill.vue'

// The Versions button, labelled with the open version and its state's pill.
// Outside versions mode a click enters it; inside, it opens the list of every
// version with its state, the live one reading "Current". Picking one emits it.
// `exportable` adds a row under the list that asks to export the open version
// as a project package. `start` is the label the chain's next draft would
// take: a row that asks to start it, absent when empty.
const props = defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  active: { type: Boolean, default: false },
  exportable: { type: Boolean, default: false },
  start: { type: String, default: '' },
})

const emit = defineEmits(['select', 'enter', 'export', 'start'])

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

const startVersion = () => {
  emit('start')
  popover.value?.hide()
}

const exportVersion = () => {
  emit('export', props.current)
  popover.value?.hide()
}
</script>

<style scoped>
/* The surface's own fill and border, as the top bar's selects draw them: it
   stands off the bar without reading as a primary action. */
.version-picker {
  background: var(--p-content-background);
  border-color: var(--p-content-border-color);
  color: var(--p-text-color);
}
.version-picker:not(:disabled):hover {
  background: var(--p-content-hover-background);
  border-color: var(--p-content-border-color);
  color: var(--p-text-color);
}
</style>
