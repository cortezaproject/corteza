<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.assistant.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <CViewContainer v-else-if="loadFailed !== null" width="sections">
    <CErrorState
      :message="$t('system.assistant.editor.loadFailed')"
      :detail="loadFailed"
      retry
      data-testid="admin-assistant-load-failed"
      @retry="loadSettings"
    />
  </CViewContainer>

  <div v-else-if="held" class="flex flex-col h-full" data-testid="admin-assistant">
    <CEditorSections class="flex-1 min-h-0 w-full p-4 md:p-6">
      <template #toolbar>
        <CPageHeader
          resource="system:ai-conversation"
          :title="$t('system.assistant.editor.title')"
          :description="$t('system.assistant.editor.description')"
          data-test-id="assistant-header"
        >
          <template #actions>
            <CSavedAt :at="savedAt" :dirty="dirty" />
            <Button
              size="small"
              :label="$t('general.label.save')"
              icon="pi pi-check"
              :loading="saving"
              :disabled="!canManage || !dirty"
              data-testid="admin-assistant-save"
              @click="handleSave"
            />
          </template>
        </CPageHeader>
      </template>

      <CEditorSection
        id="assistant"
        resource="corteza::system:ai-conversation"
        :title="$t('system.assistant.editor.assistant.title')"
        :description="$t('system.assistant.editor.assistant.description')"
      >
        <div class="flex flex-col gap-3">
          <CInputToggleCard
            v-model="draft.enabled"
            :label="$t('system.assistant.editor.assistant.enabled.label')"
            :description="$t('system.assistant.editor.assistant.enabled.description')"
            data-testid="admin-assistant-enabled"
          />
          <p class="m-0 text-sm text-muted-color" data-testid="admin-assistant-access">
            {{ $t('system.assistant.editor.assistant.access') }}
            <CNewTabLink
              v-if="assistantApp"
              :to="{
                name: 'system.applications.edit',
                params: { applicationID: assistantApp.applicationID },
              }"
              class="text-primary"
              data-testid="admin-assistant-access-link"
            >
              {{ $t('system.assistant.editor.assistant.accessLink') }}
            </CNewTabLink>
          </p>
        </div>
      </CEditorSection>

      <CEditorSection
        v-for="place in PLACES"
        :id="place.key"
        :key="place.key"
        :icon="place.icon"
        :title="$t(`system.assistant.editor.${place.key}.title`)"
        :description="$t(`system.assistant.editor.${place.key}.description`)"
      >
        <div :data-testid="`admin-assistant-${place.key}`">
          <CFormSection :columns="2">
            <CFormGroup
              :label="$t('system.assistant.editor.agent.label')"
              :description="$t(`system.assistant.editor.agent.${place.key}Description`)"
              :input-id="`admin-assistant-${place.key}-agent`"
            >
              <CInputSelect
                :model-value="draft[place.key].agentID || SHIPPED"
                :input-id="`admin-assistant-${place.key}-agent`"
                :options="agentOptions(place)"
                option-label="label"
                option-value="value"
                :disabled="!draft.enabled"
                :data-testid="`admin-assistant-${place.key}-agent`"
                @update:model-value="v => (draft[place.key].agentID = v === SHIPPED ? '' : v)"
              />
            </CFormGroup>
            <CInputToggleCard
              v-if="place.pick"
              :model-value="!draft[place.key].pickDisabled"
              :label="$t(`system.assistant.editor.${place.key}.pick.label`)"
              :description="$t(`system.assistant.editor.${place.key}.pick.description`)"
              :disabled="!draft.enabled"
              :data-testid="`admin-assistant-${place.key}-pick`"
              @update:model-value="v => (draft[place.key].pickDisabled = !v)"
            />
          </CFormSection>
        </div>
      </CEditorSection>
    </CEditorSections>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, offeredIn, useRBACStore } from '@planetcrust/human-vue'
import { ASSISTANT_APP_URL } from '@/sections/assistant/access'

// The assistant for the whole instance: whether it is on, and for Home's Ask
// and for the Assistant with its drawer, the agent each starts with and
// whether people pick another. Where and to whom an agent is offered is the
// agent's own (its Deployment).
const {
  CEditorSection,
  CEditorSections,
  CErrorState,
  CInputSelect,
  CLoadingState,
  CNewTabLink,
  CPageHeader,
  CSavedAt,
  CViewContainer,
} = components

// When this page last saved, for its header.
const savedAt = ref(null)
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const rbac = useRBACStore()

const DISABLED = 'assistant.disabled'

// Each place: its key in the form and the strings, the setting it is stored
// as, the place an agent's offer names, and whether people may pick another
// agent there.
const PLACES = [
  { key: 'home', setting: 'assistant.home', place: 'home', icon: 'pi pi-home', pick: false },
  {
    key: 'chat',
    setting: 'assistant.chat',
    place: 'assistant',
    icon: 'pi pi-comments',
    pick: true,
  },
]

// The select holds SHIPPED for the shipped assistant: an empty value shows as
// nothing picked.
const SHIPPED = 'shipped'

const loading = ref(false)
const saving = ref(false)
// Why the settings could not be read; null while nothing failed.
const loadFailed = ref(null)

// The settings as read.
const held = ref(null)

const draft = reactive({
  enabled: true,
  home: { agentID: '', pickDisabled: false },
  chat: { agentID: '', pickDisabled: false },
})

const agents = ref([])
const assistantApp = ref(null)

const canManage = computed(() => rbac.can('system/', 'settings.manage'))

// A place's own settings as stored: only what is set.
function placeOf(source) {
  const out = {}
  if (source?.agentID) out.agentID = String(source.agentID)
  if (source?.pickDisabled) out.pickDisabled = true
  return out
}

function formOf(source) {
  return {
    disabled: !source.enabled,
    home: placeOf(source.home),
    chat: placeOf(source.chat),
  }
}

function fromHeld(h) {
  return {
    enabled: !h.disabled,
    home: { agentID: h.home.agentID || '', pickDisabled: !!h.home.pickDisabled },
    chat: { agentID: h.chat.agentID || '', pickDisabled: !!h.chat.pickDisabled },
  }
}

const changes = computed(() => {
  if (!held.value) return {}
  const now = formOf(draft)
  const was = formOf(fromHeld(held.value))
  const out = {}
  if (now.disabled !== was.disabled) out.disabled = true
  for (const { key } of PLACES) {
    if (JSON.stringify(now[key]) !== JSON.stringify(was[key])) out[key] = true
  }
  return out
})
const dirty = computed(() => Object.keys(changes.value).length > 0)

// The agents a place may start with: the instance's active agents offered to
// someone and offered there. The one the setting holds stays listed when it
// is not among them.
function agentOptions(place) {
  const out = [{ value: SHIPPED, label: t('system.assistant.editor.agent.shipped') }]
  for (const a of agents.value) {
    if (!offeredIn(a, place.place)) continue
    out.push({ value: String(a.agentID), label: a.meta?.short || a.handle || String(a.agentID) })
  }
  const current = draft[place.key].agentID
  if (current && !out.some(o => o.value === current)) {
    out.push({ value: current, label: t('system.assistant.editor.agent.other') })
  }
  return out
}

const offeredToAnyone = a => {
  const o = a.meta?.offer || {}
  return !!o.everyone || !!o.roles?.length || !!o.users?.length
}

async function loadSettings() {
  loading.value = true
  loadFailed.value = null
  try {
    const [result, agentSet, appSet] = await Promise.all([
      $SystemAPI.settingsList(),
      $SystemAPI.agentList({ limit: 0 }).catch(() => ({ set: [] })),
      $SystemAPI.applicationList({ limit: 0 }).catch(() => ({ set: [] })),
    ])
    const setting = name => (result || []).find(s => s.name === name)?.value
    const asObject = v => (v && typeof v === 'object' ? v : {})
    held.value = {
      disabled: setting(DISABLED) === true,
      home: placeOf(asObject(setting('assistant.home'))),
      chat: placeOf(asObject(setting('assistant.chat'))),
    }
    Object.assign(draft, fromHeld(held.value))
    agents.value = (agentSet?.set || [])
      .filter(a => a.status === 'active' && !a.deletedAt && !Number(a.projectID || 0))
      .filter(a => a.meta?.system !== 'human_assistant' && offeredToAnyone(a))
      .sort((a, b) =>
        String(a.meta?.short || a.handle).localeCompare(String(b.meta?.short || b.handle)),
      )
    const bare = url => String(url || '').replace(/^\/+|\/+$/g, '')
    assistantApp.value =
      (appSet?.set || []).find(app => bare(app?.unify?.url) === bare(ASSISTANT_APP_URL)) || null
  } catch (e) {
    held.value = null
    loadFailed.value = String(e?.message || '')
  } finally {
    loading.value = false
  }
}

// Writes the settings that changed; a place is stored whole.
async function handleSave() {
  const now = formOf(draft)
  const values = []
  if (changes.value.disabled) values.push({ name: DISABLED, value: now.disabled })
  for (const { key, setting } of PLACES) {
    if (changes.value[key]) values.push({ name: setting, value: now[key] })
  }
  if (!values.length) return

  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({ values })
    held.value = { disabled: now.disabled, home: now.home, chat: now.chat }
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
