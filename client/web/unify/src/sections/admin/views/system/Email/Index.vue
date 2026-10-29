<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.email.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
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
            <CFormSection :columns="2">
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
            </CFormSection>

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
            <CFormSection :columns="2">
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
            </CFormSection>
          </div>
        </CEditorSection>

        <CEditorSection
          id="mentions"
          icon="pi pi-at"
          :title="$t('system.email.editor.mentions.title')"
          :description="$t('system.email.editor.mentions.description')"
        >
          <div class="flex flex-col gap-4">
            <CInputToggleCard
              v-model="mentionEmailsEnabled"
              :label="$t('system.email.editor.mentions.enabled.label')"
              :description="$t('system.email.editor.mentions.enabled.description')"
              :hint="$t('system.email.editor.mentions.enabled.hint')"
            />

            <template v-if="mentionEmailsEnabled">
              <Divider />

              <CFormSection :columns="2">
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

                <CFormGroup
                  :label="$t('system.email.editor.mentions.template.label')"
                  :description="$t('system.email.editor.mentions.template.description')"
                >
                  <div class="flex items-center gap-2">
                    <CInputSelect
                      v-model="shownTemplateID"
                      :options="templateOptions"
                      option-label="label"
                      option-value="value"
                      :placeholder="$t('system.email.editor.mentions.template.builtIn')"
                      :hide-search="false"
                      input-id="mention-email-template"
                      class="flex-1 min-w-0"
                    />
                    <Button
                      v-if="shownTemplateID"
                      v-tooltip.top="$t('system.email.editor.mentions.template.open')"
                      as="router-link"
                      :to="{
                        name: 'system.templates.edit',
                        params: { templateID: shownTemplateID },
                      }"
                      :aria-label="$t('system.email.editor.mentions.template.open')"
                      icon="pi pi-external-link"
                      severity="secondary"
                      outlined
                      data-testid="open-mention-template"
                    />
                  </div>
                </CFormGroup>
              </CFormSection>
            </template>
          </div>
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
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { serverFromSetting, serverToSetting, trimServer } from './trimServer'

const { CInputSelect } = components

const { CEditorSection, CEditorSections, CEditorToolbar, CLoadingState, CViewContainer } =
  components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)

const MENTION_EMAIL_DELAY = 'notification.mention-email-delay'
const DEFAULT_MENTION_EMAIL_DELAY = 10
const mentionEmailDelay = ref(DEFAULT_MENTION_EMAIL_DELAY)

const MENTION_EMAILS_DISABLED = 'notification.mention-emails-disabled'
const mentionEmailsEnabled = ref(true)

const MENTION_EMAIL_TEMPLATE = 'notification.mention-email-template-id'
const BUILT_IN_TEMPLATE = 'notification_mention_content'
const mentionEmailTemplateID = ref(null)
const templateOptions = ref([])

// HTML templates a mention email can be rendered with. An empty pick means the
// provisioned built-in one, which the picker shows as chosen without writing it.
const builtInTemplateID = ref(null)
const shownTemplateID = computed({
  get: () => mentionEmailTemplateID.value || builtInTemplateID.value,
  set: v => {
    mentionEmailTemplateID.value = v && v !== builtInTemplateID.value ? v : null
  },
})

async function loadTemplates() {
  const { set = [] } = await $SystemAPI.templateList({
    type: 'text/html',
    partial: false,
    limit: 500,
  })
  builtInTemplateID.value = set.find(tpl => tpl.handle === BUILT_IN_TEMPLATE)?.templateID || null
  templateOptions.value = set.map(tpl => ({
    value: tpl.templateID,
    label:
      tpl.handle === BUILT_IN_TEMPLATE
        ? t('system.email.editor.mentions.template.builtIn')
        : tpl.meta?.short || tpl.handle,
  }))
}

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

    const setting = name => (result || []).find(s => s.name === name)?.value

    const delay = Number(setting(MENTION_EMAIL_DELAY))
    mentionEmailDelay.value = delay > 0 ? delay : DEFAULT_MENTION_EMAIL_DELAY
    mentionEmailsEnabled.value = setting(MENTION_EMAILS_DISABLED) !== true
    mentionEmailTemplateID.value = setting(MENTION_EMAIL_TEMPLATE) || null

    await loadTemplates()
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
        { name: MENTION_EMAILS_DISABLED, value: !mentionEmailsEnabled.value },
        { name: MENTION_EMAIL_TEMPLATE, value: mentionEmailTemplateID.value || '' },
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
