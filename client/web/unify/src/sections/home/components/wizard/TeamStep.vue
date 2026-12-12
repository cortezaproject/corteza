<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body">{{ $t('home.wizard.team.lead') }}</p>
    <CNotice v-if="!emailReady" tone="attention">{{ $t('home.wizard.team.noEmail') }}</CNotice>

    <div class="flex flex-col gap-1">
      <div
        class="grid items-start gap-2"
        :class="
          roles.length
            ? 'md:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)_minmax(0,1.1fr)_auto]'
            : 'md:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)_auto]'
        "
        data-test-id="home-wizard-team-adder"
      >
        <InputText
          v-model="draft.email"
          type="email"
          size="small"
          :placeholder="$t('home.wizard.team.email')"
          :aria-label="$t('home.wizard.team.email')"
          :invalid="duplicate"
          data-test-id="home-wizard-team-email"
          @keydown.enter.prevent="add"
        />
        <InputText
          v-model="draft.name"
          :placeholder="$t('home.wizard.team.name')"
          size="small"
          :aria-label="$t('home.wizard.team.name')"
          data-test-id="home-wizard-team-name"
          @keydown.enter.prevent="add"
        />
        <CInputSelect
          v-if="roles.length"
          v-model="draft.roleID"
          input-id="wizard-team-role"
          :aria-label="$t('home.wizard.team.role')"
          :options="roleOptions"
          option-label="label"
          option-value="value"
          :placeholder="$t('home.wizard.team.noRole')"
          size="small"
          data-test-id="home-wizard-team-draft-role"
        />
        <Button
          :label="$t('home.wizard.team.add')"
          icon="pi pi-plus"
          severity="secondary"
          size="small"
          :disabled="!canAdd"
          data-test-id="home-wizard-team-add"
          @click="add"
        />
      </div>
      <p
        v-if="duplicate"
        class="m-0 text-sm text-red-600 dark:text-red-400 whitespace-normal break-words"
        data-test-id="home-wizard-team-duplicate"
      >
        {{ $t('home.wizard.team.duplicate', { email: draft.email.trim() }) }}
      </p>
    </div>

    <ul
      v-if="people.length"
      class="m-0 list-none divide-y divide-surface rounded-lg border border-surface p-0"
      :aria-label="$t('home.wizard.team.listLabel')"
    >
      <li
        v-for="(person, i) in people"
        :key="person.id"
        class="grid grid-cols-[2rem_minmax(0,1fr)_auto_2.5rem] items-center gap-x-3 gap-y-1 px-3 py-2"
        data-test-id="home-wizard-team-row"
      >
        <span
          class="grid size-8 place-items-center rounded-full bg-emphasis text-xs font-semibold text-color"
          aria-hidden="true"
        >
          {{ initials(person) }}
        </span>
        <span class="min-w-0">
          <span class="block font-medium text-color whitespace-normal break-words">
            {{ person.name || person.email }}
          </span>
          <span class="block text-description">
            {{ person.name ? person.email : $t('home.wizard.team.noName') }}
          </span>
        </span>
        <CPill
          v-if="person.result"
          :tone="STATUS_TONES[person.result.status]"
          data-test-id="home-wizard-team-status"
        >
          {{ $t(`home.wizard.team.status.${person.result.status}`) }}
        </CPill>
        <CInputSelect
          v-else-if="roles.length"
          v-model="person.roleID"
          :input-id="`wizard-team-role-${person.id}`"
          :aria-label="$t('home.wizard.team.roleOf', { email: person.email })"
          :options="roleOptions"
          option-label="label"
          option-value="value"
          :placeholder="$t('home.wizard.team.noRole')"
          size="small"
          class="max-w-56"
          data-test-id="home-wizard-team-role"
        />
        <span v-else />
        <Button
          v-if="!person.result || person.result.status === 'failed'"
          icon="pi pi-trash"
          severity="secondary"
          variant="text"
          size="small"
          :aria-label="$t('home.wizard.team.remove', { email: person.email })"
          data-test-id="home-wizard-team-remove"
          @click="people.splice(i, 1)"
        />
        <span v-else />
        <span
          v-if="person.result?.reason"
          class="col-span-full ps-11 text-sm text-red-600 dark:text-red-400 whitespace-normal break-words"
        >
          {{ person.result.reason }}
        </span>
      </li>
    </ul>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { CInputSelect, CNotice, CPill } = components

// The people to give an account: an add line (email, name, role) above the
// list of everyone added, each with their own role. Creating the accounts,
// with their roles and, when outgoing email works, an invitation, is the
// action the wizard's footer runs; an email still on the add line is added
// first.
const props = defineProps({
  emailReady: { type: Boolean, default: false },
  passwordSignIn: { type: Boolean, default: true },
  done: { type: Boolean, default: false },
})

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const STATUS_TONES = { invited: 'positive', created: 'positive', failed: 'negative' }

const roles = ref([])
// '' is no role
const roleOptions = computed(() => [
  { value: '', label: t('home.wizard.team.noRole') },
  ...roles.value,
])

let nextID = 1
const people = ref([])
// The role stays as it was after an add, for the next person.
const draft = ref({ email: '', name: '', roleID: '' })
const saving = ref(false)

const looksLikeEmail = v => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v.trim())
const same = (a, b) => a.trim().toLowerCase() === b.trim().toLowerCase()
const duplicate = computed(
  () =>
    looksLikeEmail(draft.value.email) && people.value.some(p => same(p.email, draft.value.email)),
)
const canAdd = computed(() => looksLikeEmail(draft.value.email) && !duplicate.value)
const pending = computed(() => people.value.filter(p => !p.result))

function add() {
  if (!canAdd.value) return
  const { email, name, roleID } = draft.value
  people.value.push({ id: nextID++, email: email.trim(), name: name.trim(), roleID, result: null })
  draft.value = { email: '', name: '', roleID }
}

// Up to two letters: the name's first two words, else the email's start.
function initials({ name, email }) {
  const words = name.split(/\s+/).filter(Boolean)
  const letters = words.length ? words.slice(0, 2).map(w => w[0]) : [...email.slice(0, 2)]
  return letters.join('').toUpperCase()
}

// Roles a person can be given here: none of the system, bypass, context or
// project ones, the same set the user editor offers.
onMounted(async () => {
  try {
    const { set = [] } = await $SystemAPI.roleList({ limit: 200 })
    roles.value = set
      .filter(r => !r.isSystem && !r.isBypass && !r.archivedAt)
      .filter(r => !(r.meta?.context?.expr || r.meta?.context?.resourceTypes?.length > 0))
      .filter(r => !(r.handle || '').startsWith('proj_'))
      .map(r => ({ value: r.roleID, label: r.name || r.handle }))
  } catch {
    roles.value = []
  }
})

// Whether an invitation can go out: it is emailed, and its link sets a password.
const invites = computed(() => props.emailReady && props.passwordSignIn)

// true when every person got an account
async function invite() {
  add()
  saving.value = true
  let failed = 0
  for (const person of pending.value) {
    try {
      const user = await $SystemAPI.userCreate({
        email: person.email,
        name: person.name || undefined,
        // no group: the server places the person in the default one
        userGroupID: '0',
      })
      if (person.roleID) {
        await $SystemAPI.roleMemberAdd({ roleID: person.roleID, userID: user.userID })
      }
      // The creation has invited them already when the settings send every
      // new account an invitation.
      let invited = user.invite === 'sent'
      if (!invited && invites.value) {
        await $SystemAPI.userSendInvite({ userID: user.userID })
        invited = true
      }
      person.result = { status: invited ? 'invited' : 'created' }
    } catch (e) {
      failed++
      person.result = { status: 'failed', reason: e?.message || String(e) }
    }
  }
  saving.value = false
  return failed === 0
}

const mode = computed(() => (invites.value ? 'invite' : 'create'))
defineExpose({
  action: computed(() => ({
    offered: !props.done || pending.value.length > 0 || canAdd.value,
    ready: pending.value.length > 0 || canAdd.value,
    busy: saving.value,
    label: t(`home.wizard.team.${mode.value}Continue`),
    lastLabel: t(`home.wizard.team.${mode.value}Finish`),
    run: invite,
  })),
})
</script>
