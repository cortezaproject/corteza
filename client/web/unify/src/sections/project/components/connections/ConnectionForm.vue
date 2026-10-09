<template>
  <div class="flex flex-col gap-4 max-w-3xl" data-test-id="cs-form">
    <div class="flex items-center gap-2">
      <Button
        v-if="backable"
        :label="$t(`${BASE}.allConnections`)"
        icon="pi pi-arrow-left"
        severity="secondary"
        variant="text"
        size="small"
        class="-ml-3"
        data-test-id="cs-form-back"
        @click="$emit('back')"
      />
    </div>

    <h3 v-if="!editing" class="text-base font-semibold text-color">
      {{ $t(`${BASE}.newTitle`) }}
    </h3>

    <CFormGroup :label="$t(`${BASE}.name`)" input-id="cs-name" required>
      <InputText
        id="cs-name"
        v-model="name"
        :disabled="!canEdit"
        class="w-full"
        data-test-id="cs-name"
      />
    </CFormGroup>

    <CFormGroup v-if="methods.length > 1" :label="$t(`${BASE}.signInWith`)">
      <div class="flex flex-col gap-2" data-test-id="cs-methods">
        <label
          v-for="m in methods"
          :key="m.method"
          class="flex items-start gap-3 rounded-lg border p-3"
          :class="[
            method === m.method ? 'border-primary bg-highlight' : 'border-surface',
            methodUsable(m) && canEdit ? 'cursor-pointer' : 'opacity-60',
          ]"
          :data-test-id="`cs-method-${m.method}`"
        >
          <RadioButton
            v-model="method"
            :value="m.method"
            :disabled="!methodUsable(m) || !canEdit"
            class="mt-0.5"
          />
          <span class="flex flex-col gap-0.5 min-w-0">
            <span class="text-sm font-medium text-color">{{ methodLabel(m) }}</span>
            <span class="text-xs text-muted-color whitespace-normal break-words">
              {{ methodUsable(m) ? methodHint(m) : $t(`${BASE}.signInUnavailable`, { provider }) }}
            </span>
          </span>
        </label>
      </div>
    </CFormGroup>

    <template v-if="!oauth">
      <CFormGroup
        v-for="p in params"
        :key="p.name"
        :label="p.label || p.name"
        :description="p.description || ''"
        :required="p.required"
        :input-id="`cs-param-${p.name}`"
      >
        <Select
          v-if="fieldKind(p) === 'select'"
          v-model="values[p.name]"
          :input-id="`cs-param-${p.name}`"
          :options="p.options"
          :placeholder="p.default || ''"
          :disabled="!canEdit"
          show-clear
          class="w-full"
        />
        <Password
          v-else-if="fieldKind(p) === 'password'"
          v-model="values[p.name]"
          :input-id="`cs-param-${p.name}`"
          :disabled="!canEdit"
          toggle-mask
          :feedback="false"
          input-class="w-full"
          class="w-full"
        />
        <Textarea
          v-else-if="fieldKind(p) === 'textarea'"
          :id="`cs-param-${p.name}`"
          v-model="values[p.name]"
          :disabled="!canEdit"
          rows="4"
          auto-resize
          class="w-full"
        />
        <InputNumber
          v-else-if="fieldKind(p) === 'number'"
          v-model="values[p.name]"
          :input-id="`cs-param-${p.name}`"
          :disabled="!canEdit"
          class="w-full"
        />
        <InputText
          v-else
          :id="`cs-param-${p.name}`"
          v-model="values[p.name]"
          :disabled="!canEdit"
          class="w-full"
        />
      </CFormGroup>
    </template>

    <p
      v-else
      class="text-sm text-muted-color whitespace-normal break-words"
      data-test-id="cs-oauth-help"
    >
      {{
        signedIn(cc)
          ? $t(`${BASE}.signedInHelp`, { provider })
          : $t(`${BASE}.signInHelp`, { provider })
      }}
    </p>

    <p
      v-if="problems.length"
      class="flex items-start gap-2 text-sm text-amber-700 dark:text-amber-400 whitespace-normal break-words"
      data-test-id="cs-problems"
    >
      <i class="pi pi-exclamation-triangle mt-0.5" />
      <span>{{ problems.join(' · ') }}</span>
    </p>

    <div class="flex flex-wrap items-center gap-2">
      <Button
        v-if="canEdit && oauth"
        :label="
          signedIn(cc)
            ? $t(`${BASE}.signInAgain`, { provider })
            : $t(`${BASE}.signIn`, { provider })
        "
        icon="pi pi-sign-in"
        :loading="busy === 'connect'"
        :disabled="!!busy || !name.trim()"
        data-test-id="cs-sign-in"
        @click="connect"
      />
      <Button
        v-else-if="canEdit"
        :label="$t(`${BASE}.saveAndConnect`)"
        icon="pi pi-check"
        :loading="busy === 'save'"
        :disabled="!!busy || !name.trim()"
        data-test-id="cs-save"
        @click="save"
      />
      <Button
        v-if="editing"
        :label="$t(`${BASE}.check`)"
        icon="pi pi-verified"
        severity="secondary"
        variant="outlined"
        :loading="busy === 'check'"
        :disabled="!!busy"
        data-test-id="cs-check"
        @click="check"
      />
      <Button
        v-if="editing && canEdit"
        :label="$t(`${BASE}.delete`)"
        icon="pi pi-trash"
        severity="danger"
        variant="text"
        class="ml-auto"
        :disabled="!!busy"
        data-test-id="cs-delete"
        @click="confirmRemove"
      />
    </div>
  </div>
</template>

<script setup>
import { useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  authMethods,
  checkProblems,
  connectorParams,
  defaultAuthMethod,
  fieldKind,
  initialParams,
  isOAuthMethod,
  paramsToSave,
  signedIn,
} from '../../config/connectionSetup'

// One of this project's connections of a connector, new or saved, edited in
// place: its name, how it signs in, and the parameters that way needs. Signing
// in with the provider saves it, opens the provider's sign-in and enables it
// once a check passes; any other way saves, checks and enables it in one go. A
// saved one can be checked again or deleted. `ready` tells the host a
// connection now works, `changed` that something about it was saved.
const props = defineProps({
  connection: { type: Object, required: true },
  cc: { type: Object, default: null },
  projectID: { type: String, required: true },
  provider: { type: String, required: true },
  oauthReady: { type: Boolean, default: true },
  suggestedName: { type: String, default: '' },
  canEdit: { type: Boolean, default: false },
  backable: { type: Boolean, default: true },
})

const emit = defineEmits(['back', 'ready', 'changed', 'deleted'])

const BASE = 'project.console.connections.setup'

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const $SystemAPI = inject('$SystemAPI')
const $Auth = inject('$Auth', null)
const $toast = inject('$toast', null)

const editing = computed(() => !!props.cc?.configurationID)
const methods = computed(() => authMethods(props.connection))
const params = computed(() => connectorParams(props.connection))

const name = ref('')
const method = ref('')
const values = reactive({})
const busy = ref('')
const problems = ref([])

const reset = () => {
  name.value = props.cc?.name || props.suggestedName
  method.value = defaultAuthMethod(props.connection, props.cc, { oauthReady: props.oauthReady })
  Object.keys(values).forEach(k => delete values[k])
  Object.assign(values, initialParams(props.connection, props.cc?.config?.params || []))
  problems.value = []
}

// The connection this form just saved. The host moves the form onto it, which
// is the same connection, so the form keeps what it shows.
const justSaved = ref('')

watch(
  () => [props.cc?.configurationID, props.connection?.connectionID],
  ([id]) => {
    if (id && id === justSaved.value) return
    reset()
  },
  { immediate: true },
)

const oauth = computed(() => isOAuthMethod(method.value))

const methodUsable = m => !isOAuthMethod(m.method) || props.oauthReady

const methodLabel = m =>
  isOAuthMethod(m.method)
    ? t(`${BASE}.methods.oauth`, { provider: props.provider })
    : t(`${BASE}.methods.serviceAccount`)

const methodHint = m =>
  isOAuthMethod(m.method) ? t(`${BASE}.methods.oauthHint`) : t(`${BASE}.methods.serviceAccountHint`)

const problemText = ([part, message]) =>
  `${t(`${BASE}.problems.${part}`)}${message ? `: ${message}` : ''}`

const failed = (key, err) => {
  const detail = err?.response?.data?.error?.message || err?.message || ''
  $toast?.toastDanger(detail ? `${t(key)}: ${detail}` : t(key))
}

// Saves the connection and returns it.
const persist = async config => {
  const body = {
    connectionID: props.connection.connectionID,
    name: name.value.trim(),
    config: { ...(props.cc?.config || {}), ...config },
    labels: props.cc?.labels || {},
    projectID: props.projectID,
  }
  if (editing.value) {
    return $SystemAPI.connectionUpdateConfiguration({
      ...body,
      configuredConnectionID: props.cc.configurationID,
    })
  }
  return $SystemAPI.connectionConfigure(body)
}

// Checks the connection and enables it when the check passes; true when it
// works. A check that cannot run is a problem like any it finds.
const checkAndEnable = async (configurationID, { alreadyActive = false } = {}) => {
  let result
  try {
    result = await $SystemAPI.configuredConnectionCheck({ connectionID: configurationID })
  } catch (err) {
    problems.value = [
      `${t(`${BASE}.checkFailed`)}: ${err?.response?.data?.error?.message || err?.message || ''}`,
    ]
    return false
  }
  problems.value = checkProblems(result).map(problemText)
  if (problems.value.length) return false
  if (!alreadyActive) await $SystemAPI.configuredConnectionEnable({ connectionID: configurationID })
  return true
}

const finish = async (saved, ok) => {
  justSaved.value = saved?.configurationID || ''
  emit('changed', saved)
  if (ok) {
    $toast?.toastSuccess(t(`${BASE}.connected`, { name: saved?.name || name.value }))
    emit('ready', saved)
  }
}

const save = async () => {
  busy.value = 'save'
  try {
    const saved = await persist({
      authMethod: method.value,
      params: paramsToSave(props.connection, values),
    })
    const ok = await checkAndEnable(saved.configurationID, {
      alreadyActive: saved.status === 'active',
    })
    await finish(saved, ok)
  } catch (err) {
    failed(`${BASE}.saveFailed`, err)
  } finally {
    busy.value = ''
  }
}

// The provider's sign-in, in a popup. The sign-in page is on another origin,
// so the connection is polled until the sign-in lands on it.
const signInPopup = (configurationID, since) => {
  const authBase = ($Auth?.authURL || `${window.location.origin}/auth`).replace(/\/$/, '')
  const popup = window.open(
    `${authBase}/oauth2/connection/authorize?configuredConnectionID=${configurationID}`,
    'oauth2-connect',
    'width=520,height=680',
  )
  if (!popup) {
    $toast?.toastWarning(t(`${BASE}.popupBlocked`))
    return Promise.resolve(null)
  }

  const landed = async () => {
    try {
      const cc = await $SystemAPI.configuredConnectionRead({ connectionID: configurationID })
      return signedIn(cc) && cc.updatedAt !== since ? cc : null
    } catch {
      return null
    }
  }

  return new Promise(resolve => {
    let done = false
    const end = cc => {
      if (done) return
      done = true
      clearInterval(timer)
      clearTimeout(timeout)
      try {
        popup.close()
      } catch {
        // Already closed.
      }
      resolve(cc)
    }
    const timer = setInterval(async () => {
      const cc = await landed()
      if (cc) return end(cc)
      if (popup.closed) end(await landed())
    }, 1500)
    const timeout = setTimeout(() => end(null), 5 * 60 * 1000)
  })
}

const connect = async () => {
  busy.value = 'connect'
  try {
    const saved = await persist({ authMethod: method.value, params: [] })
    justSaved.value = saved?.configurationID || ''
    emit('changed', saved)

    const signed = await signInPopup(saved.configurationID, saved.updatedAt || '')
    if (!signed) {
      $toast?.toastWarning(t(`${BASE}.signInCancelled`, { provider: props.provider }))
      return
    }
    const ok = await checkAndEnable(signed.configurationID, {
      alreadyActive: signed.status === 'active',
    })
    await finish(signed, ok)
  } catch (err) {
    failed(`${BASE}.saveFailed`, err)
  } finally {
    busy.value = ''
  }
}

const check = async () => {
  busy.value = 'check'
  try {
    const result = await $SystemAPI.configuredConnectionCheck({
      connectionID: props.cc.configurationID,
    })
    problems.value = checkProblems(result).map(problemText)
    if (!problems.value.length) $toast?.toastSuccess(t(`${BASE}.checkPassed`))
  } catch (err) {
    failed(`${BASE}.checkFailed`, err)
  } finally {
    busy.value = ''
  }
}

const confirmRemove = () =>
  confirmDelete({
    header: props.cc.name,
    message: t(`${BASE}.deleteConfirm`),
    onConfirm: async () => {
      busy.value = 'delete'
      try {
        await $SystemAPI.configuredConnectionDelete({ connectionID: props.cc.configurationID })
        emit('deleted', props.cc)
      } catch (err) {
        failed(`${BASE}.deleteFailed`, err)
      } finally {
        busy.value = ''
      }
    },
  })
</script>
