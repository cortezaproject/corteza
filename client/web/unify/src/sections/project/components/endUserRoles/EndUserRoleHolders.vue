<template>
  <div
    class="w-full flex flex-col gap-2 rounded-lg border border-surface p-3"
    :aria-label="$t(`${BASE}.holders`, { role: role.name })"
    :data-test-id="`${testId}-holders`"
  >
    <div v-if="role.userIDs.length" class="flex flex-wrap gap-1.5">
      <span v-for="id in role.userIDs" :key="id" :data-test-id="`eur-holder-${id}`">
        <HolderPill
          :userID="id"
          :name="nameOf(id)"
          :removable="manageable"
          :remove-label="$t(`${BASE}.remove`, { name: nameOf(id), role: role.name })"
          :busy="busy.includes(id)"
          :test-id="`eur-holder-remove-${id}`"
          @remove="$emit('remove', id)"
        />
      </span>
    </div>
    <p v-else class="text-sm text-muted-color" :data-test-id="`${testId}-nobody`">
      {{ $t(`${BASE}.nobodyLong`) }}
    </p>
    <div v-if="manageable" :data-test-id="`${testId}-search`">
      <CInputUser
        :placeholder="$t(`${BASE}.search`)"
        clear-on-select
        :exclude-users="role.userIDs"
        size="small"
        @select="add"
      />
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import HolderPill from '../roles/HolderPill.vue'
import { pickedPerson } from '../roles/people'

// The people who hold an end-user role. When manageable, each can be removed
// and more found with the user picker and added.
defineProps({
  role: { type: Object, required: true },
  manageable: { type: Boolean, default: false },
  nameOf: { type: Function, required: true },
  // IDs of holders whose removal is in flight.
  busy: { type: Array, default: () => [] },
  testId: { type: String, required: true },
})

const emit = defineEmits(['add', 'remove'])

const { CInputUser } = components

const add = user => {
  const person = pickedPerson(user)
  if (person) emit('add', person)
}

const BASE = 'project.console.endUserRoles'
</script>
