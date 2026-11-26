<template>
  <CardRoot
    :tag="tag"
    class="group/card bg-surface border rounded-xl p-4 flex flex-col gap-3 text-start shadow-sm"
    :class="[
      active ? 'border-primary ring-1 ring-primary' : 'border-surface',
      clickable
        ? 'group cursor-pointer transition hover:shadow-md hover:border-surface-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary'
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
      <CEntityLabel
        class="flex-1"
        :title="title"
        :subtitle="subtitle"
        :icon="icon"
        :hue="hue"
        :tile="active ? 'solid' : tile"
        :lift="clickable && !active && tile === 'soft'"
      >
        <template v-if="$slots.icon" #icon><slot name="icon" /></template>
        <template v-if="$slots.title" #title><slot name="title" /></template>
        <template v-if="$slots.subtitle" #subtitle><slot name="subtitle" /></template>
      </CEntityLabel>
      <div
        v-if="$slots.aside && hasMenu"
        class="shrink-0 grid items-center justify-items-end [@media(hover:none)]:flex [@media(hover:none)]:gap-1"
        data-card-part="corner"
      >
        <div :class="[CORNER_CELL, CORNER_REST]" data-card-part="aside">
          <slot name="aside" />
        </div>
        <div
          :class="[CORNER_CELL, CORNER_MENU, '-my-1 -me-1']"
          data-card-part="menu"
          @click.stop
          @keydown.stop
        >
          <slot name="menu"><CItemMenu v-bind="menuProps" /></slot>
        </div>
      </div>
      <template v-else>
        <slot name="aside" />
        <div
          v-if="hasMenu"
          class="shrink-0 -my-1 -me-1"
          data-card-part="menu"
          @click.stop
          @keydown.stop
        >
          <slot name="menu"><CItemMenu v-bind="menuProps" /></slot>
        </div>
      </template>
    </div>

    <div
      v-if="$slots.default"
      class="flex-1 text-description leading-relaxed"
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
import CEntityLabel from './CEntityLabel.vue'
import CItemMenu from './CItemMenu.vue'
import type { ItemMenuItem } from './itemMenu'

// A register card: icon tile, title and subtitle with the status top-right, a
// body excerpt, a row of chips and a footer line. The `aside` holds what every
// card in the register has, its status or state; what is the item's own
// (priority, level, kind, counts) goes in the chips, bottom left. A clickable card is a button that
// opens on click, Enter or Space. With an `actions` slot it is a div with the
// button role instead, since a button cannot hold other controls; the actions'
// own clicks and keys do not reach the card. A `buttons` slot is a
// right-aligned row of controls above the footer and makes it a div the same
// way, and so does a `menu` slot: a control at the top right, typically a
// three-dot button opening the item's menu. With an `aside` too, the two share
// that spot: the aside at rest, the menu while the card is hovered or holds
// focus, or while the menu's button is `aria-expanded`; with no hover (touch)
// they sit side by side. `items` fills that menu with a CItemMenu, labelled by
// `menuLabel`, so a register card names its actions instead of drawing the
// button; the `menu` slot stays for a menu of its own. A clickable card ends its footer with a chevron,
// after the actions and after a footer of its own. The icon tile is soft at
// rest, fading to solid while a clickable card is hovered, and solid on the
// active card.
defineOptions({ name: 'CCard' })

export type CardTile = 'solid' | 'soft'

// The shared top-right spot: both parts in one grid cell. The one leaving
// fades out first and the other fades in after it, so they never show
// through each other. Written out per state, since Tailwind reads only
// literal class names.
const CORNER_CELL =
  'col-start-1 row-start-1 transition-opacity duration-[120ms] motion-reduce:transition-none [@media(hover:none)]:!opacity-100'
const CORNER_REST =
  'ease-out delay-[120ms] ' +
  'group-hover/card:opacity-0 group-hover/card:ease-in group-hover/card:delay-0 ' +
  'group-focus-within/card:opacity-0 group-focus-within/card:ease-in group-focus-within/card:delay-0 ' +
  'group-has-[[aria-expanded=true]]/card:opacity-0 group-has-[[aria-expanded=true]]/card:ease-in group-has-[[aria-expanded=true]]/card:delay-0'
const CORNER_MENU =
  'opacity-0 ease-out ' +
  'group-hover/card:opacity-100 group-hover/card:duration-[160ms] group-hover/card:delay-[110ms] ' +
  'group-focus-within/card:opacity-100 group-focus-within/card:duration-[160ms] group-focus-within/card:delay-[110ms] ' +
  'group-has-[[aria-expanded=true]]/card:opacity-100 group-has-[[aria-expanded=true]]/card:duration-[160ms] group-has-[[aria-expanded=true]]/card:delay-[110ms]'

const props = withDefaults(
  defineProps<{
    title?: string
    subtitle?: string
    icon?: string
    // Hue of the icon tile, from utils/hues.
    hue?: string
    // `soft` a light tint, `solid` a filled tile with a white icon.
    tile?: CardTile
    meta?: string
    clickable?: boolean
    active?: boolean
    // The item's ⋮ menu: its actions, then Permissions and Delete.
    items?: ItemMenuItem[]
    menuLabel?: string
    menuTestId?: string
  }>(),
  {
    title: '',
    subtitle: '',
    icon: '',
    hue: 'gray',
    tile: 'soft',
    meta: '',
    clickable: false,
    active: false,
    items: () => [],
    menuLabel: '',
    menuTestId: 'item-menu',
  },
)

const emit = defineEmits<{ click: [event: MouseEvent | KeyboardEvent] }>()

const slots = useSlots()

// The root element by tag name. `<component :is="'button'">` would resolve to
// a registered `Button` component before the native element.
const CardRoot: FunctionalComponent<{ tag: string }> = (p, { slots }) =>
  h(p.tag, null, slots.default?.())
CardRoot.props = ['tag']

const hasMenu = computed(() => !!slots.menu || props.items.length > 0)
const menuProps = computed(() => ({
  items: props.items,
  label: props.menuLabel || props.title,
  testId: props.menuTestId,
}))

const tag = computed(() => {
  if (!props.clickable) return 'article'
  return slots.actions || slots.buttons || hasMenu.value ? 'div' : 'button'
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
