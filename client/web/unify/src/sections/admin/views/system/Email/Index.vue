<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.email.editor.title') }}</span>
  </Teleport>

  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <div v-else class="flex flex-col h-full">
    <CViewContainer class="flex-1 min-h-0">
      <CEditorSections>
        <template #toolbar>
          <CEditorToolbar>
            <Button
              :label="$t('system.email.editor.server.testSmtpConfigs.button')"
              icon="pi pi-bolt"
              severity="secondary"
              size="small"
              outlined
              :loading="testing"
              @click="handleTestSmtp"
            />
          </CEditorToolbar>
        </template>

        <CEditorSection
          id="server"
          icon="pi pi-server"
          :title="$t('system.email.editor.server.title')"
          :description="$t('system.email.editor.server.description')"
        >
          <div class="flex flex-col gap-4">
            <!-- Host : Port -->
            <CFormGroup
              :label="$t('system.email.editor.server.host.label')"
              :description="$t('system.email.editor.server.host.description')"
            >
              <InputGroup>
                <InputText v-model="server.host" placeholder="host.domain.tld" class="flex-1" />
                <InputGroupAddon>:</InputGroupAddon>
                <InputNumber v-model="server.port" :use-grouping="false" class="w-24" />
              </InputGroup>
            </CFormGroup>

            <Divider />

            <!-- User / Password -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <CFormGroup
                :label="$t('system.email.editor.server.user.label')"
                :description="$t('system.email.editor.server.user.description')"
              >
                <InputText v-model="server.user" autocomplete="off" class="w-full" />
              </CFormGroup>
              <CFormGroup
                :label="$t('system.email.editor.server.password.label')"
                :description="$t('system.email.editor.server.password.description')"
              >
                <InputText
                  v-model="server.pass"
                  type="password"
                  autocomplete="off"
                  class="w-full"
                />
              </CFormGroup>
            </div>

            <Divider />

            <!-- From address -->
            <CFormGroup
              :label="$t('system.email.editor.server.from.label')"
              :description="$t('system.email.editor.server.from.description')"
            >
              <InputText v-model="server.from" type="email" class="w-full" />
            </CFormGroup>

            <Divider />

            <!-- TLS -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <CFormGroup
                :label="$t('system.email.editor.server.tlsServerName.label')"
                :description="$t('system.email.editor.server.tlsServerName.description')"
              >
                <InputText v-model="server.tlsServerName" class="w-full" />
              </CFormGroup>
              <CInputToggleCard
                v-model="server.tlsInsecure"
                :label="$t('system.email.editor.server.tlsInsecure.label')"
                :description="$t('system.email.editor.server.tlsInsecure.description')"
              />
            </div>
          </div>
        </CEditorSection>

        <CEditorSection
          id="mentions"
          icon="pi pi-at"
          :title="$t('system.email.editor.mentions.title')"
          :description="$t('system.email.editor.mentions.description')"
        >
          <CFormGroup
            :label="$t('system.email.editor.mentions.delay.label')"
            :description="$t('system.email.editor.mentions.delay.description')"
          >
            <InputNumber
              v-model="mentionEmailDelay"
              :min="1"
              :max="1440"
              :use-grouping="false"
              suffix=" min"
              input-id="mention-email-delay"
              class="w-40"
            />
          </CFormGroup>
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions>
      <Button
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        @click="handleSave"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { serverFromSetting, serverToSetting, trimServer } from './trimServer'

const { CEditorSection, CEditorSections, CEditorToolbar, CViewContainer } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)

const MENTION_EMAIL_DELAY = 'notification.mention-email-delay'
const DEFAULT_MENTION_EMAIL_DELAY = 10
const mentionEmailDelay = ref(DEFAULT_MENTION_EMAIL_DELAY)

const server = reactive({
  host: '',
  port: 25,
  user: '',
  pass: '',
  from: '',
  tlsInsecure: false,
  tlsServerName: '',
})

async function loadSettings() {
  loading.value = true
  try {
    const result = await $SystemAPI.settingsList()
    const smtpSetting = (result || []).find(s => s.name === 'smtp.servers')

    if (
      smtpSetting &&
      smtpSetting.value &&
      smtpSetting.value.length > 0 &&
      typeof smtpSetting.value[0] === 'object'
    ) {
      Object.assign(server, serverFromSetting(smtpSetting.value[0]))
    }

    const delay = Number((result || []).find(s => s.name === MENTION_EMAIL_DELAY)?.value)
    mentionEmailDelay.value = delay > 0 ? delay : DEFAULT_MENTION_EMAIL_DELAY
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    const trimmed = trimServer(server)
    Object.assign(server, trimmed)

    await $SystemAPI.settingsUpdate({
      values: [
        { name: 'smtp.servers', value: [serverToSetting(trimmed)] },
        {
          name: MENTION_EMAIL_DELAY,
          value: mentionEmailDelay.value || DEFAULT_MENTION_EMAIL_DELAY,
        },
      ],
    })
    $toast.toastSuccess(t('notification.settings.update.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

async function handleTestSmtp() {
  testing.value = true
  try {
    const trimmed = trimServer(server)
    const response = await $SystemAPI.smtpConfigurationCheckerCheck({
      host: trimmed.host,
      port: parseInt(trimmed.port),
      recipients: [trimmed.from],
      username: trimmed.user,
      password: trimmed.pass,
      tlsInsecure: trimmed.tlsInsecure,
      tlsServerName: trimmed.tlsServerName,
    })

    if (Object.values(response).every(resp => resp === '')) {
      $toast.toastSuccess(t('notification.settings.system.smtpCheck.success'))
    }

    Object.keys(response).forEach(key => {
      if (response[key]) {
        $toast.toastWarning(`${key}: ${response[key]}`)
      }
    })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.system.smtpCheck.error'))(e)
  } finally {
    testing.value = false
  }
}

onMounted(() => loadSettings())
</script>
