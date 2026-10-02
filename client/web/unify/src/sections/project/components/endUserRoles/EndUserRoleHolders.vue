<template>
  <div
    class="w-full flex flex-col gap-2 rounded-lg border border-surface p-3"
    :aria-label="$t(`${BASE}.holders`, { role: role.name })"
    :data-test-id="`${testId}-holders`"
  >
    <div v-if="role.userIDs.length" class="flex flex-wrap gap-1.5">
      <span v-for="id in role.userIDs" :key="id" :data-test-id="`eur-holder-${id}`">
        <HolderPill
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
    <PeopleSearch
      v-if="manageable"
      :placeholder="$t(`${BASE}.search`)"
      :exclude="role.userIDs"
      :test-id="`${testId}-search`"
      @add="$emit('add', $event)"
    />
  </div>
</template>

<script setup>
import HolderPill from '../roles/HolderPill.vue'
import PeopleSearch from '../roles/PeopleSearch.vue'

// The people who hold an end-user role. When manageable, each can be removed
// and more found and added.
defineProps({
  role: { type: Object, required: true },
  manageable: { type: Boolean, default: false },
  nameOf: { type: Function, required: true },
  // IDs of holders whose removal is in flight.
  busy: { type: Array, default: () => [] },
  testId: { type: String, required: true },
})

defineEmits(['add', 'remove'])

const BASE = 'project.console.endUserRoles'
</script>
