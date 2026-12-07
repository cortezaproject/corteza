<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body">{{ $t('home.wizard.email.lead') }}</p>

    <CNotice v-if="done" tone="positive">{{ $t('home.wizard.email.done') }}</CNotice>

    <template v-else>
      <SmtpServerFields v-model="server" fold-tls />

      <CNotice v-if="problems.length" tone="attention">
        <ul class="m-0 flex flex-col gap-1 ps-4">
          <li v-for="p in problems" :key="p" class="whitespace-normal break-words">{{ p }}</li>
        </ul>
      </CNotice>
      <CNotice v-else-if="checked" tone="positive">{{ $t('home.wizard.email.checked') }}</CNotice>

      <div class="flex flex-wrap gap-2">
        <Button
          :label="$t('home.wizard.email.check')"
          severity="secondary"
          outlined
          :loading="checking"
          :disabled="!server.host"
          @click="check"
        />
      </div>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import SmtpServerFields from '../../../admin/views/system/Email/SmtpServerFields.vue'
import { checkSmtpServer } from '../../../admin/views/system/Email/smtp'
import { serverToSetting, trimServer } from '../../../admin/views/system/Email/trimServer'

const { CNotice } = components

// The outgoing mail server, with the same fields and check as
// Administration › Email; saving, the action the wizard's footer runs, stores
// it as the instance's only server.
const props = defineProps({ done: { type: Boolean, default: false } })

const { t } = useI18n()

const $SystemAPI = inject('$SystemAPI')

const server = ref({
  host: '',
  port: 587,
  user: '',
  pass: '',
  from: '',
  tlsInsecure: false,
  tlsServerName: '',
})

const checking = ref(false)
const checked = ref(false)
const saving = ref(false)
const problems = ref([])

async function check() {
  checking.value = true
  checked.value = false
  try {
    problems.value = await checkSmtpServer($SystemAPI, server.value)
    checked.value = true
  } catch (e) {
    problems.value = [e?.message || String(e)]
  } finally {
    checking.value = false
  }
}

// true once the server is stored
async function save() {
  saving.value = true
  try {
    const trimmed = trimServer(server.value)
    server.value = trimmed
    await $SystemAPI.settingsUpdate({
      values: [{ name: 'smtp.servers', value: [serverToSetting(trimmed)] }],
    })
    return true
  } catch (e) {
    problems.value = [e?.message || String(e)]
    return false
  } finally {
    saving.value = false
  }
}

defineExpose({
  action: computed(() => ({
    offered: !props.done,
    ready: !!server.value.host && !!server.value.from,
    busy: saving.value,
    label: t('home.wizard.email.continue'),
    lastLabel: t('home.wizard.email.finish'),
    run: save,
  })),
})
</script>
