<template>
  <div
    class="w-full flex flex-col gap-2 rounded-lg border border-surface p-3"
    :aria-label="$t(`${BASE}.holders`, { role: role.name })"
    :data-test-id="`${testId}-holders`"
  >
    <div v-if="role.userIDs.length || held.length" class="flex flex-wrap gap-1.5">
      <span
        v-for="g in held"
        :key="g.userGroupID"
        class="inline-flex items-center gap-1.5 rounded-full border border-surface bg-surface py-0.5 ps-2 pe-2.5 text-xs font-medium text-color whitespace-normal break-words"
        :data-test-id="`eur-group-${g.userGroupID}`"
      >
        <i class="pi pi-users text-xs text-muted-color" aria-hidden="true" />
        {{ g.name }}
        <span class="text-muted-color">{{ g.memberIDs.length }}</span>
      </span>
      <span v-for="id in role.userIDs" :key="id" :data-test-id="`eur-holder-${id}`">
        <HolderPill :userID="id" :name="nameOf(id)" :hidden="hiddenOf(id)" />
      </span>
    </div>
    <p v-else class="text-sm text-muted-color" :data-test-id="`${testId}-nobody`">
      {{ $t(`${BASE}.nobodyLong`) }}
    </p>
    <p class="text-caption whitespace-normal break-words" :data-test-id="`${testId}-holders-hint`">
      {{ $t(`${BASE}.throughGroups`) }}
      <router-link
        :to="groupsRoute"
        class="text-primary font-medium hover:underline"
        :data-test-id="`${testId}-go-groups`"
      >
        {{ $t(`${BASE}.goGroups`) }}
      </router-link>
    </p>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import HolderPill from '../roles/HolderPill.vue'

// The project's user groups and the people that hold an end-user role,
// read-only: people get a role through a user group, which is changed in
// Build › User groups.
const props = defineProps({
  role: { type: Object, required: true },
  groups: { type: Array, default: () => [] },
  projectID: { type: String, required: true },
  nameOf: { type: Function, required: true },
  // Whether a person is one the reader cannot see, drawn as a '?'.
  hiddenOf: { type: Function, default: () => false },
  testId: { type: String, required: true },
})

const held = computed(() => props.groups.filter(g => props.role.groupIDs.includes(g.userGroupID)))

const groupsRoute = computed(() => ({
  name: 'project.stage',
  params: { projectId: props.projectID, stage: 'build', section: 'userGroups' },
}))

const BASE = 'project.console.endUserRoles'
</script>
