<template>
  <div>
    <span
      v-for="(user, index) in resolvedUsers"
      :key="user.userID || index"
      :class="{ block: isNewlineDelimiter, 'mt-1': isNewlineDelimiter && index !== 0 }"
      data-user-field-value
    >
      <CUserAvatar v-if="showAvatar" :userID="user.userID" :name="formatUser(user)" with-name />
      <template v-else>{{ formatUser(user) }}</template>
      {{ index !== resolvedUsers.length - 1 && !isNewlineDelimiter ? delimiter : '' }}
    </span>
  </div>
</template>

<script setup>
import { computed, watch } from 'vue'
import { useUserResolver } from '../../../composables/useUserResolver'
import CUserAvatar from '../../avatar/CUserAvatar.vue'

const props = defineProps({
  field: {
    type: Object,
    required: true,
  },
  record: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  valueOnly: {
    type: Boolean,
    default: false,
  },
  extraOptions: {
    type: Object,
    default: () => ({}),
  },
  disableClick: {
    type: Boolean,
    default: false,
  },
})

const { formatUser, findCached, resolveUsers } = useUserResolver()

const userIDs = computed(() => {
  const v = props.field.isSystem
    ? props.record[props.field.name]
    : props.record?.values?.[props.field.name]

  if (!v) return []
  if (props.field.isMulti && Array.isArray(v)) return v.filter(Boolean)
  return [v].filter(Boolean)
})

// Each user with their avatar unless the field was configured without.
const showAvatar = computed(() => props.field.options?.showAvatar !== false)

const delimiter = computed(() => props.field.options?.multiDelimiter || ', ')
const isNewlineDelimiter = computed(() => delimiter.value === '\n')

const resolvedUsers = computed(() => {
  return userIDs.value.map(id => findCached(id) || { userID: id })
})

// Trigger resolution of any users not yet in the store; one the viewer may not
// look up stays shown by its ID
watch(
  userIDs,
  ids => {
    if (ids.length) {
      resolveUsers(ids).catch(() => {})
    }
  },
  { immediate: true },
)
</script>
