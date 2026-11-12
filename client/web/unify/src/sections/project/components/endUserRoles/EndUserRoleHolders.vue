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
        class="inline-flex items-center gap-1.5 rounded-full border border-surface bg-surface py-0.5 pl-2 text-xs font-medium text-color whitespace-nowrap"
        :class="manageable ? 'pr-1' : 'pr-2.5'"
        :data-test-id="`eur-group-${g.userGroupID}`"
      >
        <i class="pi pi-users text-xs text-muted-color" aria-hidden="true" />
        {{ g.name }}
        <span class="text-muted-color">{{ g.memberIDs.length }}</span>
        <button
          v-if="manageable"
          v-tooltip.bottom="$t(`${BASE}.removeGroup`, { group: g.name, role: role.name })"
          type="button"
          class="w-5 h-5 rounded-full grid place-items-center text-muted-color hover:bg-emphasis hover:text-color"
          :aria-label="$t(`${BASE}.removeGroup`, { group: g.name, role: role.name })"
          :disabled="busy.includes(g.userGroupID)"
          :data-test-id="`eur-group-remove-${g.userGroupID}`"
          @click="$emit('remove-group', g.userGroupID)"
        >
          <i
            class="pi text-xs"
            :class="busy.includes(g.userGroupID) ? 'pi-spin pi-spinner' : 'pi-times'"
          />
        </button>
      </span>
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
    <div v-if="manageable && free.length" :data-test-id="`${testId}-group-search`">
      <CInputSelect
        :model-value="null"
        :options="free"
        option-label="name"
        option-value="userGroupID"
        filter
        size="small"
        :placeholder="$t(`${BASE}.searchGroups`)"
        @update:model-value="id => id && $emit('add-group', id)"
      />
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import HolderPill from '../roles/HolderPill.vue'
import { pickedPerson } from '../roles/people'

// The people and the project's user groups that hold an end-user role. When
// manageable, each can be removed and more found and added: people with the
// user picker, groups from the project's own.
const props = defineProps({
  role: { type: Object, required: true },
  groups: { type: Array, default: () => [] },
  manageable: { type: Boolean, default: false },
  nameOf: { type: Function, required: true },
  // IDs of holders whose removal is in flight.
  busy: { type: Array, default: () => [] },
  testId: { type: String, required: true },
})

const emit = defineEmits(['add', 'remove', 'add-group', 'remove-group'])

const { CInputSelect, CInputUser } = components

const held = computed(() => props.groups.filter(g => props.role.groupIDs.includes(g.userGroupID)))
const free = computed(() => props.groups.filter(g => !props.role.groupIDs.includes(g.userGroupID)))

const add = user => {
  const person = pickedPerson(user)
  if (person) emit('add', person)
}

const BASE = 'project.console.endUserRoles'
</script>
