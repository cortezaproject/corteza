<template>
  <CardRoot
    :tag="tag"
    class="bg-surface border rounded-xl p-4 flex flex-col gap-3 text-left shadow-sm"
    :class="[
      active ? 'border-primary ring-1 ring-primary' : 'border-surface',
      clickable
        ? 'cursor-pointer transition hover:shadow-md hover:border-surface-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary'
        : '',
    ]"
    :type="tag === 'button' ? 'button' : undefined"
    :role="tag === 'div' ? 'button' : undefined"
    :tabindex="tag === 'div' ? 0 : undefined"
    :aria-current="active ? 'true' : undefined"
    @click="onClick"
    @keydown="onKeydown"
  >
    <div class="flex items-start gap-3">
      <span
        v-if="icon || $slots.icon"
        class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
        :class="tileClass"
        data-card-part="tile"
      >
        <slot name="icon"><i :class="icon" /></slot>
      </span>
      <div class="flex-1 min-w-0">
        <div
          class="text-base font-semibold leading-tight text-color whitespace-normal break-words"
          data-card-part="title"
        >
          <slot name="title">{{ title }}</slot>
        </div>
        <div
          v-if="subtitle || $slots.subtitle"
          class="text-xs text-muted-color mt-0.5"
          data-card-part="subtitle"
        >
          <slot name="subtitle">{{ subtitle }}</slot>
        </div>
      </div>
      <slot name="aside" />
    </div>

    <div
      v-if="$slots.default"
      class="flex-1 text-sm text-muted-color leading-relaxed whitespace-normal break-words"
      data-card-part="body"
    >
      <slot />
    </div>

    <div v-if="$slots.chips" class="flex items-center gap-2 flex-wrap" data-card-part="chips">
      <slot name="chips" />
    </div>
    <div
      v-if="$slots.buttons"
      class="flex items-center justify-end gap-2"
      data-card-part="buttons"
      @click.stop
      @keydown.stop
    >
      <slot name="buttons" />
    </div>

    <div
      v-if="hasFooter"
      class="flex items-center gap-2 pt-3 mt-auto border-t border-surface text-xs text-muted-color"
      data-card-part="footer"
    >
      <slot name="footer">
        <span class="flex-1 min-w-0 whitespace-normal break-words">
          <slot name="meta">{{ meta }}</slot>
        </span>
        <slot name="footer-end" />
        <div
          v-if="$slots.actions"
          class="flex items-center gap-1"
          data-card-part="actions"
          @click.stop
          @keydown.stop
        >
          <slot name="actions" />
        </div>
      </slot>
      <i v-if="clickable" class="pi pi-chevron-right text-xs shrink-0" data-card-part="chevron" />
    </div>
  </CardRoot>
</template>

<script setup lang="ts">
import { computed, h, useSlots, type FunctionalComponent } from 'vue'
import { hue as hueOf, tile as tileOf } from '../../utils/hues'

// A register card: icon tile, title and subtitle with pills top-right, a body
// excerpt, a row of chips and a footer line. A clickable card is a button that
// opens on click, Enter or Space. With an `actions` slot it is a div with the
// button role instead, since a button cannot hold other controls; the actions'
// own clicks and keys do not reach the card. A `buttons` slot is a
// right-aligned row of controls above the footer and makes it a div the same
// way. A clickable card ends its footer with a chevron, after the actions and
// after a footer of its own.
defineOptions({ name: 'CCard' })

export type CardTile = 'solid' | 'soft'

const props = withDefaults(
  defineProps<{
    title?: string
    subtitle?: string
    icon?: string
    // Hue of the icon tile, from utils/hues.
    hue?: string
    // `solid` is a filled tile with a white icon, `soft` a light tint; by
    // default soft, and solid while the card is the active one.
    tile?: CardTile
    meta?: string
    clickable?: boolean
    active?: boolean
  }>(),
  {
    title: '',
    subtitle: '',
    icon: '',
    hue: 'gray',
    tile: undefined,
    meta: '',
    clickable: false,
    active: false,
  },
)

const emit = defineEmits<{ click: [event: MouseEvent | KeyboardEvent] }>()

const slots = useSlots()

const tileClass = computed(() => {
  if (!props.tile) return tileOf(props.hue, props.active)
  const h = hueOf(props.hue)
  return props.tile === 'soft' ? `${h.bg} ${h.text}` : h.solid
})

// The root element by tag name. `<component :is="'button'">` would resolve to
// a registered `Button` component before the native element.
const CardRoot: FunctionalComponent<{ tag: string }> = (p, { slots }) =>
  h(p.tag, null, slots.default?.())
CardRoot.props = ['tag']

const tag = computed(() => {
  if (!props.clickable) return 'article'
  return slots.actions || slots.buttons ? 'div' : 'button'
})

const hasFooter = computed(
  () =>
    !!props.meta ||
    props.clickable ||
    !!slots.footer ||
    !!slots.meta ||
    !!slots['footer-end'] ||
    !!slots.actions,
)

const onClick = (event: MouseEvent) => {
  if (props.clickable) emit('click', event)
}

// A native button answers Enter and Space itself; the div form does it here,
// and only when the card itself has focus.
const onKeydown = (event: KeyboardEvent) => {
  if (tag.value !== 'div' || event.target !== event.currentTarget) return
  if (event.key !== 'Enter' && event.key !== ' ') return
  event.preventDefault()
  emit('click', event)
}
</script>
