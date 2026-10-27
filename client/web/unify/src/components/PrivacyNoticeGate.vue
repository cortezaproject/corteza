<template>
  <slot v-if="open" />

  <CLoadingState v-else-if="checking" fill size="sm" />

  <div
    v-else
    class="h-full w-full overflow-auto flex justify-center px-4 py-8"
    data-test-id="privacy-gate"
  >
    <section
      class="w-full max-w-2xl self-start bg-surface border border-surface rounded-xl p-6 flex flex-col gap-4"
    >
      <template v-if="declined">
        <div class="flex items-center gap-3">
          <i class="pi pi-lock text-xl text-muted-color" />
          <h1 class="text-xl font-semibold text-color" data-test-id="privacy-gate-declined">
            {{ $t('privacyNotice.gate.declinedTitle') }}
          </h1>
        </div>
        <p class="text-sm text-color leading-relaxed">
          {{ $t('privacyNotice.gate.declinedBody') }}
        </p>
        <div class="flex justify-end">
          <Button
            :label="$t('privacyNotice.gate.readAgain')"
            icon="pi pi-file"
            data-test-id="privacy-gate-read-again"
            @click="declined = false"
          />
        </div>
      </template>

      <template v-else>
        <div class="flex items-start gap-3">
          <i class="pi pi-shield text-xl text-primary mt-1" />
          <div class="min-w-0">
            <h1
              class="text-xl font-semibold text-color whitespace-normal break-words"
              data-test-id="privacy-gate-title"
            >
              {{ notice.title }}
            </h1>
            <div class="text-xs text-muted-color" data-test-id="privacy-gate-version">
              {{ versionLabel }}
            </div>
          </div>
        </div>

        <p class="text-sm text-muted-color">{{ $t('privacyNotice.gate.lead') }}</p>

        <Message
          v-if="changed"
          severity="warn"
          :closable="false"
          data-test-id="privacy-gate-changed"
        >
          {{ $t('privacyNotice.gate.changed') }}
        </Message>

        <MarkdownText
          :source="notice.body"
          class="max-h-96 overflow-auto rounded-lg bg-emphasis p-4 text-sm text-color leading-relaxed"
          data-test-id="privacy-gate-body"
        />

        <Message
          v-if="impersonating"
          severity="info"
          size="small"
          :closable="false"
          data-test-id="privacy-gate-impersonating"
        >
          {{ $t('privacyNotice.gate.impersonating') }}
        </Message>

        <div class="flex items-center justify-end gap-2">
          <Button
            :label="$t('privacyNotice.gate.decline')"
            severity="secondary"
            variant="text"
            data-test-id="privacy-gate-decline"
            @click="declined = true"
          />
          <Button
            :label="$t('privacyNotice.gate.accept')"
            icon="pi pi-check"
            :loading="accepting"
            data-test-id="privacy-gate-accept"
            @click="accept"
          />
        </div>
      </template>
    </section>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import MarkdownText from './MarkdownText.vue'

const { CLoadingState } = components

// Holds back a project's application until the signed-in end-user has
// accepted the project's current privacy notice version. Anyone who holds
// none of the project's end-user roles, and every application outside a
// project, passes straight through.
const props = defineProps({
  // The project version the application belongs to; empty or '0' for none.
  projectID: { type: String, default: '' },
})

const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const $Auth = inject('$Auth', null)

const checking = ref(true)
const gate = ref(null)
const declined = ref(false)
const accepting = ref(false)
const changed = ref(false)

// Consent is the end-user's own: a session acting as them gets through the
// gate, for that tab only, without accepting anything on their behalf.
const impersonating = computed(() => !!$Auth?.impersonation)
const passKey = versionID => `privacyNotice.impersonationPass.${props.projectID}.${versionID}`

function passed(versionID) {
  try {
    return !!versionID && window.sessionStorage.getItem(passKey(versionID)) !== null
  } catch {
    return false
  }
}

function letThrough(versionID) {
  try {
    window.sessionStorage.setItem(passKey(versionID), '1')
  } catch {
    // the pass then lasts until this gate is left
  }
  gate.value = { ...gate.value, required: false }
}
const inProject = computed(() => !!props.projectID && props.projectID !== '0')
const open = computed(() => !inProject.value || (!checking.value && !gate.value?.required))
const notice = computed(() => gate.value?.notice || {})

const versionLabel = computed(() =>
  t('privacyNotice.gate.version', {
    number: notice.value.number,
    date: notice.value.publishedAt
      ? new Date(notice.value.publishedAt).toLocaleDateString(locale.value, {
          day: 'numeric',
          month: 'short',
          year: 'numeric',
        })
      : '',
  }),
)

async function check() {
  if (!inProject.value) {
    checking.value = false
    return
  }
  checking.value = true
  try {
    gate.value = await $SystemAPI.projectPrivacyNoticeSelf({ projectID: props.projectID })
    const versionID = gate.value?.notice?.projectPrivacyNoticeVersionID
    if (gate.value?.required && impersonating.value && passed(versionID)) {
      gate.value = { ...gate.value, required: false }
    }
  } catch (err) {
    // The application stays usable when the check itself fails.
    console.error('privacy notice check failed', err)
    gate.value = null
  } finally {
    checking.value = false
  }
}

async function accept() {
  const shown = notice.value.projectPrivacyNoticeVersionID
  if (impersonating.value) {
    letThrough(shown)
    return
  }

  accepting.value = true
  try {
    await $SystemAPI.projectAcceptPrivacyNotice({
      projectID: props.projectID,
      versionID: shown,
    })
    gate.value = { ...gate.value, required: false }
  } catch (err) {
    await check()
    if (gate.value?.notice?.projectPrivacyNoticeVersionID !== shown) {
      changed.value = true
    } else {
      $toast?.toastErrorHandler(t('privacyNotice.gate.acceptFailed'))(err)
    }
  } finally {
    accepting.value = false
  }
}

watch(
  () => props.projectID,
  () => {
    declined.value = false
    changed.value = false
    check()
  },
  { immediate: true },
)
</script>
