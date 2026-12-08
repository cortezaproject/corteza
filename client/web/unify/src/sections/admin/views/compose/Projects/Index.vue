<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('compose.settings.projects.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CEditorSections class="flex-1 min-h-0 w-full p-4 md:p-6">
      <template #toolbar>
        <CPageHeader
          resource="console:projects"
          :title="$t('compose.settings.projects.title')"
          :description="$t('compose.settings.projects.description')"
          data-test-id="projects-header"
        >
          <template #actions>
            <CSavedAt :at="savedAt" :dirty="isDirty()" />
            <Button
              size="small"
              :label="$t('general.label.save')"
              icon="pi pi-check"
              :loading="saving"
              data-test-id="projects-save"
              @click="handleSave"
              :disabled="!isDirty()"
            />
          </template>
        </CPageHeader>
      </template>

      <CEditorSection
        id="governance"
        icon="pi pi-shield"
        :title="$t('compose.settings.editor.group.governance')"
        :description="$t('compose.settings.editor.group.governanceDescription')"
        data-test-id="compose-settings-governance"
      >
        <CInputToggleCard
          v-model="governedOnly"
          :label="$t('compose.settings.editor.governance.governed-only.label')"
          :description="$t('compose.settings.editor.governance.governed-only.description')"
          :hint="$t('compose.settings.editor.governance.governed-only.hint')"
          data-test-id="compose-settings-governed-only"
        />
      </CEditorSection>

      <EncryptionSections
        :declared="declared"
        :report="report"
        @update="(key, value) => (declared[key] = value)"
      />

      <CEditorSection
        id="import"
        icon="pi pi-download"
        :title="$t('compose.settings.projects.import.title')"
        :description="$t('compose.settings.projects.import.description')"
        data-test-id="projects-import"
      >
        <template #actions>
          <Button
            :label="$t('general.label.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            data-test-id="projects-import-add"
            @click="hosts.push({ host: '', http: false })"
          />
        </template>
        <CFormList
          v-model="hosts"
          :empty-message="$t('compose.settings.projects.import.empty')"
          :columns="[
            { label: $t('compose.settings.projects.import.host'), width: '1fr' },
            {
              label: $t('compose.settings.projects.import.http'),
              tooltip: $t('compose.settings.projects.import.httpDescription'),
              width: '7rem',
              headerClass: 'text-center',
            },
          ]"
        >
          <template #row="{ item, index }">
            <InputText
              v-model="item.host"
              size="small"
              class="w-full"
              :placeholder="$t('compose.settings.projects.import.placeholder')"
              :aria-label="$t('compose.settings.projects.import.host')"
              :data-test-id="`projects-import-host-${index}`"
            />
            <div class="flex items-center justify-center">
              <CCheckbox
                v-model="item.http"
                :aria-label="$t('compose.settings.projects.import.http')"
                :data-test-id="`projects-import-http-${index}`"
              />
            </div>
          </template>
        </CFormList>
      </CEditorSection>
    </CEditorSections>
  </div>
</template>

<script setup>
import { inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useDraftGuard } from '@planetcrust/human-vue'
import { DECLARED } from '@/sections/project/config/encryption'
import EncryptionSections from './EncryptionSections.vue'
import { hostRows, storedHosts } from './hosts'

// Admin › Projects: the governed-only rule, the encryption every project's
// Setup › Encryption shows, and the hosts a project may be imported from.
// One Save writes the three.
const { CEditorSection, CEditorSections, CLoadingState, CPageHeader, CSavedAt } = components

// When this page last saved, for its header.
const savedAt = ref(null)
// Whether the page holds a change Save has not stored yet.
const { capture, isDirty } = useDraftGuard({
  draft: () => declared,
  busy: () => saving.value,
  extra: () => [governedOnly.value, hosts.value],
})
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const GOVERNED_ONLY = 'compose.namespace.governed-only'
const FETCH_HOSTS = 'promotion.fetch-hosts'

// A declared row's setting, by its row key (cipherSuites → encryption.cipher-suites)
const encryptionKey = key => `encryption.${key.replace(/[A-Z]/g, c => `-${c.toLowerCase()}`)}`

const loading = ref(false)
const saving = ref(false)
const governedOnly = ref(false)
const declared = reactive(Object.fromEntries(DECLARED.map(k => [k, ''])))
const hosts = ref([])
const report = ref(null)

const unwrap = raw => (raw && typeof raw === 'object' && '@value' in raw ? raw['@value'] : raw)

async function loadSettings() {
  loading.value = true
  try {
    const [governance, encryption, promotion] = await Promise.all([
      $SystemAPI.settingsList({ prefix: GOVERNED_ONLY }),
      $SystemAPI.settingsList({ prefix: 'encryption.' }),
      $SystemAPI.settingsList({ prefix: 'promotion.' }),
    ])
    const valueOf = (list, name) => unwrap((list || []).find(s => s.name === name)?.value)
    governedOnly.value = !!valueOf(governance, GOVERNED_ONLY)
    for (const k of DECLARED) declared[k] = valueOf(encryption, encryptionKey(k)) || ''
    hosts.value = hostRows(valueOf(promotion, FETCH_HOSTS))
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.fetch.error'))(e)
  } finally {
    loading.value = false
  }
  // The server's report only fills the read-only rows; without it they read as not known.
  try {
    report.value = await $SystemAPI.settingsEncryption()
  } catch {
    report.value = null
  }
}

async function handleSave() {
  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({
      values: [
        { name: GOVERNED_ONLY, value: governedOnly.value },
        ...DECLARED.map(k => ({ name: encryptionKey(k), value: declared[k] })),
        { name: FETCH_HOSTS, value: storedHosts(hosts.value) },
      ],
    })
    hosts.value = hostRows(storedHosts(hosts.value))
    $toast.toastSuccess(t('notification.settings.update.success'))
    capture()
    savedAt.value = new Date()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
