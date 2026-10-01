<template>
  <div class="flex flex-col gap-2.5">
    <div
      v-for="r in roles"
      :key="r.role"
      class="border border-surface rounded-lg bg-surface p-3 flex flex-col gap-2"
      :data-test-id="`copilot-role-${r.role}`"
    >
      <div>
        <div class="flex items-center gap-2 flex-wrap">
          <span class="flex-1 min-w-32 text-sm font-semibold text-color">{{ r.name }}</span>
          <span
            v-if="r.required"
            class="shrink-0 rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap"
            :class="RED"
          >
            {{ $t('project.console.copilot.roles.tags.required') }}
          </span>
          <span
            class="shrink-0 rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap"
            :class="r.holders.length ? PURPLE : r.required ? RED : 'bg-emphasis text-muted-color'"
            :data-test-id="`copilot-count-${r.role}`"
          >
            {{
              $t('project.console.roles.memberCount', { count: r.holders.length }, r.holders.length)
            }}
          </span>
        </div>
        <p class="text-xs text-muted-color mt-1">{{ r.blurb }}</p>
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <HolderPill
          v-for="id in r.holders"
          :key="id"
          :name="userName(id)"
          removable
          :remove-label="
            $t('project.console.roles.people.remove', { name: userName(id), role: r.name })
          "
          :test-id="`copilot-holder-remove-${r.role}-${id}`"
          @remove="$emit('remove', r.role, id)"
        />
        <span v-if="!r.holders.length" class="text-xs text-muted-color">
          {{
            r.required
              ? $t('project.console.copilot.roles.people.emptyRequired')
              : $t('project.console.copilot.roles.people.empty')
          }}
        </span>
      </div>

      <PeopleSearch
        :placeholder="$t('project.console.roles.people.search', { role: r.name })"
        :exclude="r.holders"
        :describe="u => otherRoles(u.id, r.role) || u.email"
        :test-id="`copilot-search-${r.role}`"
        @add="u => add(r.role, u)"
      />
    </div>
    <p class="text-xs text-muted-color" data-test-id="copilot-people-note">{{ note }}</p>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { useConsoleStore } from '../../stores/console'
import HolderPill from '../../components/roles/HolderPill.vue'
import PeopleSearch from '../../components/roles/PeopleSearch.vue'

// Step kind `roleAssign`: one card per role with its holders, each removable,
// and a search to add more. One person may hold several roles.
const props = defineProps({
  roles: { type: Array, required: true },
  note: { type: String, default: '' },
})

const emit = defineEmits(['add', 'remove'])

const store = useConsoleStore()

const RED = [hue('red').bg, hue('red').text].join(' ')
const PURPLE = [hue('purple').bg, hue('purple').text].join(' ')

const userName = id => store.userById(id)?.name || id

// The other roles in the set this person already holds here.
const otherRoles = (id, role) =>
  props.roles
    .filter(r => r.role !== role && r.holders.includes(id))
    .map(r => r.name)
    .join(', ')

const add = (role, user) => {
  store.rememberUsers([user])
  emit('add', role, user.id)
}
</script>
