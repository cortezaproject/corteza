<template>
  <div class="flex flex-col gap-2.5">
    <div
      v-for="r in roles"
      :key="r.role"
      class="border border-surface rounded-lg bg-surface p-3 flex flex-col gap-2"
      :data-test-id="`companion-role-${r.role}`"
    >
      <div>
        <div class="flex items-center gap-2 flex-wrap">
          <span
            class="w-7 h-7 rounded-md grid place-items-center shrink-0 text-white"
            :class="tile(roleLook(r.role).hue)"
          >
            <i :class="roleLook(r.role).icon" class="text-xs" />
          </span>
          <span class="flex-1 min-w-32 text-sm font-semibold text-color">{{ r.name }}</span>
          <span
            v-if="r.required"
            class="shrink-0 rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap"
            :class="RED"
          >
            {{ $t('project.console.companion.roles.tags.required') }}
          </span>
          <span
            class="shrink-0 rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap"
            :class="r.holders.length ? PURPLE : r.required ? RED : 'bg-emphasis text-muted-color'"
            :data-test-id="`companion-count-${r.role}`"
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
          :userID="id"
          :name="userName(id)"
          removable
          :remove-label="
            $t('project.console.roles.people.remove', { name: userName(id), role: r.name })
          "
          :test-id="`companion-holder-remove-${r.role}-${id}`"
          @remove="$emit('remove', r.role, id)"
        />
        <span v-if="!r.holders.length" class="text-xs text-muted-color">
          {{
            r.required
              ? $t('project.console.companion.roles.people.emptyRequired')
              : $t('project.console.companion.roles.people.empty')
          }}
        </span>
      </div>

      <div :data-test-id="`companion-search-${r.role}`">
        <CInputUser
          :placeholder="$t('project.console.roles.people.search', { role: r.name })"
          clear-on-select
          :exclude-users="r.holders"
          size="small"
          @select="u => add(r.role, u)"
        />
      </div>
    </div>
    <p class="text-xs text-muted-color" data-test-id="companion-people-note">{{ note }}</p>
  </div>
</template>

<script setup>
import { components, hue, tile } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { roleLook } from '../../config/projectRoles'
import { listedName } from '../../config/people'
import { useConsoleStore } from '../../stores/console'
import HolderPill from '../../components/roles/HolderPill.vue'
import { pickedPerson } from '../../components/roles/people'

// Step kind `roleAssign`: one card per role with its holders, each removable,
// and the user picker to add more. One person may hold several roles.
defineProps({
  roles: { type: Array, required: true },
  note: { type: String, default: '' },
})

const emit = defineEmits(['add', 'remove'])

const { CInputUser } = components

const { t } = useI18n()
const store = useConsoleStore()

const RED = [hue('red').bg, hue('red').text].join(' ')
const PURPLE = [hue('purple').bg, hue('purple').text].join(' ')

const userName = id => listedName(id, store.userById, t('project.console.people.hidden'))

const add = (role, user) => {
  const person = pickedPerson(user)
  if (!person) return
  store.rememberUsers([person])
  emit('add', role, person.id)
}
</script>
