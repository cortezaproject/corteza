<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="isCreate">{{ $t('chatbot.editor.titleCreate') }}</span>
    <span v-else class="font-semibold">
      {{ chatbot?.name || chatbot?.handle || $t('chatbot.editor.titleEdit') }}
    </span>
  </Teleport>

  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <div v-else-if="chatbot" class="flex flex-col h-full overflow-hidden">
    <div class="flex-1 flex flex-row min-h-0 overflow-hidden">
      <CViewContainer width="sections" class="flex-1 flex flex-col gap-4">
        <Card
          :pt="{
            body: { class: 'p-0 h-full flex flex-col' },
            content: { class: 'p-0 h-full flex flex-col min-h-0' },
          }"
          class="flex-1 min-h-0 overflow-hidden"
        >
          <template #content>
            <Tabs v-model:value="activeTab" class="flex flex-col h-full min-h-0">
              <div class="flex items-center shrink-0 rounded-t-lg">
                <TabList class="flex-1 min-w-0 rounded-t-lg">
                  <Tab value="config">{{ $t('chatbot.editor.tabs.config') }}</Tab>
                  <Tab v-if="!isCreate" value="sessions">
                    {{ $t('chatbot.editor.tabs.sessions') }}
                  </Tab>
                </TabList>
                <div
                  v-if="!isCreate && chatbot.canGrant"
                  class="shrink-0 px-2 border-b border-surface self-stretch flex items-center"
                >
                  <CPermissionsButton
                    v-tooltip.bottom="$t('general.label.permissions')"
                    :resource="`corteza::system:chatbot/${route.params.chatbotID}`"
                    :title="chatbot?.name || chatbot?.handle || route.params.chatbotID"
                    :target="chatbot?.name || chatbot?.handle || route.params.chatbotID"
                  />
                </div>
              </div>
              <TabPanels class="flex-1 min-h-0 p-0">
                <TabPanel value="config" class="h-full p-4 flex flex-col gap-4 overflow-auto">
                  <CEditorSections>
                    <General
                      :chatbot="chatbot"
                      :is-create="isCreate"
                      :disabled="!canEdit"
                      @regenerate-key="handleRegenerateKey"
                    />
                    <Scenarios
                      :scenarios="chatbot.scenarios"
                      :agents="agents"
                      :handoff="chatbot.handoff"
                      :disabled="!canEdit"
                    />
                    <Styling
                      :styling="chatbot.styling"
                      :chatbot-id="chatbot.chatbotID"
                      :disabled="!canEdit"
                    />
                  </CEditorSections>
                </TabPanel>
                <TabPanel value="sessions" class="h-full overflow-hidden p-0 flex flex-col">
                  <CChatbotInbox
                    :chatbot-i-ds="[chatbot.chatbotID]"
                    :status-filter="['handoff_requested', 'handoff_active', 'active', 'closed']"
                    :show-filter="true"
                    :refresh-rate="5"
                    :translations="inboxTranslations"
                  />
                </TabPanel>
              </TabPanels>
            </Tabs>
          </template>
        </Card>
      </CViewContainer>

      <div class="hidden md:flex shrink-0 flex-col w-[390px]">
        <Preview :chatbot="chatbot" />
      </div>
    </div>

    <Message v-if="!canEdit" severity="warn" :closable="false">
      {{ $t('general.editor.readOnly') }}
    </Message>

    <CEditorActions :back-to="true" @back="goBack({ name: 'chatbot' })">
      <CInputDelete
        v-if="!isCreate && chatbot.canDeleteChatbot"
        :label="$t('general.label.delete')"
        :message="$t('chatbot.list.delete')"
        :header="chatbot?.name || chatbot?.handle || $t('general.label.delete')"
        @confirm="handleDelete"
      />
      <Button
        v-if="canEdit"
        type="button"
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        :disabled="!canSave"
        @click="handleSubmit"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import {
  CChatbotInbox,
  components,
  makeChatbotInboxTranslations,
  useHistoryBack,
  useDraftGuard,
} from '@planetcrust/human-vue'
import { system } from '@planetcrust/human-js'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useChatbotStore } from '@planetcrust/human-vue'

import General from './Editor/General.vue'
import Styling from './Editor/Styling.vue'
import Scenarios from './Editor/Scenarios.vue'
import Preview from './Editor/Preview.vue'

const { CEditorSections, CInputDelete, CViewContainer } = components

const route = useRoute()
const router = useRouter()
const goBack = useHistoryBack()
const { t } = useI18n()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const chatbotStore = useChatbotStore()

const activeTab = ref('config')

// Inbox strings come from the chatbot admin's own locale tree; the lib
// component itself has no opinion on i18n.
const inboxTranslations = computed(() => makeChatbotInboxTranslations(t, 'chatbot.inbox.'))

const loading = ref(false)
const saving = ref(false)
const chatbot = ref(null)
const { capture, markSaved } = useDraftGuard({
  draft: chatbot,
  busy: () => saving.value,
})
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

function applyChatbot(res) {
  chatbot.value = new system.Chatbot(res)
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
    const res = await $SystemAPI.agentList({ limit: 500, sort: 'name ASC' })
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

onMounted(() => {
  loadAgents()
})
</script>
