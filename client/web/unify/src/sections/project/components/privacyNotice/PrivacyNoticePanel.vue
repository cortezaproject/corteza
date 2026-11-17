<template>
  <div v-if="mode === 'edit'" class="flex flex-col" data-test-id="pn-editor">
    <PanelHeader
      :title="$t(`${BASE}.editor.title`, { number: nextNumber })"
      :subtitle="$t(`${BASE}.editor.subtitle`, { number: nextNumber })"
      :icon="NOTICE.icon"
      :tint="NOTICE.hue"
      :back-label="$t('project.console.endUsers.back')"
      back-test-id="pn-back"
      :editable="canManage"
      savable
      :save-label="$t(`${BASE}.editor.save`)"
      save-test-id="pn-editor-save"
      :can-save="!!form.title.trim()"
      :dirty="dirty"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      @back="$emit('close')"
      @save="save"
    >
      <template v-if="notice.draft && !dirty" #actions>
        <Button
          :label="$t(`${BASE}.publish`)"
          icon="pi pi-send"
          size="small"
          :loading="publishing"
          data-test-id="pn-publish"
          @click="confirmPublish"
        />
      </template>
    </PanelHeader>

    <PanelBody>
      <CNotice tone="info" data-test-id="pn-not-consent">
        {{ $t(`${BASE}.editor.notConsent`) }}
      </CNotice>
      <CPanel>
        <CFormGroup input-id="pn-title" :label="`${$t(`${BASE}.editor.noticeTitle`)} *`">
          <InputText
            id="pn-title"
            v-model="form.title"
            :disabled="!canManage"
            data-test-id="pn-editor-title"
          />
        </CFormGroup>
        <div class="flex flex-wrap items-start gap-6">
          <CFormGroup
            input-id="pn-body"
            :label="$t(`${BASE}.editor.body`)"
            :description="$t(`${BASE}.editor.bodyHint`)"
            class="min-w-0"
            style="flex: 999 1 26rem"
          >
            <MarkdownTextarea
              id="pn-body"
              v-model="form.body"
              rows="14"
              auto-resize
              class="text-sm leading-relaxed"
              :disabled="!canManage"
              :placeholder="$t(`${BASE}.editor.bodyPlaceholder`)"
              data-test-id="pn-editor-body"
            />
          </CFormGroup>
          <NoticeChecklist
            v-model="form.checklist"
            :readonly="!canManage"
            class="min-w-0"
            style="flex: 1 1 16rem"
          />
        </div>
      </CPanel>
    </PanelBody>

    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectPrivacyNotice')"
      :conflict="saving.conflict.value"
      :busy="saving.status.value === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
  </div>

  <div v-else-if="mode === 'history'" class="flex flex-col" data-test-id="pn-history-dialog">
    <PanelHeader
      :title="$t(`${BASE}.historyTitle`)"
      :subtitle="$t(`${BASE}.versionCount`, { count: notice.versions.length })"
      :icon="NOTICE.icon"
      :tint="NOTICE.hue"
      :back-label="$t('project.console.endUsers.back')"
      back-test-id="pn-back"
      @back="$emit('close')"
    />
    <PanelBody>
      <CPanel>
        <ul class="flex flex-col gap-2">
          <li
            v-for="v in notice.versions"
            :key="v.id"
            class="flex items-center gap-3 rounded-lg border border-surface px-3 py-2"
            :data-test-id="`pn-history-v${v.number}`"
          >
            <CPill
              :tone="
                v.publishedAt ? (v.id === notice.current?.id ? 'positive' : 'gray') : 'attention'
              "
              variant="outline"
            >
              v{{ v.number }}
            </CPill>
            <div class="flex-1 min-w-0">
              <div class="text-body font-medium">
                {{ v.title }}
              </div>
              <div class="text-caption">
                {{ versionMeta(v) }}
              </div>
            </div>
            <Button
              :label="$t(`${BASE}.read`)"
              severity="secondary"
              text
              size="small"
              @click="$emit('open', String(v.id))"
            />
          </li>
        </ul>
      </CPanel>
    </PanelBody>
  </div>

  <div v-else-if="version" class="flex flex-col" data-test-id="pn-read-dialog">
    <PanelHeader
      :title="version.title"
      :subtitle="versionMeta(version)"
      :icon="NOTICE.icon"
      :tint="NOTICE.hue"
      :back-label="$t('project.console.endUsers.back')"
      back-test-id="pn-back"
      @back="$emit('close')"
    />
    <PanelBody>
      <CPanel>
        <div class="flex flex-wrap items-start gap-6">
          <MarkdownText
            :source="version.body"
            class="text-sm text-color leading-relaxed min-w-0"
            style="flex: 999 1 26rem"
            data-test-id="pn-read-body"
          />
          <NoticeChecklist
            :model-value="version.checklist"
            readonly
            class="min-w-0"
            style="flex: 1 1 16rem"
          />
        </div>
      </CPanel>
    </PanelBody>
  </div>

  <PanelMissing
    v-else
    :back-label="$t('project.console.endUsers.back')"
    back-test-id="pn-back"
    @back="$emit('close')"
  />
</template>

<script setup>
import { components, resourceKind } from '@planetcrust/human-vue'
import { useConfirm } from 'primevue/useconfirm'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import MarkdownText from '@/components/MarkdownText.vue'
import { usePaneForm } from '../../composables/usePaneForm'
import { noticeSnapshot } from '../../config/endUsers'
import { useConsoleStore } from '../../stores/console'
import { formatDay } from '../../utils/time'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import NoticeChecklist from './NoticeChecklist.vue'

// The project's privacy notice open in its section's pane, by `item`: `edit`
// is the draft of the next version, with Save and, once saved, Publish;
// `history` lists every version; any other value is one version to read.
// Shared by every version of the project.
const props = defineProps({
  project: { type: Object, required: true },
  item: { type: String, required: true },
  canManage: { type: Boolean, default: false },
})

defineEmits(['close', 'open'])

const BASE = 'project.console.endUsers.notice'
const NOTICE = resourceKind('system:project-privacy-notice')

const { CNotice, CPanel, CPill, CSaveConflictDialog } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const confirm = useConfirm()
const store = useConsoleStore()

const notice = computed(() => store.privacyNoticeFor(props.project))

const mode = computed(() => (['edit', 'history'].includes(props.item) ? props.item : 'read'))

const version = computed(() => notice.value.versions.find(v => String(v.id) === props.item))

const nextNumber = computed(
  () => notice.value.draft?.number || (notice.value.versions[0]?.number || 0) + 1,
)

const nameOf = id => store.userById(id)?.name || id

const publishedLabel = v =>
  v.publishedBy
    ? t(`${BASE}.publishedBy`, {
        date: formatDay(v.publishedAt, locale.value),
        name: nameOf(v.publishedBy),
      })
    : t(`${BASE}.published`, { date: formatDay(v.publishedAt, locale.value) })

const versionMeta = v => {
  const label = v.publishedAt
    ? publishedLabel(v)
    : t(`${BASE}.draftMeta`, { date: formatDay(v.editedAt, locale.value) })
  return `${t(`${BASE}.versionN`, { number: v.number })} · ${label}`
}

// --- the draft ------------------------------------------------------------------

// What the editor opens on: the draft, else the current version, else blank.
const from = computed(() => notice.value.draft || notice.value.current || null)

// The draft as edited, kept until Save; a save stores it as the draft.
const {
  form,
  saving,
  save: saveDraft,
  dirty,
} = usePaneForm({
  item: () => from.value,
  key: () => `${props.item}:${from.value?.id || ''}`,
  toForm: f => ({
    title: f?.title || '',
    body: f?.body || '',
    checklist: [...(f?.checklist || [])],
  }),
  snapshot: noticeSnapshot,
  write: async (f, { overwrite } = {}) => {
    await store.savePrivacyNoticeDraft(props.project, {
      title: f.title.trim(),
      body: f.body,
      checklist: f.checklist,
      updatedAt: overwrite ? null : from.value?.editedAt,
    })
    return from.value
  },
  reload: () => store.loadPrivacyNotice(props.project),
  editable: computed(() => mode.value === 'edit' && props.canManage),
  onError: err => $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err),
})

const save = () => form.title.trim() && saveDraft()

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
