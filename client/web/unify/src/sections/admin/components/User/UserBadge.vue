<template>
  <div v-if="user" class="flex items-center gap-2" data-test-id="user-badge">
    <CAvatar
      :name="user.name || user.email"
      :src="userAvatarSrc($SystemAPI.baseURL, user)"
      :color="userAvatarColors(user).color"
      :bg-color="userAvatarColors(user).bgColor"
      tooltip=""
      :lift="false"
    />
    <span class="whitespace-normal break-words">{{ user.name || user.email }}</span>
  </div>
  <span v-else class="text-muted-color" data-test-id="user-badge-fallback">{{ fallback }}</span>
</template>

<script setup>
import { components, userAvatarColors, userAvatarSrc, useUserStore } from '@planetcrust/human-vue'
import { computed, inject, watch } from 'vue'

// A user in a list cell: their avatar and name, or `fallback` when there is
// no user. Badges rendered in the same tick share one user lookup.
defineOptions({ name: 'UserBadge' })

const props = defineProps({
  userID: { type: String, default: '' },
  fallback: { type: String, default: '-' },
})

const { CAvatar } = components
const $SystemAPI = inject('$SystemAPI')
const userStore = useUserStore()

const wanted = computed(() => (props.userID && props.userID !== '0' ? props.userID : ''))
const user = computed(() => (wanted.value ? userStore.findByID(wanted.value) : undefined))

watch(
  wanted,
  id => {
    if (id) userStore.resolveUsers([id]).catch(() => {})
  },
  { immediate: true },
)
</script>
