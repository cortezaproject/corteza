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
          icon="pi pi-at"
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
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useRBACStore } from '@planetcrust/human-vue'

// Messaging for the whole instance: whether it is on, whether @room calls on
// a room's people, and where who may start a room or a private conversation
// is set (two operations on the system component, in Permissions).
const { CEditorSection, CEditorSections, CLoadingState, CViewContainer } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const rbac = useRBACStore()

const DISABLED = 'messaging.disabled'
const ROOM_MENTIONS_DISABLED = 'messaging.room-mentions-disabled'
const OPERATIONS = ['chat-room.create', 'chat-direct.create']

const loading = ref(false)
const saving = ref(false)
const enabled = ref(true)
const roomMentions = ref(true)

const canManage = computed(() => rbac.can('system/', 'settings.manage'))
const canGrant = computed(() => rbac.can('system/', 'grant'))

async function loadSettings() {
  loading.value = true
  try {
    const result = (await $SystemAPI.settingsList()) || []
    const setting = name => result.find(s => s.name === name)?.value
    enabled.value = setting(DISABLED) !== true
    roomMentions.value = setting(ROOM_MENTIONS_DISABLED) !== true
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
