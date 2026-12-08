<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('automation.sessions.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else-if="session" class="flex flex-col h-full">
    <CViewContainer scroll width="sections">
      <CEditorSections>
        <template #toolbar>
          <CEditorToolbar
            :title="workflowName || $t('automation.sessions.editor.title')"
            :description="$t('automation.sessions.editor.title')"
            resource="automation:workflow"
            :back-to="{ name: 'automation.sessions' }"
            data-test-id="session-header"
          >
            <template #status>
              <CPill :tone="statusTone(session.status)">{{ session.status }}</CPill>
            </template>
            <Button
              v-if="session.workflowID"
              as="router-link"
              :to="{
                name: 'automation.workflows.edit',
                params: { workflowID: session.workflowID },
              }"
              target="_blank"
              rel="noopener"
              class="c-new-tab"
              :label="$t('automation.sessions.editor.info.openWorkflow')"
              icon="pi pi-arrow-right"
              severity="secondary"
              size="small"
              outlined
            />
            <Button
              v-if="isActive"
              :label="$t('automation.sessions.editor.info.cancel')"
              icon="pi pi-times"
              severity="danger"
              size="small"
              outlined
              :loading="canceling"
              @click="handleCancel"
            />
          </CEditorToolbar>
        </template>
        <CEditorSection
          id="info"
          icon="pi pi-info-circle"
          :title="$t('automation.sessions.editor.info.title')"
          :description="$t('automation.sessions.editor.info.description')"
        >
          <CFormSection :columns="2">
            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.editor.info.id') }}
              </span>
              <span class="font-mono text-sm">{{ session.sessionID }}</span>
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.editor.info.workflowID') }}
              </span>
              <span class="font-mono text-sm">{{ session.workflowID }}</span>
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.editor.info.createdAt') }}
              </span>
              <span>{{ locFullDateTime(session.createdAt) }}</span>
            </div>

            <div v-if="session.completedAt" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.editor.info.completedAt') }}
              </span>
              <span>{{ locFullDateTime(session.completedAt) }}</span>
            </div>

            <div v-if="session.createdBy" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.editor.info.createdByUserName') }}
              </span>
              <CUserAvatar :userID="session.createdBy" :name="createdByName" with-name />
            </div>

            <div v-if="session.eventType" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.editor.info.eventType') }}
              </span>
              <span class="font-mono text-sm">{{ session.eventType }}</span>
            </div>

            <div v-if="session.resourceType" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.sessions.editor.info.resourceType') }}
              </span>
              <span class="font-mono text-sm">{{ plainKeys(session.resourceType) }}</span>
            </div>
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          v-if="session.error"
          id="error"
          icon="pi pi-exclamation-triangle"
          :title="$t('automation.sessions.editor.info.error')"
          :description="$t('automation.sessions.editor.info.errorDescription')"
        >
          <pre
            class="text-sm text-red-500 whitespace-pre-wrap break-all font-mono bg-highlight rounded p-3"
            >{{ session.error }}</pre
          >
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, filters, plainKeys } from '@planetcrust/human-vue'

const { locFullDateTime } = filters
const {
  CUserAvatar,
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CLoadingState,
  CPill,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $AutomationAPI = inject('$AutomationAPI')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const canceling = ref(false)
const session = ref(null)
const user = ref(null)
// The run's workflow by name, for the header; its ID until that is known.
const workflowName = ref('')

const createdByName = computed(() => {
  if (!user.value) return session.value?.createdBy
  const { name, username, email, userID } = user.value
  return name || username || email || `<@${userID}>`
})

const isActive = computed(() => session.value && !session.value.completedAt)

function statusTone(status) {
  switch (status) {
    case 'completed':
      return 'positive'
    case 'failed':
      return 'negative'
    case 'canceled':
      return 'neutral'
    case 'started':
    case 'pending':
      return 'info'
    default:
      return 'neutral'
  }
}

async function loadSession() {
  loading.value = true
  try {
    session.value = await $AutomationAPI.sessionRead({ sessionID: route.params.sessionID })
    if (session.value.workflowID) {
      $AutomationAPI
        .workflowRead({ workflowID: session.value.workflowID })
        .then(w => (workflowName.value = w?.meta?.name || w?.handle || ''))
        .catch(() => {})
    }
    if (session.value.createdBy) {
      try {
        user.value = await $SystemAPI.userRead({ userID: session.value.createdBy })
      } catch {
        // non-fatal, fall back to raw ID
      }
    }
  } catch (e) {
    $toast.toastErrorHandler(t('notification.session.fetch.error'))(e)
    router.push({ name: 'automation.sessions' })
  } finally {
    loading.value = false
  }
}

async function handleCancel() {
  canceling.value = true
  try {
    await $AutomationAPI.sessionCancel({ sessionID: session.value.sessionID })
    $toast.toastSuccess(t('notification.session.cancel.success'))
    await loadSession()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.session.cancel.error'))(e)
  } finally {
    canceling.value = false
  }
}

onMounted(() => {
  loadSession()
})
</script>
