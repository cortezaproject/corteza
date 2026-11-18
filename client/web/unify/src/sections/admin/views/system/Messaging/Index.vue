<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.messaging.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full" data-testid="admin-messaging">
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <CEditorSection
          id="messaging"
          icon="pi pi-comments"
          :title="$t('system.messaging.editor.messaging.title')"
          :description="$t('system.messaging.editor.messaging.description')"
        >
          <CInputToggleCard
            v-model="enabled"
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
          <CInputToggleCard
            v-model="roomMentions"
            :label="$t('system.messaging.editor.mentions.room.label')"
            :description="$t('system.messaging.editor.mentions.room.description')"
            data-testid="admin-messaging-room-mentions"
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
              v-model="assistantOn"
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
                  v-model="assistant.agentID"
                  input-id="admin-messaging-agent"
                  :options="agentOptions"
                  option-label="label"
                  option-value="value"
                  :disabled="!assistantOn"
                  data-testid="admin-messaging-agent"
                />
              </CFormGroup>
              <CFormGroup
                :label="$t('system.messaging.editor.assistant.context.label')"
                :description="$t('system.messaging.editor.assistant.context.description')"
                input-id="admin-messaging-context"
              >
                <InputNumber
                  v-model="assistant.contextMessages"
                  input-id="admin-messaging-context"
                  :min="0"
                  :max="100"
                  show-buttons
                  :disabled="!assistantOn"
                  data-testid="admin-messaging-context"
                />
              </CFormGroup>
            </CFormSection>
            <CFormGroup
              :label="$t('system.messaging.editor.assistant.runAs.label')"
              :description="$t('system.messaging.editor.assistant.runAs.description')"
            >
              <CInputUser
                v-model="assistant.runAs"
                show-clear
                :placeholder="$t('system.messaging.editor.assistant.runAs.asker')"
                :disabled="!assistantOn"
                data-testid="admin-messaging-run-as"
              />
            </CFormGroup>
          </div>
        </CEditorSection>

        <CEditorSection
          id="starting"
          icon="pi pi-lock"
          :title="$t('system.messaging.editor.starting.title')"
          :description="$t('system.messaging.editor.starting.description')"
        >
          <div class="flex flex-col gap-2">
            <div
              v-for="op in OPERATIONS"
              :key="op"
              class="flex flex-wrap items-center justify-between gap-3 rounded-md border border-surface px-3 py-2"
            >
              <span class="text-sm font-medium whitespace-normal break-words">
                {{ $t(`permissions.resources.system.component.operations.${op}.title`) }}
              </span>
              <Button
                v-if="canGrant"
                as="router-link"
                :to="{ name: 'admin.permissions', params: { component: 'system' } }"
                :label="$t('system.messaging.editor.starting.open')"
                icon="pi pi-external-link"
                severity="secondary"
                outlined
                size="small"
                :data-testid="`admin-messaging-open-${op.split('.')[0]}`"
              />
            </div>
          </div>
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions>
      <Button
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        :disabled="!canManage"
        data-testid="admin-messaging-save"
        @click="handleSave"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useRBACStore } from '@planetcrust/human-vue'

// Messaging for the whole instance: whether it is on, whether @room calls on
// a room's people, what answers @Human, and where who may start a room or a
// private conversation, or choose a room's assistant, is set (three
// operations on the system component, in Permissions).
const { CEditorSection, CEditorSections, CInputSelect, CInputUser, CLoadingState, CViewContainer } =
  components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const rbac = useRBACStore()

const DISABLED = 'messaging.disabled'
const ROOM_MENTIONS_DISABLED = 'messaging.room-mentions-disabled'
const ASSISTANT = 'messaging.assistant'
const CONTEXT_DEFAULT = 20
const OPERATIONS = ['chat-room.create', 'chat-direct.create', 'chat-room-assistant.manage']

const loading = ref(false)
const saving = ref(false)
const enabled = ref(true)
const roomMentions = ref(true)
// What answers @Human: an empty agent is the shipped assistant, an empty
// run-as whoever asks.
const assistantOn = ref(true)
// The select holds SHIPPED for the shipped assistant: an empty value shows
// as nothing picked.
const SHIPPED = 'shipped'
const assistant = reactive({ agentID: SHIPPED, runAs: null, contextMessages: CONTEXT_DEFAULT })
const agents = ref([])
const agentOptions = computed(() => [
  { value: SHIPPED, label: t('system.messaging.editor.assistant.agent.shipped') },
  ...agents.value.map(a => ({
    value: String(a.agentID),
    label: a.meta?.short || a.handle || String(a.agentID),
  })),
])

const canManage = computed(() => rbac.can('system/', 'settings.manage'))
const canGrant = computed(() => rbac.can('system/', 'grant'))

async function loadSettings() {
  loading.value = true
  try {
    const [result, agentSet] = await Promise.all([
      $SystemAPI.settingsList(),
      $SystemAPI.agentList({ limit: 200 }).catch(() => ({ set: [] })),
    ])
    const setting = name => (result || []).find(s => s.name === name)?.value
    enabled.value = setting(DISABLED) !== true
    roomMentions.value = setting(ROOM_MENTIONS_DISABLED) !== true
    const held = setting(ASSISTANT) || {}
    assistantOn.value = held.disabled !== true
    assistant.agentID = String(held.agentID || SHIPPED)
    assistant.runAs = held.runAs ? String(held.runAs) : null
    assistant.contextMessages = held.contextMessages ?? CONTEXT_DEFAULT
    // the shipped assistant is the empty choice; an instance's own are named
    agents.value = (agentSet?.set || [])
      .filter(a => a.status === 'active' && !a.deletedAt && !Number(a.projectID || 0))
      .filter(a => a.meta?.system !== 'human_assistant' || String(a.agentID) === assistant.agentID)
      .sort((a, b) =>
        String(a.meta?.short || a.handle).localeCompare(String(b.meta?.short || b.handle)),
      )
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({
      values: [
        { name: DISABLED, value: !enabled.value },
        { name: ROOM_MENTIONS_DISABLED, value: !roomMentions.value },
        {
          name: ASSISTANT,
          value: {
            disabled: !assistantOn.value,
            agentID: assistant.agentID === SHIPPED ? '' : assistant.agentID || '',
            runAs: assistant.runAs ? String(assistant.runAs) : '',
            contextMessages: Math.min(Math.max(Number(assistant.contextMessages) || 0, 0), 100),
          },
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

onMounted(() => loadSettings())
</script>
