<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.email.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CEditorSections class="flex-1 min-h-0 w-full p-4 md:p-6">
      <template #toolbar>
        <CPageHeader
          resource="console:email"
          :title="$t('system.email.editor.title')"
          :description="$t('system.email.editor.description')"
          data-test-id="email-header"
        >
          <template #actions>
            <Button
              :label="$t('system.email.editor.server.testSmtpConfigs.button')"
              icon="pi pi-bolt"
              severity="secondary"
              size="small"
              outlined
              :loading="testing"
              @click="handleTestSmtp"
            />
            <CSavedAt :at="savedAt" :dirty="isDirty()" />
            <Button
              size="small"
              :label="$t('general.label.save')"
              icon="pi pi-check"
              :loading="saving"
              @click="handleSave"
              :disabled="!isDirty()"
              data-test-id="editor-save"
            />
          </template>
        </CPageHeader>
      </template>

      <CEditorSection
        id="server"
        icon="pi pi-server"
        :title="$t('system.email.editor.server.title')"
        :description="$t('system.email.editor.server.description')"
      >
        <SmtpServerFields :model-value="server" />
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
                    target="_blank"
                    rel="noopener"
                  />
                </div>
              </CFormGroup>
            </CFormSection>
          </template>
        </div>
      </CEditorSection>
    </CEditorSections>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useDraftGuard } from '@planetcrust/human-vue'
import SmtpServerFields from './SmtpServerFields.vue'
import { checkSmtpServer } from './smtp'
import { serverFromSetting, serverToSetting, trimServer } from './trimServer'
import { listAll } from '@/utils/listAll'

const { CInputSelect, CSavedAt } = components

// When this page last saved, for its header.
const savedAt = ref(null)
// Whether the page holds a change Save has not stored yet.
const { capture, isDirty } = useDraftGuard({
  draft: () => server,
  busy: () => saving.value,
  extra: () => [mentionEmailDelay.value, mentionEmailsEnabled.value, mentionEmailTemplateID.value],
})

const { CEditorSection, CEditorSections, CLoadingState, CPageHeader } = components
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
  const { set = [] } = await listAll($SystemAPI, 'templateList', {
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
    capture()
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
    capture()
    savedAt.value = new Date()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

async function handleTestSmtp() {
  testing.value = true
  try {
    const problems = await checkSmtpServer($SystemAPI, server)
    if (!problems.length) {
      $toast.toastSuccess(t('notification.settings.system.smtpCheck.success'))
    }
    problems.forEach(p => $toast.toastWarning(p))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.system.smtpCheck.error'))(e)
  } finally {
    testing.value = false
  }
}

onMounted(() => loadSettings())
</script>
