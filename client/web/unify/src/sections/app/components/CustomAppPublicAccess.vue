<template>
  <div class="flex flex-col gap-4" data-test-id="custom-app-public">
    <CInputToggleCard
      v-model="draft.enabled"
      :label="$t('app.publicAccess.enabled')"
      :description="$t('app.publicAccess.enabledDescription')"
      :disabled="busy"
      data-test-id="custom-app-public-enabled"
    />

    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <CFormGroup
        :label="$t('app.publicAccess.runAs')"
        :description="$t('app.publicAccess.runAsDescription')"
        required
      >
        <CInputUser
          v-model="draft.runAs"
          :placeholder="$t('app.publicAccess.runAsPlaceholder')"
          :disabled="busy"
          data-test-id="custom-app-public-run-as"
        />
      </CFormGroup>

      <CFormGroup
        :label="$t('app.publicAccess.limits')"
        :description="$t('app.publicAccess.limitsDescription')"
      >
        <div class="flex flex-wrap items-center gap-2">
          <InputNumber
            v-model="draft.callsPerMinute"
            :min="1"
            :max="600"
            :disabled="busy"
            :aria-label="$t('app.publicAccess.callsPerMinute')"
            input-class="w-20"
            data-test-id="custom-app-public-calls"
          />
          <span class="text-sm text-muted-color">{{ $t('app.publicAccess.callsPerMinute') }}</span>
          <InputNumber
            v-model="draft.writesPerMinute"
            :min="1"
            :max="draft.callsPerMinute || 600"
            :disabled="busy"
            :aria-label="$t('app.publicAccess.writesPerMinute')"
            input-class="w-20"
            data-test-id="custom-app-public-writes"
          />
          <span class="text-sm text-muted-color">{{ $t('app.publicAccess.writesPerMinute') }}</span>
        </div>
      </CFormGroup>
    </div>

    <CFormGroup
      v-if="link"
      :label="$t('app.publicAccess.link')"
      :description="$t('app.publicAccess.linkDescription')"
    >
      <div class="flex flex-wrap items-center gap-2">
        <span
          class="text-sm font-mono break-all whitespace-normal min-w-0 flex-1"
          data-test-id="custom-app-public-link"
        >
          {{ link }}
        </span>
        <Button
          :label="$t('app.publicAccess.copy')"
          icon="pi pi-copy"
          severity="secondary"
          size="small"
          @click="copyLink"
        />
        <Button
          :label="$t('app.publicAccess.open')"
          icon="pi pi-external-link"
          severity="secondary"
          size="small"
          :disabled="!stored.enabled"
          @click="openLink"
        />
        <Button
          :label="$t('app.publicAccess.regenerate')"
          icon="pi pi-refresh"
          severity="secondary"
          size="small"
          :disabled="busy"
          data-test-id="custom-app-public-regenerate"
          @click="regenerate"
        />
      </div>
    </CFormGroup>

    <div class="flex justify-end">
      <Button
        :label="$t('app.publicAccess.save')"
        :disabled="!dirty || busy"
        :loading="busy"
        size="small"
        data-test-id="custom-app-public-save"
        @click="save()"
      />
    </div>

    <CFormGroup
      :label="$t('app.publicAccess.checklist')"
      :description="$t('app.publicAccess.checklistDescription')"
    >
      <Message v-if="!draft.runAs" severity="info" :closable="false">
        {{ $t('app.publicAccess.checklistNeedsRunAs') }}
      </Message>
      <Message v-else-if="!modules.length" severity="info" :closable="false">
        {{ $t('app.publicAccess.checklistEmpty') }}
      </Message>
      <ul
        v-else
        class="flex flex-col gap-3 m-0 p-0 list-none"
        data-test-id="custom-app-public-checklist"
      >
        <li
          v-for="m in modules"
          :key="m.handle"
          class="flex flex-col gap-2 rounded border border-surface p-3"
          :data-test-id="`custom-app-public-module-${m.handle}`"
        >
          <div class="flex flex-wrap items-center gap-2">
            <CTypeChip>{{ $t('app.publicAccess.module') }}</CTypeChip>
            <span class="font-semibold break-words min-w-0">{{ m.name || m.handle }}</span>
            <CPill
              v-for="op in operations(m)"
              :key="op.name"
              :tone="op.allowed ? 'green' : op.needed ? 'red' : 'neutral'"
              :icon="op.allowed ? 'pi pi-check' : 'pi pi-times'"
              :data-test-id="`custom-app-public-op-${m.handle}-${op.name}`"
              :data-allowed="op.allowed"
            >
              {{ $t(`app.publicAccess.op.${op.name}`) }}
            </CPill>
          </div>
          <Message
            v-for="(gap, i) in gapsOf(m, t)"
            :key="i"
            severity="warn"
            :closable="false"
            data-test-id="custom-app-public-gap"
          >
            {{ gap }}
          </Message>
        </li>
      </ul>
    </CFormGroup>
  </div>
</template>

<script setup>
// Who may open a custom app by its public link, as whom, how often, and what
// that user may do with each module the stored page declares — checked as
// them, so a gap shows here before a visitor meets it. See app.intent.md,
// Public.
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { components } from '@planetcrust/human-vue'
import { gaps as gapsOf, operations } from '../publicAccess'

const { CInputToggleCard, CInputUser, CPill, CTypeChip } = components

const props = defineProps({
  application: { type: Object, required: true },
})

const { t } = useI18n()
const confirm = useConfirm()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const DEFAULTS = { enabled: false, runAs: '', callsPerMinute: 30, writesPerMinute: 10 }

// What the server holds, and what the form holds; the form starts as a copy.
const stored = reactive({ ...DEFAULTS, key: '' })
const draft = reactive({ ...DEFAULTS })
const modules = ref([])
const busy = ref(false)

const applicationID = computed(() => String(props.application.applicationID || ''))

const settingsOf = s => ({
  enabled: !!s.enabled,
  runAs: s.runAs && s.runAs !== '0' ? String(s.runAs) : '',
  callsPerMinute: s.callsPerMinute || DEFAULTS.callsPerMinute,
  writesPerMinute: s.writesPerMinute || DEFAULTS.writesPerMinute,
})

const dirty = computed(() =>
  Object.keys(DEFAULTS).some(k => String(draft[k] ?? '') !== String(stored[k] ?? '')),
)

const link = computed(() => (stored.key ? `${window.location.origin}/p/${stored.key}` : ''))

function take(response) {
  Object.assign(stored, settingsOf(response), { key: response.key || '' })
  Object.assign(draft, settingsOf(response))
}

async function load() {
  if (!applicationID.value) return
  try {
    take(await $SystemAPI.applicationPublicRead({ applicationID: applicationID.value }))
  } catch (e) {
    $toast?.toastErrorHandler(t('app.publicAccess.loadError'))(e)
  }
  await check()
}

async function check() {
  if (!applicationID.value || !draft.runAs) {
    modules.value = []
    return
  }
  try {
    modules.value =
      (await $SystemAPI.applicationPublicCheck({
        applicationID: applicationID.value,
        runAs: draft.runAs,
      })) || []
  } catch (e) {
    modules.value = []
    $toast?.toastErrorHandler(t('app.publicAccess.checkError'))(e)
  }
}

async function save({ regenerate = false } = {}) {
  busy.value = true
  try {
    take(
      await $SystemAPI.applicationPublicSet({
        applicationID: applicationID.value,
        enabled: draft.enabled,
        runAs: draft.runAs || '0',
        callsPerMinute: draft.callsPerMinute,
        writesPerMinute: draft.writesPerMinute,
        regenerate,
      }),
    )
    $toast?.toastSuccess(t('app.publicAccess.saved'))
  } catch (e) {
    $toast?.toastErrorHandler(t('app.publicAccess.saveError'))(e)
  } finally {
    busy.value = false
  }
}

function regenerate(event) {
  confirm.require({
    target: event.currentTarget,
    header: t('app.publicAccess.regenerate'),
    message: t('app.publicAccess.regenerateConfirm'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: { label: t('app.publicAccess.regenerate'), severity: 'danger', size: 'small' },
    accept: () => save({ regenerate: true }),
  })
}

function copyLink() {
  navigator.clipboard
    ?.writeText(link.value)
    .then(() => $toast?.toastSuccess(t('app.publicAccess.copied')))
    .catch(() => {})
}

function openLink() {
  window.open(link.value, '_blank', 'noopener')
}

// What the user being picked may do, as soon as they are picked; and again
// when the stored page, and with it what it declares, changes.
watch(() => draft.runAs, check)
watch(() => props.application.sourceMeta?.hash, check)
watch(applicationID, load)

onMounted(load)
</script>
