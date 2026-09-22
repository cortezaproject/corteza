<template>
  <Button
    size="small"
    severity="secondary"
    variant="outlined"
    icon-pos="right"
    icon="pi pi-chevron-down"
    :label="buttonLabel"
    data-test-id="version-picker"
    @click="popover.toggle($event)"
  />

  <Popover ref="popover">
    <div class="flex flex-col min-w-60">
      <div class="px-2 py-1 text-sm font-semibold text-muted-color">
        {{ $t('project.console.version.label') }}
      </div>
      <button
        v-for="v in versions"
        :key="v.label"
        type="button"
        class="flex items-center gap-3 px-2 py-2 rounded-lg text-left hover:bg-emphasis"
        :class="current && current.label === v.label ? 'bg-emphasis' : ''"
        :data-test-id="`version-${v.label}`"
        @click="pick(v)"
      >
        <i
          class="pi pi-check text-xs w-3"
          :class="current && current.label === v.label ? 'text-color' : 'invisible'"
        />
        <span class="flex-1 text-sm text-color">{{ v.label }}</span>
        <StatusPill :tone="tone(v.state)" :icon="stateIcon(v.state)">
          {{ stateLabel(v.state) }}
        </StatusPill>
      </button>
    </div>
  </Popover>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import StatusPill from './StatusPill.vue'

// Version dropdown: every version of the project with its state; the active
// one reads "Current". Picking one emits its label.
const props = defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
})

const emit = defineEmits(['select'])

const { t } = useI18n()
const popover = ref(null)

const TONE = { active: 'live', draft: 'draft', archive: 'archive' }
const ICON = { active: 'pi pi-bolt', draft: 'pi pi-pencil', archive: 'pi pi-inbox' }

const tone = state => TONE[state] || 'neutral'
const stateIcon = state => ICON[state] || ''
const stateLabel = state =>
  state === 'active' ? t('project.console.version.current') : t(`project.console.version.${state}`)

const buttonLabel = computed(() =>
  props.current
    ? `${t('project.console.version.label')} · ${props.current.label} · ${stateLabel(props.current.state)}`
    : t('project.console.version.label'),
)

const pick = v => {
  emit('select', v.label)
  popover.value?.hide()
}
</script>
