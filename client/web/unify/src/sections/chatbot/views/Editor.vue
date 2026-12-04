<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="isCreate">{{ $t('chatbot.editor.titleCreate') }}</span>
    <template v-else>
      <TopbarTile v-bind="topbarTile" />
      <span>
        {{ chatbot?.name || chatbot?.handle || $t('chatbot.editor.titleEdit') }}
      </span>
    </template>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else-if="chatbot" class="flex flex-col h-full overflow-hidden">
    <div class="flex-1 flex flex-row min-h-0 overflow-hidden">
      <CViewContainer width="sections" class="flex-1 flex flex-col min-h-0">
        <CEditorSections v-model:view="activeView" fill :aside="390" :views="views">
          <template #toolbar>
            <CEditorToolbar
              :title="
                isCreate ? $t('chatbot.editor.titleCreate') : chatbot?.name || chatbot?.handle
              "
              :description="isCreate ? '' : chatbot?.description"
              resource="system:chatbot"
              :icon="headerTile.icon"
              :hue="headerTile.hue"
              :back-to="true"
              @back="goBack({ name: 'chatbot' })"
              :saved-at="savedAt"
              :dirty="isDirty()"
              :permissions="
                !isCreate && chatbot.canGrant
                  ? {
                      resource: `corteza::system:chatbot/${route.params.chatbotID}`,
                      title: chatbot?.name || chatbot?.handle || route.params.chatbotID,
                      target: chatbot?.name || chatbot?.handle || route.params.chatbotID,
                    }
                  : null
              "
              :remove="
                !isCreate && chatbot.canDeleteChatbot
                  ? {
                      label: $t('general.label.delete'),
                      message: $t('chatbot.list.delete'),
                      header: chatbot?.name || chatbot?.handle || $t('general.label.delete'),
                    }
                  : null
              "
              @remove="handleDelete"
            >
              <template v-if="!isCreate" #status>
                <CPill :tone="chatbot.enabled ? 'green' : 'neutral'">
                  {{ chatbot.enabled ? $t('general.enabled') : $t('general.disabled') }}
                </CPill>
              </template>
              <template v-if="!isCreate">
                <Button
                  v-if="!previewDocked"
                  type="button"
                  :label="$t('chatbot.editor.preview.show')"
                  icon="pi pi-eye"
                  severity="secondary"
                  size="small"
                  :aria-expanded="previewOpen ? 'true' : 'false'"
                  data-testid="chatbot-preview-open"
                  @click="previewOpen = true"
                />
              </template>
              <template #save>
                <Button
                  v-if="canEdit"
                  data-test-id="editor-save"
                  size="small"
                  type="button"
                  :label="$t('general.label.save')"
                  icon="pi pi-check"
                  :loading="saving"
                  :disabled="!canSave || !isDirty()"
                  @click="handleSubmit"
                />
              </template>
            </CEditorToolbar>
          </template>

          <General
            v-model:chatbot="chatbot"
            :is-create="isCreate"
            :projectID="projectID"
            :disabled="!canEdit"
            @regenerate-key="handleRegenerateKey"
          />
          <Scenarios
            v-model:scenarios="chatbot.scenarios"
            :agents="agents"
            v-model:handoff="chatbot.handoff"
            :disabled="!canEdit"
          />
          <Styling
            v-model:styling="chatbot.styling"
            :chatbot-id="chatbot.chatbotID"
            :disabled="!canEdit"
          />

          <template #view-sessions>
            <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
              <CChatbotInbox
                :chatbot-i-ds="[chatbot.chatbotID]"
                :status-filter="['handoff_requested', 'handoff_active', 'active', 'closed']"
                :show-filter="true"
                :refresh-rate="5"
                :translations="inboxTranslations"
              />
            </div>
          </template>
        </CEditorSections>
      </CViewContainer>

      <CEditorAside
        v-model:open="previewOpen"
        :docked="previewDocked"
        :label="$t('chatbot.editor.preview.title')"
        class="flex shrink-0 flex-col w-[390px]"
      >
        <Preview :chatbot="chatbot" />
      </CEditorAside>
    </div>

    <CNotice v-if="!canEdit" tone="attention">
      {{ $t('general.editor.readOnly') }}
    </CNotice>
  </div>
</template>

<script setup>
import {
  CChatbotInbox,
  components,
  makeChatbotInboxTranslations,
  useHistoryBack,
  useDraftGuard,
  useAgentScreen,
} from '@planetcrust/human-vue'
import { system } from '@planetcrust/human-js'
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useChatbotStore } from '@planetcrust/human-vue'
import { resourceKind } from '@planetcrust/human-vue'
import TopbarTile from '@/components/TopbarTile.vue'
import { editorTile, itemTopbarTile } from '@/utils/itemNav'

import General from './Editor/General.vue'
import Styling from './Editor/Styling.vue'
import Scenarios from './Editor/Scenarios.vue'
import Preview from './Editor/Preview.vue'
import { listAll } from '@/utils/listAll'

const {
  CEditorAside,
  CEditorSections,
  CEditorToolbar,
  CLoadingState,
  CNotice,
  CPill,
  CViewContainer,
} = components

const route = useRoute()

// The chatbot's tile in its header: its own icon and colour, else the kind's.
const headerTile = computed(() =>
  editorTile({ icon: chatbot.value?.icon, color: chatbot.value?.color, kind: 'system:chatbot' }),
)

// The chatbot's tile before its name in the topbar, as its drawer row draws it.
const topbarTile = computed(() =>
  itemTopbarTile({
    icon: chatbot.value?.icon,
    color: chatbot.value?.color,
  }),
)
const router = useRouter()
const goBack = useHistoryBack()
const { t } = useI18n()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const chatbotStore = useChatbotStore()

// The open rail view; null shows the config sections
const activeView = ref(null)
const views = computed(() =>
  isCreate.value
    ? []
    : [
        {
          id: 'sessions',
          title: t('chatbot.editor.tabs.sessions'),
          description: t('chatbot.editor.tabs.sessionsDescription'),
          icon: resourceKind('system:chatbot-session').icon,
          flush: true,
        },
      ],
)

// Inbox strings come from the chatbot admin's own locale tree; the lib
// component itself has no opinion on i18n.
const inboxTranslations = computed(() => makeChatbotInboxTranslations(t, 'chatbot.inbox.'))

const loading = ref(false)
const saving = ref(false)
const chatbot = ref(null)

// What the Assistant sees of the chatbot being edited.
useAgentScreen(() => {
  const c = chatbot.value
  if (!c) return null
  return {
    kind: 'chatbot',
    chatbotID: c.chatbotID && c.chatbotID !== '0' ? c.chatbotID : undefined,
    handle: c.handle || undefined,
    name: c.name || undefined,
    enabled: c.enabled,
  }
})
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: chatbot,
  busy: () => saving.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)
const agents = ref([])

const isCreate = computed(() => !route.params.chatbotID)

// Permission to write at all, kept apart from canSave: that one asks whether
// the draft is valid, this one whether the backend would take it from you.
const canEdit = computed(() => isCreate.value || !!chatbot.value?.canUpdateChatbot)

const canSave = computed(() => {
  if (!chatbot.value) return false
  if (saving.value) return false
  if (!chatbot.value.name?.trim() && !chatbot.value.handle?.trim()) return false
  const ids = (chatbot.value.scenarios || []).map(s => s.id)
  if (ids.some(id => !id)) return false
  if (new Set(ids).size !== ids.length) return false
  return true
})

// The chatbot's project, whose labels the picker offers next to the global ones.
const projectID = ref(null)

function applyChatbot(res) {
  chatbot.value = new system.Chatbot(res)
  projectID.value = res?.projectID && res.projectID !== '0' ? res.projectID : null
  capture()
}

async function loadChatbot() {
  const chatbotID = route.params.chatbotID
  if (!chatbotID) {
    applyChatbot({})
    return
  }

  loading.value = true
  try {
    const res = await $SystemAPI.chatbotRead({ chatbotID })
    applyChatbot(res)
  } catch {
    $toast.toastDanger(t('notification.chatbot.loadFailed'))
    router.push({ name: 'chatbot' })
  } finally {
    loading.value = false
  }
}

async function loadAgents() {
  try {
    const res = await listAll($SystemAPI, 'agentList', { limit: 500, sort: 'name ASC' })
    agents.value = res?.set || []
  } catch (e) {
    if (e?.message !== 'canceled') {
      console.error('Failed to load agents:', e)
    }
  }
}

async function handleSubmit() {
  if (!canSave.value) return
  saving.value = true
  try {
    const payload = JSON.parse(JSON.stringify(chatbot.value))
    if (payload.styling) {
      delete payload.styling.logoURL
      if (payload.styling.logoAttachmentID === '') delete payload.styling.logoAttachmentID
      if (payload.styling.launcher) {
        delete payload.styling.launcher.iconURL
        if (payload.styling.launcher.iconAttachmentID === '')
          delete payload.styling.launcher.iconAttachmentID
      }
    }
    if (isCreate.value) {
      const created = await $SystemAPI.chatbotCreate(payload)
      chatbotStore.updateInList(created)
      $toast.toastSuccess(t('notification.chatbot.created'))
      markSaved()
      router.push({ name: 'chatbot.edit', params: { chatbotID: created.chatbotID } })
    } else {
      const updated = await $SystemAPI.chatbotUpdate({
        chatbotID: route.params.chatbotID,
        ...payload,
      })
      applyChatbot(updated)
      chatbotStore.updateInList(updated)
      $toast.toastSuccess(t('notification.chatbot.saved'))
      savedAt.value = new Date()
    }
  } catch (err) {
    console.error(err)
    $toast.toastErrorHandler(t('notification.chatbot.saveFailed'))(err)
  } finally {
    saving.value = false
  }
}

async function handleRegenerateKey() {
  if (!route.params.chatbotID) return
  try {
    const updated = await $SystemAPI.chatbotRegenerateWidgetKey({
      chatbotID: route.params.chatbotID,
    })
    applyChatbot(updated)
    $toast.toastSuccess(t('chatbot.editor.widgetKey.regenerated'))
  } catch (err) {
    $toast.toastErrorHandler(t('chatbot.editor.widgetKey.regenerateFailed'))(err)
  }
}

async function handleDelete() {
  try {
    await $SystemAPI.chatbotDelete({ chatbotID: route.params.chatbotID })
    chatbotStore.removeFromList(route.params.chatbotID)
    $toast.toastSuccess(t('notification.chatbot.deleted'))
    capture()
    router.push({ name: 'chatbot' })
  } catch (err) {
    console.error(err)
    $toast.toastErrorHandler(t('notification.chatbot.deleteFailed'))(err)
  }
}

watch(
  () => route.params.chatbotID,
  () => {
    loadChatbot()
  },
  { immediate: true },
)

// The preview is docked from Tailwind's md width and a drawer below it.
const dockQuery =
  typeof window !== 'undefined' && window.matchMedia
    ? window.matchMedia('(min-width: 768px)')
    : null
const previewDocked = ref(dockQuery ? dockQuery.matches : true)
const previewOpen = ref(false)
const onDockChange = e => {
  previewDocked.value = e.matches
}

onMounted(() => {
  loadAgents()
  dockQuery?.addEventListener('change', onDockChange)
})

onBeforeUnmount(() => dockQuery?.removeEventListener('change', onDockChange))
</script>
