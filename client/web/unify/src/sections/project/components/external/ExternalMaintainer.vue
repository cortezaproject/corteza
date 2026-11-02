<template>
  <CPanel>
    <PartHeading :title="$t(`${X}.maintainer`)" :text="$t(`${X}.maintainerHint`)" />
    <CSegmented
      v-model="maintainer.type"
      option-value="key"
      :options="types"
      :disabled="!editable"
      :test-id="`${testId}-maintainer-type`"
    />
    <CFormGroup
      v-if="maintainer.type === 'person'"
      :input-id="`${testId}-maintainer-user`"
      :label="$t(`${X}.maintainerUser`)"
    >
      <CInputSelect
        v-model="maintainer.userID"
        :input-id="`${testId}-maintainer-user`"
        :options="memberOptions"
        option-label="name"
        option-value="id"
        :disabled="!editable"
        :placeholder="ph(`${X}.maintainerUserPlaceholder`)"
        :data-test-id="`${testId}-maintainer-user`"
      />
    </CFormGroup>
    <CFormGroup
      v-else-if="maintainer.type"
      :input-id="`${testId}-maintainer-name`"
      :label="$t(`${X}.maintainerName.${maintainer.type}`)"
    >
      <InputText
        :id="`${testId}-maintainer-name`"
        v-model="maintainer.name"
        :disabled="!editable"
        :placeholder="ph(`${X}.maintainerNamePlaceholder.${maintainer.type}`)"
        :data-test-id="`${testId}-maintainer-name`"
      />
    </CFormGroup>
    <CFormGroup
      v-if="maintainer.type"
      :input-id="`${testId}-maintainer-contact`"
      :label="$t(`${X}.maintainerContact`)"
    >
      <InputText
        :id="`${testId}-maintainer-contact`"
        v-model="maintainer.contact"
        :disabled="!editable"
        :placeholder="ph(`${X}.maintainerContactPlaceholder`)"
        :data-test-id="`${testId}-maintainer-contact`"
      />
    </CFormGroup>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { MAINTAINERS } from '../../config/external'
import PartHeading from '../shared/PartHeading.vue'

// Who maintains an External Form or a Progressive web app: a project member
// picked from the project's members, or an AI or an organisation by name, and
// how to reach them.
const { CInputSelect, CPanel, CSegmented } = components

const props = defineProps({
  // The project's members: { id, name, email }.
  members: { type: Array, default: () => [] },
  editable: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

// { type, userID, name, contact }, edited in place.
const maintainer = defineModel({ type: Object, required: true })

const X = 'project.console.external'

const { t } = useI18n()

const types = computed(() => MAINTAINERS.map(key => ({ key, label: t(`${X}.maintainers.${key}`) })))

// A member no longer in the project still shows, by ID, so it can be changed.
const memberOptions = computed(() => {
  const id = maintainer.value.userID
  return id && !props.members.some(m => m.id === id)
    ? [...props.members, { id, name: t(`${X}.missingMember`, { id }) }]
    : props.members
})

// A field's placeholder, shown only while it can be edited.
const ph = key => (props.editable ? t(key) : '')
</script>
