<template>
  <CDialog
    :visible="visible"
    :title="title"
    size="md"
    :closable="!installing"
    data-test-id="package-install-dialog"
    @update:visible="$emit('update:visible', $event)"
  >
    <!-- Step 0: the package file -->
    <div v-if="step === 0" class="flex flex-col gap-4" data-test-id="package-install-upload">
      <p class="text-description">{{ t(`${P}.lead`) }}</p>
      <CFileDropZone
        accept=".zip,.json"
        :uploading="checking"
        :error="fileError"
        :drop-label="t(`${P}.drop`)"
        data-test-id="package-install-file"
        @select="onFiles"
      />
    </div>

    <!-- Step 1: what it holds, where it goes, what it needs -->
    <div v-else class="flex flex-col gap-5" data-test-id="package-install-review">
      <div v-if="counted.length" class="flex flex-col gap-2">
        <span class="text-caption">{{ t(`${P}.contents`) }}</span>
        <div class="flex flex-wrap gap-2" data-test-id="package-install-counts">
          <CTypeChip
            v-for="c in counted"
            :key="c.kind"
            :resource="KIND_RESOURCE[c.kind] || ''"
            :label="c.label"
            :data-test-id="`package-install-count-${c.kind}`"
          />
        </div>
      </div>

      <CFormGroup
        input-id="package-install-target"
        :label="t(`${P}.target`)"
        :description="t(`${P}.targetHint`)"
      >
        <CInputSelect
          v-model="target"
          input-id="package-install-target"
          :options="targetOptions"
          option-label="label"
          option-value="value"
          data-test-id="package-install-target"
        />
      </CFormGroup>

      <CFormGroup v-if="target === OWN" input-id="package-install-name" :label="t(`${P}.name`)">
        <InputText id="package-install-name" v-model="name" data-test-id="package-install-name" />
      </CFormGroup>

      <CFormGroup
        v-for="p in unresolvedProviders"
        :key="p.ref"
        :input-id="`package-install-provider-${p.ref}`"
        :label="t(`${P}.provider`, { name: p.name || p.handle })"
        required
      >
        <CInputSelect
          v-model="providerChoice[p.ref]"
          :input-id="`package-install-provider-${p.ref}`"
          :options="providerOptions"
          option-label="label"
          option-value="value"
          :placeholder="t(`${P}.providerPlaceholder`)"
          :data-test-id="`package-install-provider-${p.ref}`"
        />
        <CFieldMessage tone="attention">
          {{ t(`${P}.providerHint`, { handle: p.handle }) }}
        </CFieldMessage>
      </CFormGroup>

      <div v-if="needRows.length || authClients.length" class="flex flex-col gap-2">
        <span class="text-caption">{{ t(`${P}.needs`) }}</span>
        <ul class="flex flex-col" data-test-id="package-install-needs">
          <li
            v-for="row in needRows"
            :key="row.key"
            class="flex items-start justify-between gap-3 border-t border-surface py-2"
            :data-test-id="row.testId"
          >
            <span class="flex flex-col gap-1 min-w-0">
              <span class="text-body whitespace-normal break-words">{{ row.text }}</span>
              <span v-if="row.note" class="text-caption whitespace-normal break-words">
                {{ row.note }}
              </span>
            </span>
            <CPill :tone="row.tone" class="shrink-0">{{ row.pill }}</CPill>
          </li>
          <li
            v-for="(note, i) in authClients"
            :key="`auth-${i}`"
            class="text-caption whitespace-normal break-words border-t border-surface py-2"
            data-test-id="package-install-auth-client"
          >
            {{ note }}
          </li>
        </ul>
      </div>

      <CNotice v-if="installError" tone="negative" data-test-id="package-install-error">
        {{ installError }}
      </CNotice>
    </div>

    <template v-if="step === 1" #footer>
      <Button
        :label="t(`${P}.back`)"
        icon="pi pi-arrow-left"
        severity="secondary"
        text
        size="small"
        :disabled="installing"
        data-test-id="package-install-back"
        @click="back"
      />
      <Button
        :label="t(`${P}.submit`)"
        icon="pi pi-upload"
        size="small"
        :disabled="!canInstall"
        :loading="installing"
        data-test-id="package-install-submit"
        @click="install"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { projectName } from '../../config/projects'

const { CDialog, CFieldMessage, CFileDropZone, CInputSelect, CNotice, CPill, CTypeChip } =
  components

// Installs a project package file, a bundle (.zip) with the files the package
// reads or a package document (.json): the file is checked against this instance,
// then reviewed — what it holds, whether it becomes a project of its own or
// the next draft of an existing one, the LLM providers to stand in for the
// ones this instance lacks, and what has to be done before or after. Nothing
// is written until Install. `projects` are the projects it may become the next
// version of.
const props = defineProps({
  visible: { type: Boolean, default: false },
  projects: { type: Array, default: () => [] },
})

const emit = defineEmits(['update:visible', 'installed'])

const P = 'project.console.packages.install'
const PACKAGE_FORMAT = 'human-project-package'

// The resource kind each package kind is drawn with; a kind with none has no glyph.
const KIND_RESOURCE = {
  modules: 'compose:module',
  pages: 'compose:page',
  pageLayouts: 'compose:page-layout',
  charts: 'compose:chart',
  connections: 'system:connection',
  workflows: 'automation:workflow',
  triggers: 'automation:trigger',
  automations: 'automation:ng-automation',
  knowledgeBases: 'system:knowledge-base',
  agents: 'system:agent',
  chatbots: 'system:chatbot',
  riskFrameworks: 'system:project-risk-framework',
  aiSystems: 'system:project-ai-system',
  aiSystemEntries: 'system:project-ai-system',
  riskScenarios: 'system:project-fria-scenario',
  runtimeEnforcements: 'system:project-runtime-enforcement',
  monitoringRules: 'system:project-monitoring-rule',
  policies: 'system:project-policy',
  sensitiveData: 'system:project-sensitive-data',
  dpias: 'system:project-dpia',
  externalForms: 'system:project-external-form',
  pwas: 'system:project-pwa',
  cdns: 'system:project-cdn',
  knowledgeRegister: 'system:project-knowledge-register',
  applications: 'system:application',
  roles: 'system:role',
  labels: 'system:label-definition',
}

const $SystemAPI = inject('$SystemAPI')
const { t, te } = useI18n()

const step = ref(0)
const pkg = ref(null)
// The chosen file when it is a bundle; the server reads the package out of it.
const bundle = ref(null)
const check = ref(null)
const checking = ref(false)
const fileError = ref('')
// The install target: OWN for a project of its own, else the ID of the project
// the package becomes the next version of.
const OWN = 'own'
const target = ref(OWN)
const name = ref('')
const providers = ref([])
const providerChoice = ref({})
const installing = ref(false)
const installError = ref('')

const reset = () => {
  step.value = 0
  pkg.value = null
  bundle.value = null
  check.value = null
  checking.value = false
  fileError.value = ''
  target.value = OWN
  name.value = ''
  providerChoice.value = {}
  installing.value = false
  installError.value = ''
}

watch(
  () => props.visible,
  open => open && reset(),
)

const title = computed(() =>
  step.value === 1 && check.value
    ? t(`${P}.titleNamed`, { name: check.value.name || '' })
    : t(`${P}.title`),
)

const errorText = err => err?.message || String(err || '')

const readText = file =>
  typeof file.text === 'function'
    ? file.text()
    : new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(reader.result)
        reader.onerror = () => reject(reader.error)
        reader.readAsText(file)
      })

const parsePackage = text => {
  try {
    const parsed = JSON.parse(text)
    return parsed?.format === PACKAGE_FORMAT ? parsed : null
  } catch {
    return null
  }
}

const isBundle = file => /\.zip$/i.test(file?.name || '') || /zip/.test(file?.type || '')

// Sends a bundle as an upload with the choices made for it; the server reads
// the package and its files out of it.
const uploadBundle = async (endpoint, file, fields) => {
  const data = new FormData()
  data.append('upload', file)
  for (const [key, value] of Object.entries(fields)) {
    if (value === undefined || value === null || value === '') continue
    data.append(key, typeof value === 'object' ? JSON.stringify(value) : String(value))
  }
  const token = $SystemAPI.accessTokenFn ? $SystemAPI.accessTokenFn() : ''
  const rsp = await fetch($SystemAPI.baseURL + $SystemAPI[endpoint](), {
    method: 'POST',
    body: data,
    headers: { Accept: 'application/json', Authorization: `Bearer ${token}` },
  })
  const out = await rsp.json().catch(() => ({}))
  if (!rsp.ok || out.error) throw new Error(out.error?.message || rsp.statusText)
  return out.response
}

// This instance's active LLM providers that agents may run on.
const loadProviders = async () => {
  const { set = [] } = await $SystemAPI
    .llmProviderList({ status: 'active' })
    .catch(() => ({ set: [] }))
  providers.value = set.filter(p => !p.deletedAt && p.status === 'active' && !p.isGuard)
}

const onFiles = async files => {
  const file = files?.[0]
  if (!file || checking.value) return
  fileError.value = ''
  checking.value = true
  try {
    const zipped = isBundle(file)
    const parsed = zipped ? null : parsePackage(await readText(file))
    if (!zipped && !parsed) {
      fileError.value = t(`${P}.notPackage`)
      return
    }
    const result = zipped
      ? await uploadBundle('projectCheckPackageBundleEndpoint', file, {})
      : await $SystemAPI.projectCheckPackage({ pkg: parsed })
    pkg.value = parsed
    bundle.value = zipped ? file : null
    check.value = result
    name.value = result?.name || parsed?.name || ''
    providerChoice.value = {}
    installError.value = ''
    if ((result?.requires?.llmProviders || []).some(unresolved)) await loadProviders()
    step.value = 1
  } catch (err) {
    fileError.value = errorText(err)
  } finally {
    checking.value = false
  }
}

const back = () => {
  step.value = 0
  pkg.value = null
  bundle.value = null
  check.value = null
  fileError.value = ''
  installError.value = ''
}

const unresolved = r => !r?.resolvedID || String(r.resolvedID) === '0'
const requires = computed(() => check.value?.requires || {})

const kindLabel = (kind, count) =>
  te(`project.console.packages.kinds.${kind}`)
    ? t(`project.console.packages.kinds.${kind}`, { count }, count)
    : kind

const counted = computed(() =>
  Object.entries(check.value?.counts || {})
    .filter(([, n]) => Number(n) > 0)
    .map(([kind, n]) => ({ kind, label: kindLabel(kind, Number(n)) })),
)

const targetOptions = computed(() => [
  { value: OWN, label: t(`${P}.targetOwn`) },
  ...props.projects.map(p => ({
    value: String(p.projectID),
    label: t(`${P}.targetNext`, { name: projectName(p, t) }),
  })),
])

const unresolvedProviders = computed(() => (requires.value.llmProviders || []).filter(unresolved))

const providerOptions = computed(() =>
  providers.value.map(p => ({
    value: String(p.llmProviderID),
    label: p.name || p.handle || String(p.llmProviderID),
  })),
)

const missingConnectors = computed(() => (requires.value.connectors || []).filter(unresolved))

const authClients = computed(() => requires.value.authClients || [])

// What needs doing before the install (a missing connector blocks it) and
// after it (credentials to set, people the installer stands in for).
const needRows = computed(() => [
  ...missingConnectors.value.map(c => ({
    key: `connector-${c.ref}`,
    testId: `package-install-connector-${c.ref}`,
    text: t(`${P}.connector`, { name: c.name || c.handle, handle: c.handle }),
    note: t(`${P}.connectorNote`),
    pill: t(`${P}.pills.neededFirst`),
    tone: 'attention',
  })),
  ...(requires.value.connections || []).map((c, i) => ({
    key: `connection-${i}`,
    testId: `package-install-connection-${i}`,
    text: t(`${P}.connection`, {
      name: c.name,
      credentials: (c.credentials || []).join(', '),
    }),
    pill: t(`${P}.pills.setAfter`),
    tone: 'info',
  })),
  ...(requires.value.users || []).map(u => ({
    key: `user-${u.ref}`,
    testId: `package-install-user-${u.ref}`,
    text: t(`${P}.user`, { who: u.email || u.handle || u.name }),
    pill: t(`${P}.pills.standIn`),
    tone: 'neutral',
  })),
])

const providersChosen = computed(() =>
  unresolvedProviders.value.every(p => !!providerChoice.value[p.ref]),
)

const canInstall = computed(
  () =>
    !!(pkg.value || bundle.value) &&
    !installing.value &&
    providersChosen.value &&
    !missingConnectors.value.length,
)

const install = async () => {
  if (!canInstall.value) return
  installing.value = true
  installError.value = ''
  const llmProviders = Object.fromEntries(
    unresolvedProviders.value.map(p => [p.ref, providerChoice.value[p.ref]]),
  )
  try {
    const choices = {
      projectID: target.value === OWN ? undefined : target.value,
      name: name.value.trim(),
      llmProviders,
    }
    const response = bundle.value
      ? await uploadBundle('projectInstallPackageBundleEndpoint', bundle.value, choices)
      : await $SystemAPI.projectInstallPackage({ pkg: pkg.value, ...choices })
    emit('installed', response?.project, [
      ...(response?.filesNotCarried || []).map(source => t(`${P}.sourceWithoutFile`, { source })),
      ...(response?.pageFilesNotCarried || []).map(what => t(`${P}.pageWithoutFile`, { what })),
    ])
    emit('update:visible', false)
  } catch (err) {
    installError.value = errorText(err)
  } finally {
    installing.value = false
  }
}
</script>
