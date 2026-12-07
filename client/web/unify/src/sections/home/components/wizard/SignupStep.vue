<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body">{{ $t('home.wizard.signup.lead') }}</p>

    <CInputChoices v-model="picked" :options="choices" cards layout="column" />

    <CNotice v-if="error" tone="attention">{{ error }}</CNotice>
    <CNotice v-else-if="done && picked === current" tone="positive">
      {{ $t(`home.wizard.signup.${current}.saved`) }}
    </CNotice>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const { CInputChoices, CNotice } = components

// Who may create an account on this instance: anyone who reaches it, or only
// people an administrator invites (auth.internal.signup.enabled). Keeping it
// open is recorded for the instance (auth.internal.signup.decided), so no
// other administrator is asked again. Saving is the action the wizard's footer
// runs, offered while the step is open or the choice differs from the stored one.
const props = defineProps({
  done: { type: Boolean, default: false },
  open: { type: Boolean, default: true },
})

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const choices = computed(() =>
  ['inviteOnly', 'anyone'].map(value => ({
    value,
    label: t(`home.wizard.signup.${value}.label`),
    hint: t(`home.wizard.signup.${value}.hint`),
    testId: `home-wizard-signup-${value}`,
  })),
)

const current = computed(() => (props.open ? 'anyone' : 'inviteOnly'))
const picked = ref(current.value)
watch(current, v => (picked.value = v))

const saving = ref(false)
const error = ref('')

// true once the choice is stored
async function save() {
  saving.value = true
  error.value = ''
  try {
    const open = picked.value === 'anyone'
    const values = []
    if (open !== props.open) values.push({ name: 'auth.internal.signup.enabled', value: open })
    if (open) values.push({ name: 'auth.internal.signup.decided', value: true })
    if (values.length) await $SystemAPI.settingsUpdate({ values })
    return true
  } catch (e) {
    error.value = e?.message || String(e)
    return false
  } finally {
    saving.value = false
  }
}

defineExpose({
  action: computed(() => ({
    offered: !props.done || picked.value !== current.value,
    ready: true,
    busy: saving.value,
    label: t('home.wizard.signup.continue'),
    lastLabel: t('home.wizard.signup.finish'),
    run: save,
  })),
})
</script>
