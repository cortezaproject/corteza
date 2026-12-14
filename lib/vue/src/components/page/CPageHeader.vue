<template>
  <header class="bg-surface border border-surface rounded-xl min-w-0" data-page-header>
    <div v-if="hasHead" class="flex flex-wrap items-start gap-3 px-4 py-3" data-page-part="head">
      <Button
        v-if="back"
        v-tooltip.bottom="back"
        :aria-label="back"
        icon="pi pi-arrow-left"
        severity="secondary"
        variant="text"
        rounded
        class="-ms-3 shrink-0"
        data-page-part="back"
        :data-test-id="backTestId"
        @click="$emit('back')"
      />
      <slot name="tile">
        <CIconTile
          v-if="glyph && (bare || tint)"
          :icon="glyph"
          :hue="tint"
          :tile="bare ? 'bare' : 'solid'"
          data-page-part="icon"
        />
        <span
          v-else-if="glyph"
          class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg bg-emphasis text-muted-color"
          data-page-part="icon"
        >
          <i :class="glyph" />
        </span>
      </slot>
      <div class="flex-1 basis-48 min-w-0 min-h-10 flex flex-col justify-center">
        <h2
          class="text-lg font-semibold leading-tight text-color whitespace-normal break-words"
          data-page-part="title"
        >
          <slot name="title">{{ title }}</slot>
        </h2>
        <p
          v-if="description || $slots.description"
          class="text-description mt-0.5"
          data-page-part="description"
        >
          <slot name="description">{{ description }}</slot>
        </p>
      </div>
      <div
        v-if="$slots.actions"
        class="ms-auto shrink-0 min-h-10 flex flex-wrap items-center justify-end gap-2"
        data-page-part="actions"
      >
        <slot name="actions" />
      </div>
    </div>
    <div
      v-if="$slots.toolbar"
      :class="{ '[&>:first-child]:border-t-0': !hasHead }"
      data-page-part="toolbar"
    >
      <slot name="toolbar" />
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, useSlots } from 'vue'
import Button from 'primevue/button'
import CIconTile from '../card/CIconTile.vue'
import { resourceKind } from '../../utils/resourceKinds'
import { usePageHue } from '../../composables/usePageHue'

// The card a screen opens with: an icon tile, the title and a one-line
// description, `#actions` at its right (a count, a view switch, buttons), and
// under them the `#toolbar` bands, each drawing its own top hairline. A list
// puts its content below it, a table as a flush CPanel or cards on the page.
// The tile is filled in `hue`, else in the hue of the `resource` (RBAC type)
// kind, else in the screen's hue (usePageHue), else muted; the kind also gives
// its glyph and `icon` overrides that. When the title would get narrower
// than its basis the actions wrap below it. The title centres on the tile's
// height, not the row's, so actions wrapping onto several rows leave it beside
// the tile. Without a title it holds the toolbar alone. A `back` label puts an
// arrow before the tile that emits `back`, for an item opened from a list.
// `bare` draws the glyph alone, for an item that picked an icon and no colour.
defineOptions({ name: 'CPageHeader' })

const props = withDefaults(
  defineProps<{
    title?: string
    description?: string
    icon?: string
    hue?: string
    resource?: string
    bare?: boolean
    back?: string
    backTestId?: string
  }>(),
  {
    title: '',
    description: '',
    icon: '',
    hue: '',
    resource: '',
    bare: false,
    back: '',
    backTestId: 'page-back',
  },
)

defineEmits<{ back: [] }>()

const slots = useSlots()
const kind = computed(() => resourceKind(props.resource))
const glyph = computed(() => props.icon || kind.value?.icon || '')
const pageHue = usePageHue()
const tint = computed(() => props.hue || kind.value?.hue || pageHue.value)
const hasHead = computed(() => !!(props.title || slots.title))
</script>
