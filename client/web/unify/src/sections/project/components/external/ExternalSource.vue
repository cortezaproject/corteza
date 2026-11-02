<template>
  <CPanel>
    <PartHeading :title="$t(`${X}.source`)" :text="$t(`${X}.sourceHint`)" />
    <div class="grid gap-3 sm:grid-cols-2">
      <CFormGroup :input-id="`${testId}-source-version`" :label="$t(`${X}.sourceVersion`)">
        <InputText
          :id="`${testId}-source-version`"
          v-model="source.version"
          :disabled="!editable"
          :placeholder="editable ? 'v1.0.0' : ''"
          :data-test-id="`${testId}-source-version`"
        />
      </CFormGroup>
      <CFormGroup
        :input-id="`${testId}-source-ref`"
        :label="$t(`${X}.sourceRef`)"
        :description="$t(`${X}.sourceRefHint`)"
      >
        <InputText
          :id="`${testId}-source-ref`"
          v-model="source.ref"
          :disabled="!editable"
          :placeholder="editable ? 'v1.0.0 or 3f2a9c1' : ''"
          :data-test-id="`${testId}-source-ref`"
        />
      </CFormGroup>
    </div>
    <CFormGroup :input-id="`${testId}-source-repo`" :label="$t(`${X}.sourceRepo`)">
      <InputText
        :id="`${testId}-source-repo`"
        v-model="source.repo"
        :disabled="!editable"
        :placeholder="editable ? repoPlaceholder : ''"
        :data-test-id="`${testId}-source-repo`"
      />
    </CFormGroup>
    <CFormGroup :input-id="`${testId}-source-note`" :label="$t(`${X}.sourceNote`)">
      <Textarea
        :id="`${testId}-source-note`"
        v-model="source.note"
        auto-resize
        rows="2"
        :disabled="!editable"
        :placeholder="editable ? $t(`${X}.sourceNotePlaceholder`) : ''"
        :data-test-id="`${testId}-source-note`"
      />
    </CFormGroup>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import PartHeading from '../shared/PartHeading.vue'

// The source of this version of an External Form or a Progressive web app: a
// repository, pinned to a tag or commit, so it can be handed over.
const { CPanel } = components

defineProps({
  editable: { type: Boolean, default: false },
  repoPlaceholder: { type: String, default: '' },
  testId: { type: String, required: true },
})

// { version, repo, ref, note }, edited in place.
const source = defineModel({ type: Object, required: true })

const X = 'project.console.external'
</script>
