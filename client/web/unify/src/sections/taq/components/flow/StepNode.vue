<template>
  <div
    ref="nodeRef"
    class="flow-node group relative"
    :class="{ 'opacity-40': traceActive && !traceFrame }"
  >
    <Handle type="target" :position="Position.Top" />

    <Card
      class="peer rounded-border overflow-hidden border hover:scale-[1.02] hover:shadow transition-all cursor-pointer"
      :class="[
        selected ? '!border-primary scale-[1.02] shadow' : '',
        !selected && traceFrame?.error ? '!border-red-500' : '',
        !selected && traceFrame && !traceFrame.error ? '!border-green-500' : '',
        !selected && !traceFrame && !traceActive ? 'border-surface' : '',
      ]"
      :style="{ width: `${NODE_DIMENSIONS.WIDTH}px` }"
      :pt="{ body: { class: 'p-2' } }"
      @mouseenter="onMouseEnter"
      @mouseleave="onMouseLeave"
    >
      <template #content>
        <div class="flex items-start gap-3">
          <TaqTile
            :icon="freshNode.data?.icon"
            :fallback="DEFAULT_ICONS.ACTION"
            :hue="tile.hue"
            :connector="tile.connector"
            :solid="selected"
            data-node-part="icon"
          />
          <div class="flex-1 min-w-0 min-h-10 flex flex-col justify-center">
            <div class="flex items-start gap-1">
              <div class="flex-1 min-w-0">
                <span
                  class="block font-medium leading-tight text-color min-w-0 whitespace-normal break-words"
                  data-node-part="name"
                >
                  {{ freshNode.data?.label || $t('builder.nodes.step') }}
                </span>
              </div>
              <Button
                v-if="!readOnly"
                icon="pi pi-ellipsis-v"
                text
                size="small"
                severity="secondary"
                class="shrink-0 transition-opacity !w-7 !h-7 -my-1.5"
                :aria-label="$t('builder.nodes.menu.open')"
                :class="menuOpen ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'"
                @click.stop="toggle"
              />
            </div>
            <div v-if="freshNode.data?.description" class="text-description mt-0.5">
              {{ freshNode.data.description }}
            </div>
          </div>
        </div>
      </template>
    </Card>
    <IssueBadge :node-id="id" :selected="selected" />

    <Menu
      ref="menuRef"
      :model="menuItems"
      :popup="true"
      @show="menuOpen = true"
      @hide="menuOpen = false"
    />

    <StepPreviewPopover
      :visible="showPreview || alwaysShowPreview"
      :node="freshNode"
      :functions="functions"
      :nodes="nodes"
      :always-show="alwaysShowPreview"
      :node-el="nodeRef"
    />

    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<script setup>
import TaqTile from '@/sections/taq/components/common/TaqTile.vue'
import { stepTile } from '@/sections/taq/config/categories'
import IssueBadge from '@/sections/taq/components/flow/IssueBadge.vue'
import StepPreviewPopover from '@/sections/taq/components/flow/StepPreviewPopover.vue'
import { NODE_DIMENSIONS } from '@/sections/taq/utils/flow-constants'
import { DEFAULT_ICONS } from '@planetcrust/human-js/src/automation/types/icon'
import { Handle, Position } from '@vue-flow/core'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'

// A read-only TAQ offers no Replace or Delete.
const readOnly = inject('taq-read-only', ref(false))

const props = defineProps({
  id: { type: String, required: true },
  data: { type: Object, required: true },
  selected: { type: Boolean, default: false },
  functions: { type: Array, default: () => [] },
  nodes: { type: Array, default: () => [] },
  alwaysShowPreview: { type: Boolean, default: false },
  traceFrame: { type: Object, default: null },
  traceActive: { type: Boolean, default: false },
})

const emit = defineEmits(['delete', 'replace'])
const { t } = useI18n()
const nodeRef = ref(null)
const menuRef = ref()
const menuOpen = ref(false)
const showPreview = ref(false)
let hoverTimer = null

// Look up the freshest node data from the nodes array (not VueFlow's potentially stale prop)
const freshNode = computed(() => {
  return props.nodes.find(n => n.id === props.id) || { type: 'step', data: props.data }
})

// The hue of the node's tile: its category's.
const tile = computed(() => stepTile(freshNode.value.data?.nodeType, props.functions))

const menuItems = [
  {
    label: t('builder.nodes.menu.replace'),
    icon: 'pi pi-sync',
    command: () => emit('replace', props.id),
  },
  {
    label: t('builder.nodes.menu.delete'),
    icon: 'pi pi-trash',
    class: 'text-red-500',
    command: () => emit('delete', props.id),
  },
]

function toggle(event) {
  menuRef.value.toggle(event)
}

function onMouseEnter() {
  hoverTimer = setTimeout(() => {
    showPreview.value = true
  }, 150)
}

function onMouseLeave() {
  clearTimeout(hoverTimer)
  showPreview.value = false
}
</script>
