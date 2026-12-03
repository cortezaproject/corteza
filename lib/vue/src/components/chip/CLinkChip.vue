<template>
  <a
    v-if="url && readable"
    :href="url"
    :class="classes"
    :data-kind="kind"
    data-testid="link-chip"
    @click.prevent.stop="emit('open', url)"
  >
    <span :class="look.tile"><i :class="look.icon" aria-hidden="true" /></span>
    <span class="link-chip-label">{{ label }}</span>
    <span
      v-if="pill"
      class="link-chip-status"
      data-testid="link-chip-status"
      :style="{ backgroundColor: pill.background, color: pill.color }"
    >
      {{ pill.text }}
    </span>
  </a>
  <span v-else :class="classes" :data-kind="kind" data-testid="link-chip">
    <span :class="look.tile"><i :class="look.icon" aria-hidden="true" /></span>
    <span class="link-chip-label">{{ label }}</span>
    <span
      v-if="pill"
      class="link-chip-status"
      data-testid="link-chip-status"
      :style="{ backgroundColor: pill.background, color: pill.color }"
    >
      {{ pill.text }}
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { chipStatus, chipTile } from '../../utils/links'

// Something in @Human drawn as a reply draws a link to it: its kind's tile,
// its name and its status. A link only where the reader may open it; muted,
// naming only its kind, when they may not read it. Compact, for a table
// cell, it has no border and no status. Opening goes through `open`.
defineOptions({ name: 'CLinkChip' })

const props = withDefaults(
  defineProps<{
    // The resource kind, as RESOURCE_KINDS keys it (compose:record, system:user).
    kind: string
    label: string
    readable?: boolean
    url?: string
    status?: string
    statusStyle?: { backgroundColor?: string; textColor?: string }
    compact?: boolean
  }>(),
  { readable: true, url: '', status: '', statusStyle: undefined, compact: false },
)

const emit = defineEmits<{ open: [url: string] }>()

const look = computed(() => chipTile(props.kind, props.readable))
const pill = computed(() =>
  props.compact
    ? undefined
    : chipStatus({
        url: props.url,
        readable: props.readable,
        status: props.status,
        statusStyle: props.statusStyle,
      }),
)
const classes = computed(() => [
  'link-chip',
  { 'link-chip-muted': !props.readable, 'link-chip-compact': props.compact },
])
</script>
