<template>
  <div
    class="group/row relative flex gap-3 px-4 py-2.5 text-start text-color transition-colors"
    :class="[
      unread ? 'bg-primary/5' : '',
      clickable
        ? 'cursor-pointer hover:bg-emphasis focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary'
        : '',
    ]"
    :role="clickable ? 'button' : undefined"
    :tabindex="clickable ? 0 : undefined"
    data-notification-row
    :data-source="notification.source || 'none'"
    :data-unread="unread || undefined"
    @click="clickable && $emit('open')"
    @keydown.enter.self.prevent="clickable && $emit('open')"
    @keydown.space.self.prevent="clickable && $emit('open')"
  >
    <CIconTile
      :icon="look.icon"
      :hue="look.hue"
      tile="soft"
      size="sm"
      class="mt-0.5"
      data-notification-icon
    />

    <div class="flex min-w-0 flex-1 flex-col gap-0.5">
      <div class="flex items-start gap-2">
        <span class="min-w-0 flex-1 text-item-title">
          <span data-notification-title>{{ title }}</span>
          <CTypeChip
            v-if="count > 1"
            :label="`×${count}`"
            class="ms-1.5 !py-0 align-text-bottom font-normal tabular-nums"
            data-notification-count
          />
        </span>
        <div
          v-if="(when && !compact) || $slots.menu || (dot && !compact)"
          class="flex h-5 shrink-0 items-center gap-3"
        >
          <div
            v-if="(when && !compact) || $slots.menu"
            class="grid items-center justify-items-end [@media(hover:none)]:flex [@media(hover:none)]:items-center [@media(hover:none)]:gap-1"
          >
            <span
              v-if="when && !compact"
              v-tooltip.bottom="stamp"
              class="whitespace-nowrap text-caption"
              :class="$slots.menu ? [CELL, REST] : ''"
              data-notification-when
            >
              {{ when }}
            </span>
            <div
              v-if="$slots.menu"
              :class="[CELL, MENU, '-me-1.5']"
              data-notification-menu
              @click.stop
              @keydown.stop
            >
              <slot name="menu" />
            </div>
          </div>
          <span
            v-if="dot && !compact"
            class="size-2 shrink-0 rounded-full"
            :class="unread ? 'bg-primary' : 'invisible'"
            :aria-label="unread ? $t('notifications.unread') : undefined"
            data-notification-dot
          />
        </div>
      </div>

      <span v-if="meta" class="text-caption whitespace-normal break-words" data-notification-meta>
        {{ meta }}
      </span>

      <span v-if="description && !compact" class="mt-1 text-body" data-notification-description>
        {{ description }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CIconTile from '../card/CIconTile.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import { isNotificationSource, sourceLook } from './notificationSource'
import { notificationStamp, notificationWhen } from './notificationTime'

// One notification as a row of a list: its source's icon, title, a count when
// it stands for several about the same thing, when it arrived, its source and
// project beneath the title, then its description. Unread, it is tinted and
// dotted.
// A `menu` takes the time's place while the row is hovered or focused, and
// while its menu is open; on touch both show.
defineOptions({ name: 'NotificationRow' })

interface RowNotification {
  source?: string
  createdAt?: string | Date
  config?: { title?: string; description?: string }
}

const props = withDefaults(
  defineProps<{
    notification: RowNotification
    count?: number
    unread?: boolean
    place?: string
    now?: number
    // The time shown in place of the relative one, such as "Now" on a toast.
    at?: string
    clickable?: boolean
    // Keep the dot's column, so read and unread rows line up.
    dot?: boolean
    // Leave out the source and project line.
    bare?: boolean
    // For a short list beside other things: no description and no dot, the
    // time on the source line.
    compact?: boolean
  }>(),
  {
    count: 1,
    unread: false,
    place: '',
    now: undefined,
    at: undefined,
    clickable: true,
    dot: true,
    bare: false,
    compact: false,
  },
)

defineEmits<{ open: [] }>()

const { t, locale } = useI18n()

const CELL =
  'col-start-1 row-start-1 transition-opacity duration-[120ms] motion-reduce:transition-none [@media(hover:none)]:!opacity-100'
const REST =
  'ease-out delay-[120ms] group-hover/row:opacity-0 group-hover/row:delay-0 group-focus-within/row:opacity-0 group-focus-within/row:delay-0 group-has-[[aria-expanded=true]]/row:opacity-0'
const MENU =
  'opacity-0 ease-out group-hover/row:opacity-100 group-hover/row:delay-[110ms] group-focus-within/row:opacity-100 group-has-[[aria-expanded=true]]/row:opacity-100'

const look = computed(() => sourceLook(props.notification.source))
const title = computed(
  () =>
    props.notification.config?.title ||
    props.notification.config?.description ||
    t('notifications.newNotification'),
)
const description = computed(() =>
  props.notification.config?.title ? props.notification.config?.description || '' : '',
)
const when = computed(
  () =>
    props.at ??
    notificationWhen(props.notification.createdAt, props.now ?? Date.now(), locale.value),
)
const stamp = computed(() => notificationStamp(props.notification.createdAt, locale.value))
const meta = computed(() => {
  if (props.bare) return ''
  const source = props.notification.source
  const label = t(`notifications.source.${isNotificationSource(source) ? source : 'none'}`)
  return [label, props.place, props.compact ? when.value : ''].filter(Boolean).join(' · ')
})
</script>
