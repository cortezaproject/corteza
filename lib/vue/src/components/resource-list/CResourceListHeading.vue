<template>
  <!-- Same shape as a project pane header -->
  <header class="flex items-start gap-3 p-3 border-b" data-test-id="resource-list-intro">
    <span
      v-if="glyph"
      class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
      :class="tint"
      data-list-part="icon"
    >
      <i :class="glyph" />
    </span>
    <div class="flex-1 min-w-0 self-center">
      <h2
        class="text-lg font-semibold leading-tight text-color whitespace-normal break-words"
        data-list-part="title"
      >
        {{ title }}
      </h2>
      <p
        v-if="description"
        class="text-sm text-muted-color mt-0.5 whitespace-normal break-words"
        data-list-part="description"
      >
        {{ description }}
      </p>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { tile } from '../../utils/hues'
import { resourceKind } from '../../utils/resourceKinds'

// A list's heading band: icon, title and a one-line description. CResourceList
// shows it from its own props; a list rendered another way, such as a card
// grid, puts it at the top of its toolbar card. A `resource` (RBAC type) tile
// carries its kind's icon in its hue; a bare `icon` sits on a neutral tile.
const props = defineProps<{
  title: string
  icon?: string
  resource?: string
  description?: string
}>()

const kind = computed(() => resourceKind(props.resource))
const glyph = computed(() => props.icon || kind.value?.icon || '')
const tint = computed(() => (kind.value ? tile(kind.value.hue) : 'bg-emphasis text-muted-color'))
</script>
