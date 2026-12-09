<template>
  <span
    v-if="withName && !hidden && !resolved && !wanted"
    class="text-muted-color"
    data-user-avatar-part="fallback"
  >
    {{ fallback }}
  </span>
  <span
    v-else-if="withName"
    class="inline-flex items-center gap-2 min-w-0 max-w-full"
    data-user-avatar-part="row"
  >
    <CAvatar
      :name="label"
      :initials="initials"
      :src="src"
      :color="colors.color"
      :bg-color="colors.bgColor"
      tooltip=""
      :size="size"
      :lift="false"
      :status="status"
      data-user-avatar
    />
    <span class="min-w-0" data-user-avatar-part="name">{{ label }}</span>
  </span>
  <CAvatar
    v-else
    :name="label"
    :initials="initials"
    :src="src"
    :color="colors.color"
    :bg-color="colors.bgColor"
    :tooltip="tooltip"
    :size="size"
    :lift="lift"
    :status="status"
    data-user-avatar
  />
</template>

<script setup lang="ts">
import { computed, inject, watch } from 'vue'
import { useUserStore } from '../../stores/useUserStore'
import { userAvatarColors, userAvatarSrc, userDisplayName } from '../../utils/avatars'
import CAvatar from './CAvatar.vue'

// A system user as an avatar, the one way a user is pictured anywhere in the
// console: their uploaded picture, or their initials in the colours they
// picked. The user is `user` when the caller holds one, else looked up by
// `userID` in the user store and fetched when not cached; `name` stands in
// until then. `withName` writes their name beside the picture, as a list cell
// or a picker option does, and shows `fallback` when there is no user at all;
// the name wraps or stays on one line as the cell around it decides.
// Alone, the picture names them on hover (`tooltip` overrides) and `lift`
// raises it among neighbours. A `hidden` user, one the reader may not read, is
// a '?' named `name`, never looked up. `status` is their online or away dot.
defineOptions({ name: 'CUserAvatar' })

type AvatarUser = {
  userID?: string
  name?: string
  handle?: string
  email?: string
  meta?: { avatarID?: string; avatarKind?: string; avatarColor?: string; avatarBgColor?: string }
}

const props = withDefaults(
  defineProps<{
    userID?: string
    user?: AvatarUser | null
    name?: string
    withName?: boolean
    fallback?: string
    tooltip?: string
    size?: 'xs' | 'sm' | 'md' | 'lg'
    lift?: boolean
    hidden?: boolean
    status?: 'online' | 'away' | ''
  }>(),
  {
    userID: '',
    user: null,
    name: '',
    withName: false,
    fallback: '-',
    tooltip: undefined,
    size: 'sm',
    lift: false,
    hidden: false,
    status: '',
  },
)

const $SystemAPI = inject<{ baseURL?: string } | null>('$SystemAPI', null)
const userStore = useUserStore()

const wanted = computed(() =>
  !props.hidden && props.userID && props.userID !== '0' ? props.userID : '',
)
const resolved = computed<AvatarUser | undefined>(() =>
  props.hidden
    ? undefined
    : props.user || (wanted.value ? userStore.findByID(wanted.value) : undefined),
)

const label = computed(() =>
  props.hidden
    ? props.name || props.user?.name || ''
    : userDisplayName(resolved.value) || props.name || wanted.value,
)
const initials = computed(() => (props.hidden ? '?' : ''))
const src = computed(() => userAvatarSrc($SystemAPI?.baseURL || '', resolved.value))
const colors = computed(() => userAvatarColors(resolved.value))

watch(
  [wanted, () => props.user],
  ([id, user]) => {
    if (id && !user) userStore.resolveUsers([id]).catch(() => {})
  },
  { immediate: true },
)
</script>
