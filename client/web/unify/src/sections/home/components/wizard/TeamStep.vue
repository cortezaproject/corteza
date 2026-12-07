<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body">{{ $t('home.wizard.team.lead') }}</p>
    <CNotice v-if="!emailReady" tone="attention">{{ $t('home.wizard.team.noEmail') }}</CNotice>

    <div class="flex flex-col gap-2">
      <div
        v-for="(person, i) in people"
        :key="person.id"
        class="grid items-start gap-2"
        :class="
          roles.length
            ? 'md:grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)_minmax(0,1fr)_2.5rem]'
            : 'md:grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)_2.5rem]'
        "
        data-test-id="home-wizard-team-row"
      >
        <InputText
          v-model="person.name"
          :placeholder="$t('home.wizard.team.name')"
          :aria-label="$t('home.wizard.team.name')"
          :disabled="!!person.result"
        />
        <InputText
          v-model="person.email"
          type="email"
          :placeholder="$t('home.wizard.team.email')"
          :aria-label="$t('home.wizard.team.email')"
          :disabled="!!person.result"
        />
        <CInputSelect
          v-if="roles.length"
          v-model="person.roleID"
          :input-id="`wizard-team-role-${person.id}`"
          :aria-label="$t('home.wizard.team.role')"
          :options="roles"
          option-label="label"
          option-value="value"
          :placeholder="$t('home.wizard.team.noRole')"
          :disabled="!!person.result"
          show-clear
          data-test-id="home-wizard-team-role"
        />
        <Button
          v-if="!person.result && people.length > 1"
          icon="pi pi-times"
          severity="secondary"
          variant="text"
          :aria-label="$t('home.wizard.team.remove')"
          @click="people.splice(i, 1)"
        />
        <span
          v-if="person.result"
          class="col-span-full text-description whitespace-normal break-words"
          :class="{ 'text-red-600': person.result.error }"
        >
          {{ person.result.text }}
        </span>
      </div>
      <div>
        <Button
          :label="$t('home.wizard.team.add')"
          icon="pi pi-plus"
          severity="secondary"
          variant="text"
          size="small"
          @click="addRow"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { CInputSelect, CNotice } = components

// Creates an account for each person, gives them the role in their row, and emails
// them an invitation when outgoing email works; that is the action the
// wizard's footer runs, offered while the step is open or someone is listed.
const props = defineProps({
  emailReady: { type: Boolean, default: false },
  done: { type: Boolean, default: false },
})

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

let nextID = 1
const row = (roleID = null) => ({ id: nextID++, name: '', email: '', roleID, result: null })
const people = ref([row()])
// A new row starts with the role of the row above.
const addRow = () => people.value.push(row(people.value.at(-1)?.roleID ?? null))

const roles = ref([])
const saving = ref(false)

const looksLikeEmail = v => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v.trim())
const pending = computed(() => people.value.filter(p => !p.result && looksLikeEmail(p.email)))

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

// true when every listed person got an account
async function invite() {
  saving.value = true
  let failed = 0
  for (const person of pending.value) {
    try {
      const user = await $SystemAPI.userCreate({
        email: person.email.trim(),
        name: person.name.trim() || undefined,
        // no group: the server places the person in the default one
        userGroupID: '0',
      })
      if (person.roleID) {
        await $SystemAPI.roleMemberAdd({ roleID: person.roleID, userID: user.userID })
      }
      if (props.emailReady) {
        await $SystemAPI.userSendInvite({ userID: user.userID })
        person.result = { text: t('home.wizard.team.invited', { email: user.email }) }
      } else {
        person.result = { text: t('home.wizard.team.created', { email: user.email }) }
      }
    } catch (e) {
      failed++
      person.result = {
        error: true,
        text: t('home.wizard.team.failed', { email: person.email, reason: e?.message || e }),
      }
    }
  }
  saving.value = false
  return failed === 0
}

const mode = computed(() => (props.emailReady ? 'invite' : 'create'))
defineExpose({
  action: computed(() => ({
    offered: !props.done || pending.value.length > 0,
    ready: pending.value.length > 0,
    busy: saving.value,
    label: t(`home.wizard.team.${mode.value}Continue`),
    lastLabel: t(`home.wizard.team.${mode.value}Finish`),
    run: invite,
  })),
})
</script>
