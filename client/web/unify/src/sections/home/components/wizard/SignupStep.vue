<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body">{{ $t('home.wizard.signup.lead') }}</p>

    <CInputChoices v-model="picked" :options="choices" cards layout="column" />

    <CNotice v-if="error" tone="attention">{{ error }}</CNotice>
    <CNotice v-else-if="done && picked === current" tone="positive">
      {{ $t(`home.wizard.signup.${current}.saved`) }}
    </CNotice>

    <div>
      <Button
        :label="$t('home.wizard.signup.save')"
        :loading="saving"
        data-test-id="home-wizard-signup-save"
        @click="save"
      />
    </div>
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
// other administrator is asked again.
const props = defineProps({
  done: { type: Boolean, default: false },
  open: { type: Boolean, default: true },
})
const emit = defineEmits(['saved'])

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

async function save() {
  saving.value = true
  error.value = ''
  try {
    const open = picked.value === 'anyone'
    const values = []
    if (open !== props.open) values.push({ name: 'auth.internal.signup.enabled', value: open })
    if (open) values.push({ name: 'auth.internal.signup.decided', value: true })
    if (values.length) await $SystemAPI.settingsUpdate({ values })
    emit('saved')
  } catch (e) {
    error.value = e?.message || String(e)
  } finally {
    saving.value = false
  }
}
</script>
