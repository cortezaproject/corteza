<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.messaging.editor.title') }}</span>
  </Teleport>

  <div class="flex flex-col h-full">
    <CViewContainer class="flex-1 min-h-0 flex flex-col gap-4">
      <MessagingHeader class="shrink-0">
        <template v-if="held" #actions>
          <CSavedAt :at="savedAt" :dirty="dirty" />
          <Button
            size="small"
            :label="$t('general.label.save')"
            icon="pi pi-check"
            :loading="saving"
            :disabled="!canManage || !dirty"
            data-testid="admin-messaging-save"
            @click="handleSave"
          />
        </template>
      </MessagingHeader>
      <CLoadingState v-if="loading" fill />
      <CErrorState
        v-else-if="loadFailed !== null"
        :message="$t('system.messaging.editor.loadFailed')"
        :detail="loadFailed"
        retry
        data-testid="admin-messaging-load-failed"
        @retry="loadSettings"
      />
      <CEditorSections v-else-if="held" fill class="min-h-0" data-testid="admin-messaging">
        <CEditorSection
          id="messaging"
          icon="pi pi-comments"
          :title="$t('system.messaging.editor.messaging.title')"
          :description="$t('system.messaging.editor.messaging.description')"
        >
          <CNotice
            v-if="messagingButtonHidden"
            tone="attention"
            class="mb-4"
            data-testid="admin-messaging-topbar-hidden"
          >
            <span class="flex flex-wrap items-center gap-x-3 gap-y-1">
              {{ $t('system.messaging.editor.messaging.topBar.hidden') }}
              <RouterLink
                :to="{ name: 'ui.appearance', hash: '#top-bar' }"
                class="font-semibold underline"
              >
                {{ $t('system.messaging.editor.messaging.topBar.link') }}
              </RouterLink>
            </span>
          </CNotice>
          <CInputToggleCard
            v-model="draft.enabled"
            :label="$t('system.messaging.editor.messaging.enabled.label')"
            :description="$t('system.messaging.editor.messaging.enabled.description')"
            data-testid="admin-messaging-enabled"
          />
        </CEditorSection>

        <CEditorSection
          id="mentions"
          icon="pi pi-volume-up"
          :title="$t('system.messaging.editor.mentions.title')"
          :description="$t('system.messaging.editor.mentions.description')"
        >
          <div class="flex flex-col gap-4">
            <CInputToggleCard
              v-model="draft.roomMentions"
              :label="$t('system.messaging.editor.mentions.room.label')"
              :description="$t('system.messaging.editor.mentions.room.description')"
              data-testid="admin-messaging-room-mentions"
            />
            <CInputToggleCard
              v-model="draft.mentionBells"
              :label="$t('system.messaging.editor.mentions.bells.label')"
              :description="$t('system.messaging.editor.mentions.bells.description')"
              :hint="$t('system.messaging.editor.mentions.bells.hint')"
              data-testid="admin-messaging-mention-bells"
            />
            <CInputToggleCard
              :model-value="draft.mentionBells && draft.mentionEmails"
              :label="$t('system.messaging.editor.mentions.emails.label')"
              :description="$t('system.messaging.editor.mentions.emails.description')"
              :disabled="!draft.mentionBells"
              data-testid="admin-messaging-mention-emails"
              @update:model-value="draft.mentionEmails = $event"
            />

            <template v-if="draft.mentionBells && draft.mentionEmails">
              <CFormSection :columns="2">
                <CFormGroup
                  :label="$t('system.messaging.editor.mentions.delay.label')"
                  :description="$t('system.messaging.editor.mentions.delay.description')"
                  input-id="admin-messaging-mention-delay"
                >
                  <InputNumber
                    v-model="delayShown"
                    :min="1"
                    :max="1440"
                    :use-grouping="false"
                    suffix=" min"
                    input-id="admin-messaging-mention-delay"
                    class="w-40"
                    data-testid="admin-messaging-mention-delay"
                  />
                </CFormGroup>

                <CFormGroup
                  :label="$t('system.messaging.editor.mentions.template.label')"
                  :description="$t('system.messaging.editor.mentions.template.description')"
                  input-id="admin-messaging-mention-template"
                >
                  <div class="flex items-center gap-2">
                    <CInputSelect
                      v-model="templateShown"
                      :options="templateOptions"
                      option-label="label"
                      option-value="value"
                      :placeholder="$t('system.messaging.editor.mentions.template.builtIn')"
                      :hide-search="false"
                      input-id="admin-messaging-mention-template"
                      class="flex-1 min-w-0"
                      data-testid="admin-messaging-mention-template"
                    />
                    <Button
                      v-if="templateShown"
                      v-tooltip.top="$t('system.messaging.editor.mentions.template.open')"
                      as="router-link"
                      :to="{
                        name: 'system.templates.edit',
                        params: { templateID: templateShown },
                      }"
                      :aria-label="$t('system.messaging.editor.mentions.template.open')"
                      icon="pi pi-external-link"
                      severity="secondary"
                      outlined
                      data-testid="admin-messaging-open-mention-template"
                      target="_blank"
                      rel="noopener"
                    />
                  </div>
                </CFormGroup>
              </CFormSection>
            </template>
          </div>
        </CEditorSection>

        <CEditorSection
          id="receipts"
          icon="pi pi-eye"
          :title="$t('system.messaging.editor.receipts.title')"
          :description="$t('system.messaging.editor.receipts.description')"
        >
          <CInputToggleCard
            v-model="draft.readReceipts"
            :label="$t('system.messaging.editor.receipts.shown.label')"
            :description="$t('system.messaging.editor.receipts.shown.description')"
            data-testid="admin-messaging-read-receipts"
          />
        </CEditorSection>

        <CEditorSection
          id="assistant"
          resource="corteza::system:agent"
          :title="$t('system.messaging.editor.assistant.title')"
          :description="$t('system.messaging.editor.assistant.description')"
        >
          <div class="flex flex-col gap-4" data-testid="admin-messaging-assistant">
            <CInputToggleCard
              v-model="draft.assistantOn"
              :label="$t('system.messaging.editor.assistant.enabled.label')"
              :description="$t('system.messaging.editor.assistant.enabled.description')"
              data-testid="admin-messaging-assistant-enabled"
            />
            <CFormSection :columns="2">
              <CFormGroup
                :label="$t('system.messaging.editor.assistant.agent.label')"
                :description="$t('system.messaging.editor.assistant.agent.description')"
                input-id="admin-messaging-agent"
              >
                <CInputSelect
                  v-model="agentPick"
                  input-id="admin-messaging-agent"
                  :options="agentOptions"
                  option-label="label"
                  option-value="value"
                  :disabled="!draft.assistantOn"
                  data-testid="admin-messaging-agent"
                />
              </CFormGroup>
              <CFormGroup
                :label="$t('system.messaging.editor.assistant.context.label')"
                :description="$t('system.messaging.editor.assistant.context.description')"
                input-id="admin-messaging-context"
              >
                <InputNumber
                  v-model="contextShown"
                  input-id="admin-messaging-context"
                  :min="0"
                  :max="100"
                  show-buttons
                  :disabled="!draft.assistantOn"
                  data-testid="admin-messaging-context"
                />
              </CFormGroup>
              <CFormGroup
                :label="$t('system.messaging.editor.assistant.runAs.label')"
                :description="$t('system.messaging.editor.assistant.runAs.description')"
              >
                <CInputUser
                  v-model="draft.runAs"
                  show-clear
                  :placeholder="$t('system.messaging.editor.assistant.runAs.asker')"
                  :disabled="!draft.assistantOn"
                  data-testid="admin-messaging-run-as"
                />
              </CFormGroup>
            </CFormSection>
          </div>
        </CEditorSection>

        <CEditorSection
          id="rooms"
          icon="pi pi-users"
          :title="$t('system.messaging.editor.rooms.title')"
          :description="$t('system.messaging.editor.rooms.description')"
        >
          <div class="flex flex-col gap-4" data-testid="admin-messaging-rooms">
            <CFormSection :columns="2">
              <CInputToggleCard
                v-model="draft.roomName"
                :label="$t('system.messaging.editor.rooms.name.label')"
                :description="$t('system.messaging.editor.rooms.name.description')"
                data-testid="admin-messaging-room-name"
              />
              <CInputToggleCard
                v-model="draft.roomPeople"
                :label="$t('system.messaging.editor.rooms.people.label')"
                :description="$t('system.messaging.editor.rooms.people.description')"
                data-testid="admin-messaging-room-people"
              />
              <CInputToggleCard
                v-model="draft.roomAssistant"
                :label="$t('system.messaging.editor.rooms.assistant.label')"
                :description="$t('system.messaging.editor.rooms.assistant.description')"
                :hint="draft.runAs ? $t('system.messaging.editor.rooms.assistant.hint') : undefined"
                :disabled="!draft.assistantOn"
                data-testid="admin-messaging-room-assistant"
              />
            </CFormSection>
          </div>
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useRBACStore } from '@planetcrust/human-vue'
import { listAll } from '@/utils/listAll'
import MessagingHeader from './MessagingHeader.vue'

// Messaging for the whole instance: whether it is on, what a conversation sends
// a person (@room, the bell, emails with their own delay and template), read receipts,
// what answers @Human and what rooms may change about themselves.
const {
  CEditorSection,
  CEditorSections,
  CErrorState,
  CInputSelect,
  CInputUser,
  CLoadingState,
  CNotice,
  CViewContainer,
  CSavedAt,
} = components

// When this page last saved, for its header.
const savedAt = ref(null)
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const rbac = useRBACStore()

const DISABLED = 'messaging.disabled'
const ROOM_MENTIONS_DISABLED = 'messaging.room-mentions-disabled'
const ASSISTANT = 'messaging.assistant'
const ROOM_NAME_FIXED = 'messaging.room-name-fixed'
const ROOM_PEOPLE_FIXED = 'messaging.room-people-fixed'
const ROOM_ASSISTANT = 'messaging.room-assistant'
const READ_RECEIPTS_HIDDEN = 'messaging.read-receipts-hidden'
const MENTION_BELLS_DISABLED = 'messaging.mention-bells-disabled'
const MENTION_EMAILS_DISABLED = 'messaging.mention-emails-disabled'
const MENTION_EMAIL_DELAY = 'messaging.mention-email-delay'
const MENTION_EMAIL_TEMPLATE = 'messaging.mention-email-template-id'
const DELAY_DEFAULT = 10
const BUILT_IN_TEMPLATE = 'notification_mention_content'
const CONTEXT_DEFAULT = 20
const TOPBAR = 'ui.topbar'

const loading = ref(false)
const saving = ref(false)
// Why the settings could not be read; null while nothing failed.
const loadFailed = ref(null)

// The settings as read: the rows, the assistant's object as stored.
const held = ref(null)

// Whether Appearance hides the top bar's Messaging button and its drawer.
const messagingButtonHidden = ref(false)

// The form: an empty agent is the shipped assistant, an empty run-as whoever
// asks, a null count the instance's default.
const draft = reactive({
  enabled: true,
  roomMentions: true,
  mentionBells: true,
  mentionEmails: true,
  mentionEmailDelay: null,
  mentionEmailTemplateID: null,
  assistantOn: true,
  agentID: '',
  runAs: null,
  contextMessages: null,
  roomName: true,
  roomPeople: true,
  roomAssistant: false,
  readReceipts: true,
})

// The select holds SHIPPED for the shipped assistant: an empty value shows
// as nothing picked.
const SHIPPED = 'shipped'
const agentPick = computed({
  get: () => draft.agentID || SHIPPED,
  set: v => (draft.agentID = v === SHIPPED ? '' : String(v || '')),
})

// The count shown: the instance's default while none is set.
const contextShown = computed({
  get: () => draft.contextMessages ?? CONTEXT_DEFAULT,
  set: v => (draft.contextMessages = v ?? null),
})

// The minutes shown: the server's default while none is set.
const delayShown = computed({
  get: () => draft.mentionEmailDelay ?? DELAY_DEFAULT,
  set: v => (draft.mentionEmailDelay = v ?? null),
})

// HTML templates a mention email can be rendered with; an empty pick is the
// built-in one, shown as chosen without being written.
const templateOptions = ref([])
const builtInTemplateID = ref(null)
const templateShown = computed({
  get: () => draft.mentionEmailTemplateID || builtInTemplateID.value,
  set: v => (draft.mentionEmailTemplateID = v && v !== builtInTemplateID.value ? v : null),
})

const agents = ref([])
// The instance's active assistants; the one the setting holds stays listed
// when it is not among them.
const agentOptions = computed(() => {
  const out = [
    { value: SHIPPED, label: t('system.messaging.editor.assistant.agent.shipped') },
    ...agents.value.map(a => ({
      value: String(a.agentID),
      label: a.meta?.short || a.handle || String(a.agentID),
    })),
  ]
  if (draft.agentID && !out.some(o => o.value === draft.agentID)) {
    out.push({ value: draft.agentID, label: t('system.messaging.editor.assistant.agent.other') })
  }
  return out
})

// The form as the settings it stands for.
function formOf(source) {
  const count = source.contextMessages
  return {
    disabled: !source.enabled,
    roomMentionsDisabled: !source.roomMentions,
    mentionBellsDisabled: !source.mentionBells,
    mentionEmailsDisabled: !source.mentionEmails,
    mentionEmailDelay:
      source.mentionEmailDelay === null || source.mentionEmailDelay === undefined
        ? null
        : Math.min(Math.max(Number(source.mentionEmailDelay) || 1, 1), 1440),
    mentionEmailTemplateID: source.mentionEmailTemplateID
      ? String(source.mentionEmailTemplateID)
      : null,
    roomNameFixed: !source.roomName,
    roomPeopleFixed: !source.roomPeople,
    roomAssistant: !!source.roomAssistant,
    readReceiptsHidden: !source.readReceipts,
    assistant: {
      disabled: !source.assistantOn,
      agentID: String(source.agentID || ''),
      runAs: source.runAs ? String(source.runAs) : '',
      contextMessages:
        count === null || count === undefined || count === ''
          ? null
          : Math.min(Math.max(Number(count) || 0, 0), 100),
    },
  }
}

// The form as it was loaded.
function fromHeld(h) {
  const a = h.assistant
  return {
    enabled: !h.disabled,
    roomMentions: !h.roomMentionsDisabled,
    mentionBells: !h.mentionBellsDisabled,
    mentionEmails: !h.mentionEmailsDisabled,
    mentionEmailDelay: h.mentionEmailDelay ?? null,
    mentionEmailTemplateID: h.mentionEmailTemplateID || null,
    roomName: !h.roomNameFixed,
    roomPeople: !h.roomPeopleFixed,
    roomAssistant: !!h.roomAssistant,
    readReceipts: !h.readReceiptsHidden,
    assistantOn: a.disabled !== true,
    agentID: a.agentID ? String(a.agentID) : '',
    runAs: a.runAs ? String(a.runAs) : null,
    contextMessages: a.contextMessages ?? null,
  }
}

const changes = computed(() => {
  if (!held.value) return {}
  const now = formOf(draft)
  const was = formOf(fromHeld(held.value))
  const out = {}
  if (now.disabled !== was.disabled) out.disabled = true
  if (now.roomMentionsDisabled !== was.roomMentionsDisabled) out.roomMentionsDisabled = true
  for (const key of [
    'roomNameFixed',
    'roomPeopleFixed',
    'roomAssistant',
    'readReceiptsHidden',
    'mentionBellsDisabled',
    'mentionEmailsDisabled',
    'mentionEmailDelay',
    'mentionEmailTemplateID',
  ]) {
    if (now[key] !== was[key]) out[key] = true
  }
  if (JSON.stringify(now.assistant) !== JSON.stringify(was.assistant)) out.assistant = true
  return out
})
const dirty = computed(() => Object.keys(changes.value).length > 0)

const canManage = computed(() => rbac.can('system/', 'settings.manage'))

async function loadSettings() {
  loading.value = true
  loadFailed.value = null
  try {
    const [result, agentSet, templateSet] = await Promise.all([
      $SystemAPI.settingsList(),
      $SystemAPI.agentList({ limit: 200 }).catch(() => ({ set: [] })),
      listAll($SystemAPI, 'templateList', { type: 'text/html', partial: false, limit: 500 }).catch(
        () => ({
          set: [],
        }),
      ),
    ])
    const setting = name => (result || []).find(s => s.name === name)?.value
    const assistant = setting(ASSISTANT)
    held.value = {
      disabled: setting(DISABLED) === true,
      roomMentionsDisabled: setting(ROOM_MENTIONS_DISABLED) === true,
      roomNameFixed: setting(ROOM_NAME_FIXED) === true,
      roomPeopleFixed: setting(ROOM_PEOPLE_FIXED) === true,
      roomAssistant: setting(ROOM_ASSISTANT) === true,
      readReceiptsHidden: setting(READ_RECEIPTS_HIDDEN) === true,
      mentionBellsDisabled: setting(MENTION_BELLS_DISABLED) === true,
      mentionEmailsDisabled: setting(MENTION_EMAILS_DISABLED) === true,
      mentionEmailDelay:
        Number(setting(MENTION_EMAIL_DELAY)) > 0 ? Number(setting(MENTION_EMAIL_DELAY)) : null,
      mentionEmailTemplateID: setting(MENTION_EMAIL_TEMPLATE)
        ? String(setting(MENTION_EMAIL_TEMPLATE))
        : null,
      assistant: assistant && typeof assistant === 'object' ? assistant : {},
    }
    Object.assign(draft, fromHeld(held.value))
    messagingButtonHidden.value = setting(TOPBAR)?.hideMessagingSidebar === true
    const templates = templateSet?.set || []
    builtInTemplateID.value =
      templates.find(tpl => tpl.handle === BUILT_IN_TEMPLATE)?.templateID || null
    templateOptions.value = templates.map(tpl => ({
      value: tpl.templateID,
      label:
        tpl.handle === BUILT_IN_TEMPLATE
          ? t('system.messaging.editor.mentions.template.builtIn')
          : tpl.meta?.short || tpl.handle,
    }))
    // the shipped assistant is the empty choice; an instance's own are named
    agents.value = (agentSet?.set || [])
      .filter(a => a.status === 'active' && !a.deletedAt && !Number(a.projectID || 0))
      .filter(a => a.meta?.system !== 'human_assistant' || String(a.agentID) === draft.agentID)
      .sort((a, b) =>
        String(a.meta?.short || a.handle).localeCompare(String(b.meta?.short || b.handle)),
      )
  } catch (e) {
    held.value = null
    loadFailed.value = String(e?.message || '')
  } finally {
    loading.value = false
  }
}

// Writes the settings that changed; the assistant's keeps what it held besides
// the form's fields, and a count left unset stays unset.
async function handleSave() {
  const now = formOf(draft)
  const values = []
  if (changes.value.disabled) values.push({ name: DISABLED, value: now.disabled })
  if (changes.value.roomMentionsDisabled) {
    values.push({ name: ROOM_MENTIONS_DISABLED, value: now.roomMentionsDisabled })
  }
  if (changes.value.mentionBellsDisabled) {
    values.push({ name: MENTION_BELLS_DISABLED, value: now.mentionBellsDisabled })
  }
  if (changes.value.mentionEmailsDisabled) {
    values.push({ name: MENTION_EMAILS_DISABLED, value: now.mentionEmailsDisabled })
  }
  if (changes.value.mentionEmailDelay) {
    values.push({ name: MENTION_EMAIL_DELAY, value: now.mentionEmailDelay })
  }
  if (changes.value.mentionEmailTemplateID) {
    values.push({ name: MENTION_EMAIL_TEMPLATE, value: now.mentionEmailTemplateID || '' })
  }
  if (changes.value.roomNameFixed) values.push({ name: ROOM_NAME_FIXED, value: now.roomNameFixed })
  if (changes.value.roomPeopleFixed) {
    values.push({ name: ROOM_PEOPLE_FIXED, value: now.roomPeopleFixed })
  }
  if (changes.value.roomAssistant) values.push({ name: ROOM_ASSISTANT, value: now.roomAssistant })
  if (changes.value.readReceiptsHidden) {
    values.push({ name: READ_RECEIPTS_HIDDEN, value: now.readReceiptsHidden })
  }
  let assistant = held.value.assistant
  if (changes.value.assistant) {
    const { contextMessages, ...rest } = now.assistant
    assistant = { ...held.value.assistant, ...rest }
    if (contextMessages === null) delete assistant.contextMessages
    else assistant.contextMessages = contextMessages
    values.push({ name: ASSISTANT, value: assistant })
  }
  if (!values.length) return

  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({ values })
    held.value = {
      disabled: now.disabled,
      roomMentionsDisabled: now.roomMentionsDisabled,
      roomNameFixed: now.roomNameFixed,
      roomPeopleFixed: now.roomPeopleFixed,
      roomAssistant: now.roomAssistant,
      readReceiptsHidden: now.readReceiptsHidden,
      mentionBellsDisabled: now.mentionBellsDisabled,
      mentionEmailsDisabled: now.mentionEmailsDisabled,
      mentionEmailDelay: now.mentionEmailDelay,
      mentionEmailTemplateID: now.mentionEmailTemplateID,
      assistant,
    }
    $toast.toastSuccess(t('notification.settings.update.success'))
    savedAt.value = new Date()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
