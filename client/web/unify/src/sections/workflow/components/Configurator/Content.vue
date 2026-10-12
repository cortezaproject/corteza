<template>
  <div class="configurator-section">
    <CFormGroup :label="$t('steps.content.configurator.content-label')">
      <c-rich-text-input
        v-model="label"
        min-body-height="min(12.5rem, 35vh)"
        :labels="{
          urlPlaceholder: $t('steps.content.configurator.urlPlaceholder'),
          ok: $t('steps.content.configurator.ok'),
        }"
        @input="$emit('update-value', $event)"
      />
    </CFormGroup>
  </div>
</template>

<script>
import base from './base.vue'
import { components } from '@planetcrust/human-vue'
const { CRichTextInput } = components

export default {
  components: {
    CRichTextInput,
  },

  extends: base,

  computed: {
    label: {
      get() {
        return this.item.node.value
      },

      set(label) {
        this.item.node.value = label
      },
    },
  },
}
</script>
