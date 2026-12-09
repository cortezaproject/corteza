<template>
  <!-- A private conversation: the person, or the people stacked -->
  <CUserAvatar
    v-if="direct && others.length <= 1"
    :userID="others[0] || me"
    :name="nameOf(others[0] || me)"
    :size="size === 'sm' ? 'sm' : 'lg'"
    tooltip=""
    :status="live ? statusOf(others[0] || '') : ''"
    data-testid="messaging-room-tile"
    data-tile="person"
  />
  <CAvatarStack
    v-else-if="direct"
    :people="people"
    :max="2"
    :size="size === 'xl' ? 'lg' : 'sm'"
    data-testid="messaging-room-tile"
    data-tile="people"
  />
  <!-- A room: its own icon, else its name's initials, on a square -->
  <span
    v-else
    class="grid shrink-0 place-items-center font-semibold"
    :class="[
      size === 'xl'
        ? 'h-14 w-14 rounded-xl text-lg'
        : size === 'lg'
          ? 'h-10 w-10 rounded-lg text-sm'
          : 'h-7 w-7 rounded-md text-xs',
      tileClass,
    ]"
    aria-hidden="true"
    data-testid="messaging-room-tile"
    :data-tile="icon ? 'icon' : 'initials'"
  >
    <i v-if="icon" :class="[icon, size === 'xl' ? 'text-2xl' : '']" />
    <template v-else>{{ initials }}</template>
  </span>
</template>

<script setup lang="ts">
import { computed, inject } from 'vue'
import { useStatus } from '../../composables/useStatus'
import { useUserStore } from '../../stores/useUserStore'
import { initialsOf, userAvatarPerson } from '../../utils/avatars'
import { hue, isHue } from '../../utils/hues'
import CAvatarStack from '../avatar/CAvatarStack.vue'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import { isDirect, otherMemberIDs } from './rooms'

// What stands for a conversation in the list and over it: a room's icon in its
// colour, or its name's initials when it has none; a private conversation's
// people. Square for a room, round for people. `live` puts the other
// person's online or away dot on a one-to-one conversation's avatar; a room
// and a conversation of several people carry none.
defineOptions({ name: 'CMessagingRoomTile' })

const props = withDefaults(
  defineProps<{ room: any; size?: 'sm' | 'lg' | 'xl'; live?: boolean }>(),
  { size: 'sm', live: false },
)

const $Auth = inject<any>('$Auth', null)
const $SystemAPI = inject<{ baseURL?: string } | null>('$SystemAPI', null)
const users = useUserStore()

const me = computed(() => String($Auth?.user?.userID || ''))
const direct = computed(() => isDirect(props.room))
const others = computed(() => otherMemberIDs(props.room, me.value))
// A deleted or suspended person is no longer listed; the room names them.
const nameOf = (id: string) =>
  String((props.room?.members || []).find((m: any) => String(m.userID) === id)?.name || '')
const statusOf = useStatus(() =>
  props.live && direct.value && others.value.length === 1 ? [others.value[0]] : [],
)
const people = computed(() =>
  others.value.map(id => {
    const u = users.findByID(id)
    return u ? userAvatarPerson($SystemAPI?.baseURL || '', u) : { id, name: nameOf(id) }
  }),
)

const icon = computed(() => String(props.room?.meta?.icon || ''))
const color = computed(() => String(props.room?.meta?.color || ''))
const initials = computed(() => initialsOf(props.room?.name || '').toUpperCase())

// An icon in its colour, an icon with none drawn bare, initials as an avatar's.
const tileClass = computed(() => {
  if (icon.value) return isHue(color.value) ? hue(color.value).tint : 'text-color'
  return 'border-2 border-surface bg-emphasis text-color'
})
</script>
