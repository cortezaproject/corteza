<template>
  <section
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3"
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
      <CPill tone="green" icon="pi pi-check-circle" data-test-id="pn-current-version">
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
        @click="openVersion(notice.current)"
      />
    </div>

    <div
      v-if="notice.draft"
      class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-dashed border-surface px-3 py-2"
      data-test-id="pn-draft"
    >
      <CPill tone="amber" icon="pi pi-pencil" data-test-id="pn-draft-version">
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
        @click="editor.visible = true"
      />
      <Button
        v-if="notice.versions.length"
        :label="$t(`${BASE}.history`, { count: notice.versions.length })"
        icon="pi pi-history"
        severity="secondary"
        text
        size="small"
        data-test-id="pn-history"
        @click="history = true"
      />
    </div>

    <PrivacyNoticeEditor
      v-model:visible="editor.visible"
      :from="notice.draft || notice.current"
      :number="nextNumber"
      :saving="editor.saving"
      @submit="save"
    />

    <Dialog
      v-model:visible="reading.visible"
      modal
      :header="reading.version?.title"
      :style="{ width: '44rem' }"
      data-test-id="pn-read-dialog"
    >
      <div class="flex flex-col gap-3">
        <div class="text-xs text-muted-color">{{ versionMeta(reading.version) }}</div>
        <MarkdownText
          :source="reading.version?.body"
          class="rounded-lg bg-emphasis p-4 text-sm text-color leading-relaxed"
          data-test-id="pn-read-body"
        />
      </div>
    </Dialog>

    <Dialog
      v-model:visible="history"
      modal
      :header="$t(`${BASE}.historyTitle`)"
      :style="{ width: '36rem' }"
      data-test-id="pn-history-dialog"
    >
      <ul class="flex flex-col gap-2">
        <li
          v-for="v in notice.versions"
          :key="v.id"
          class="flex items-center gap-3 rounded-lg border border-surface px-3 py-2"
          :data-test-id="`pn-history-v${v.number}`"
        >
          <CPill
            :tone="v.publishedAt ? (v.id === notice.current?.id ? 'green' : 'gray') : 'amber'"
            variant="outline"
          >
            v{{ v.number }}
          </CPill>
          <div class="flex-1 min-w-0">
            <div class="text-sm font-medium text-color whitespace-normal break-words">
              {{ v.title }}
            </div>
            <div class="text-xs text-muted-color whitespace-normal break-words">
              {{ versionMeta(v) }}
            </div>
          </div>
          <Button
            :label="$t(`${BASE}.read`)"
            severity="secondary"
            text
            size="small"
            @click="openVersion(v)"
          />
        </li>
      </ul>
    </Dialog>
  </section>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { useConfirm } from 'primevue/useconfirm'
import { computed, inject, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConsoleStore } from '../../stores/console'
import { formatDay } from '../../utils/time'
import MarkdownText from '@/components/MarkdownText.vue'
import PrivacyNoticeEditor from './PrivacyNoticeEditor.vue'

// Build › End-users › Privacy notice: the notice the project's end-users
// accept before they use its application. The current version, the draft of
// the next one with its Publish, editing and the history of versions. Shared
// by every version of the project.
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

const nextNumber = computed(
  () => notice.value.draft?.number || (notice.value.versions[0]?.number || 0) + 1,
)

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

const versionMeta = v => {
  if (!v) return ''
  const label = v.publishedAt
    ? publishedLabel(v)
    : t(`${BASE}.draftMeta`, { date: formatDay(v.editedAt, locale.value) })
  return `${t(`${BASE}.versionN`, { number: v.number })} · ${label}`
}

const acceptedLabel = computed(() => {
  const n = props.people.length
  const ok = props.people.filter(p => p.privacy?.state === 'accepted').length
  return t(`${BASE}.acceptedOf`, { ok, n }, n)
})

const reading = reactive({ visible: false, version: null })
const openVersion = v => Object.assign(reading, { visible: true, version: v })

const history = ref(false)

const editor = reactive({ visible: false, saving: false })

const save = async form => {
  editor.saving = true
  try {
    await store.savePrivacyNoticeDraft(props.project, form)
    editor.visible = false
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err)
  } finally {
    editor.saving = false
  }
}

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
    rejectProps: { label: t(`${BASE}.cancel`), severity: 'secondary', variant: 'text' },
    acceptProps: { label: t(`${BASE}.publish`), 'data-test-id': 'pn-publish-confirm' },
    accept: publish,
  })
</script>
