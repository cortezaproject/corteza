<template>
  <section
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
    data-test-id="pn-panel"
  >
    <div class="flex items-start gap-3">
      <i class="pi pi-shield text-lg mt-0.5" :class="GREEN" />
      <div class="flex-1 min-w-0">
        <div class="text-base font-semibold text-color">{{ $t(`${BASE}.heading`) }}</div>
        <p class="text-xs text-muted-color mt-0.5">{{ $t(`${BASE}.lead`) }}</p>
      </div>
    </div>

    <p
      v-if="!notice.current && !notice.draft"
      class="text-sm text-muted-color"
      data-test-id="pn-none"
    >
      {{ $t(`${BASE}.none`) }}
    </p>

    <div
      v-if="notice.current"
      class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-surface px-3 py-2"
      data-test-id="pn-current"
    >
      <CPill tone="positive" icon="pi pi-check-circle" data-test-id="pn-current-version">
        {{ $t(`${BASE}.currentPill`, { number: notice.current.number }) }}
      </CPill>
      <span
        class="text-sm font-semibold text-color whitespace-normal break-words"
        data-test-id="pn-current-title"
      >
        {{ notice.current.title }}
      </span>
      <span
        class="text-xs text-muted-color whitespace-normal break-words"
        data-test-id="pn-current-meta"
      >
        {{ publishedLabel(notice.current) }}
      </span>
      <span class="text-xs text-muted-color" data-test-id="pn-current-accepted">
        {{ acceptedLabel }}
      </span>
      <Button
        :label="$t(`${BASE}.read`)"
        icon="pi pi-eye"
        severity="secondary"
        text
        size="small"
        class="ml-auto"
        data-test-id="pn-read"
        @click="openNotice(String(notice.current.id))"
      />
    </div>

    <div
      v-if="notice.draft"
      class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-dashed border-surface px-3 py-2"
      data-test-id="pn-draft"
    >
      <CPill tone="attention" icon="pi pi-pencil" data-test-id="pn-draft-version">
        {{ $t(`${BASE}.draftPill`, { number: notice.draft.number }) }}
      </CPill>
      <span class="text-sm font-semibold text-color whitespace-normal break-words">
        {{ notice.draft.title }}
      </span>
      <span class="text-xs text-muted-color whitespace-normal break-words">
        {{ $t(`${BASE}.draftMeta`, { date: formatDay(notice.draft.editedAt, locale) }) }}
      </span>
      <Button
        v-if="canManage"
        :label="$t(`${BASE}.publish`)"
        icon="pi pi-send"
        size="small"
        class="ml-auto"
        :loading="publishing"
        data-test-id="pn-publish"
        @click="confirmPublish"
      />
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Button
        v-if="canManage"
        :label="$t(`${BASE}.${editLabel}`)"
        icon="pi pi-pencil"
        size="small"
        :severity="notice.current || notice.draft ? 'secondary' : undefined"
        data-test-id="pn-edit"
        @click="openNotice('edit')"
      />
      <Button
        v-if="notice.versions.length"
        :label="$t(`${BASE}.history`, { count: notice.versions.length })"
        icon="pi pi-history"
        severity="secondary"
        text
        size="small"
        data-test-id="pn-history"
        @click="openNotice('history')"
      />
    </div>
  </section>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { useConfirm } from 'primevue/useconfirm'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useConsoleStore } from '../../stores/console'
import { formatDay } from '../../utils/time'

// Build › End-users › Privacy notice: the notice the project's end-users
// accept before they use its application. The current version and the draft
// of the next one with its Publish; reading a version, editing the draft and
// the history of versions open in the pane (`notice` in the query). Shared by
// every version of the project.
const props = defineProps({
  project: { type: Object, required: true },
  // The end-users, each with where they stand with the notice.
  people: { type: Array, default: () => [] },
  canManage: { type: Boolean, default: false },
})

const BASE = 'project.console.endUsers.notice'
const GREEN = hue('green').text

const { CPill } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const confirm = useConfirm()
const store = useConsoleStore()

const notice = computed(() => store.privacyNoticeFor(props.project))

const editLabel = computed(() => {
  if (notice.value.draft) return 'editDraft'
  return notice.value.current ? 'edit' : 'write'
})

const nameOf = id => store.userById(id)?.name || id

const publishedLabel = v =>
  v.publishedBy
    ? t(`${BASE}.publishedBy`, {
        date: formatDay(v.publishedAt, locale.value),
        name: nameOf(v.publishedBy),
      })
    : t(`${BASE}.published`, { date: formatDay(v.publishedAt, locale.value) })

const acceptedLabel = computed(() => {
  const n = props.people.length
  const ok = props.people.filter(p => p.privacy?.state === 'accepted').length
  return t(`${BASE}.acceptedOf`, { ok, n }, n)
})

const route = useRoute()
const router = useRouter()

// Opens a notice view in the pane: `edit`, `history`, or a version's id.
const openNotice = item => router.push({ query: { ...route.query, notice: item } })

const publishing = ref(false)

const publish = async () => {
  publishing.value = true
  try {
    await store.publishPrivacyNotice(props.project)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.publishFailed`))(err)
  } finally {
    publishing.value = false
  }
}

const confirmPublish = () =>
  confirm.require({
    header: t(`${BASE}.publishHeader`, { number: notice.value.draft.number }),
    message: t(`${BASE}.publishConfirm`, { number: notice.value.draft.number }),
    icon: 'pi pi-send',
    rejectProps: {
      label: t(`${BASE}.cancel`),
      severity: 'secondary',
      variant: 'text',
      size: 'small',
    },
    acceptProps: {
      label: t(`${BASE}.publish`),
      size: 'small',
      'data-test-id': 'pn-publish-confirm',
    },
    accept: publish,
  })
</script>
