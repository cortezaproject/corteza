<template>
  <CDialog
    :visible="!!review"
    :title="$t(`${T}.${isNew ? 'newTitle' : 'editTitle'}`)"
    :draggable="false"
    :data-test-id="testId"
    @update:visible="$event || $emit('close')"
  >
    <div v-if="draft" class="grid gap-4 md:grid-cols-2">
      <CFormGroup
        :input-id="`${testId}-title`"
        :label="$t(`${T}.fields.title`)"
        required
        class="md:col-span-2"
      >
        <InputText
          :id="`${testId}-title`"
          v-model="draft.title"
          :placeholder="$t(`${T}.placeholders.title`)"
          :data-test-id="`${testId}-title`"
        />
      </CFormGroup>
      <CFormGroup :input-id="`${testId}-type`" :label="$t(`${T}.fields.type`)" required>
        <CInputSelect
          v-model="draft.type"
          :input-id="`${testId}-type`"
          :options="choices('types', REVIEW_TYPES, draft.type)"
          option-label="label"
          option-value="value"
          :data-test-id="`${testId}-type`"
        />
      </CFormGroup>
      <CFormGroup :input-id="`${testId}-frequency`" :label="$t(`${T}.fields.frequency`)">
        <CInputSelect
          v-model="draft.frequency"
          :input-id="`${testId}-frequency`"
          :options="choices('frequencies', REVIEW_FREQUENCIES, draft.frequency)"
          option-label="label"
          option-value="value"
          :data-test-id="`${testId}-frequency`"
        />
      </CFormGroup>
      <CFormGroup
        :input-id="`${testId}-scope`"
        :label="$t(`${T}.fields.scope`)"
        class="md:col-span-2"
      >
        <MarkdownTextarea
          :id="`${testId}-scope`"
          v-model="draft.scope"
          rows="2"
          auto-resize
          :placeholder="$t(`${T}.placeholders.scope`)"
          :data-test-id="`${testId}-scope`"
        />
      </CFormGroup>
      <CFormGroup :input-id="`${testId}-reviewer`" :label="$t(`${T}.fields.reviewer`)" required>
        <CInputUser
          :placeholder="$t('project.console.panel.noOwner')"
          v-model="draft.reviewerID"
          :input-id="`${testId}-reviewer`"
          :users="members.map(m => m.id)"
          :data-test-id="`${testId}-reviewer`"
        />
      </CFormGroup>
      <CFormGroup :input-id="`${testId}-status`" :label="$t(`${T}.fields.status`)">
        <CInputSelect
          v-model="draft.status"
          :input-id="`${testId}-status`"
          :options="choices('statuses', REVIEW_STATUSES, draft.status)"
          option-label="label"
          option-value="value"
          :data-test-id="`${testId}-status`"
        />
      </CFormGroup>
      <CFormGroup :label="$t(`${T}.fields.due`)">
        <CInputDateTime v-model="draft.due" only-date :data-test-id="`${testId}-due`" />
      </CFormGroup>
      <CFormGroup :input-id="`${testId}-approver`" :label="$t(`${T}.fields.approver`)">
        <CInputUser
          :placeholder="$t('project.console.panel.noOwner')"
          v-model="draft.approverID"
          :input-id="`${testId}-approver`"
          :users="members.map(m => m.id)"
          :data-test-id="`${testId}-approver`"
        />
      </CFormGroup>
      <CFormGroup :input-id="`${testId}-revision`" :label="$t(`${T}.fields.revision`)">
        <CInputSelect
          v-model="draft.revision"
          :input-id="`${testId}-revision`"
          :options="choices('revisions', REVIEW_REVISIONS, draft.revision)"
          option-label="label"
          option-value="value"
          :data-test-id="`${testId}-revision`"
        />
      </CFormGroup>
      <CFormGroup :label="$t(`${T}.fields.backlog`)" class="md:col-span-2">
        <CInputTags
          v-model="draft.backlog"
          :placeholder="$t(`${T}.placeholders.backlog`)"
          :test-id="`${testId}-backlog`"
        />
      </CFormGroup>
    </div>
    <template #footer>
      <Button
        size="small"
        :label="$t('general.label.cancel')"
        severity="secondary"
        variant="text"
        :data-test-id="`${testId}-cancel`"
        @click="$emit('close')"
      />
      <Button
        size="small"
        :label="$t(`${T}.${isNew ? 'create' : 'save'}`)"
        :disabled="!draft || !draft.title.trim()"
        :data-test-id="`${testId}-save`"
        @click="$emit('save', draft)"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  REVIEW_FREQUENCIES,
  REVIEW_REVISIONS,
  REVIEW_STATUSES,
  REVIEW_TYPES,
  withValue,
} from '../../config/knowledgeRegister'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

// One review of a knowledge base, new or being edited, in a dialog; the
// review goes back to the entry on save and is persisted with it.
const props = defineProps({
  review: { type: Object, default: null },
  isNew: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  testId: { type: String, default: 'kr-review' },
})

defineEmits(['save', 'close'])

const { CInputDateTime, CInputSelect, CInputTags, CInputUser } = components

const T = 'project.console.knowledgeRegister.review'
const { t, te } = useI18n()

const draft = ref(null)
watch(
  () => props.review,
  r => (draft.value = r ? JSON.parse(JSON.stringify(r)) : null),
  { immediate: true },
)

const label = (group, key) => {
  const path = `${T}.${group}.${key}`
  return key && te(path) ? t(path) : key || '—'
}

const choices = (group, keys, value) =>
  withValue(keys, value).map(k => ({ value: k, label: label(group, k) }))

defineExpose({ draft: computed(() => draft.value) })
</script>
