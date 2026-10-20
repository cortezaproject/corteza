<template>
  <span
    class="inline-flex items-center gap-1.5 rounded-full border border-surface bg-surface py-0.5 pl-0.5 text-xs font-medium text-color whitespace-nowrap"
    :class="removable ? 'pr-1' : 'pr-2.5'"
  >
    <CUserAvatar :userID="userID" :user="user" :name="name" tooltip="" />
    {{ name }}
    <button
      v-if="removable"
      v-tooltip.bottom="removeLabel"
      type="button"
      class="w-5 h-5 rounded-full grid place-items-center text-muted-color hover:bg-emphasis hover:text-color"
      :aria-label="removeLabel"
      :disabled="busy"
      :data-test-id="testId"
      @click="$emit('remove')"
    >
      <i class="pi text-xs" :class="busy ? 'pi-spin pi-spinner' : 'pi-times'" />
    </button>
  </span>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

// A person holding a role: their avatar as on a card, full name and, when
// removable, a ×. `user` is the directory's entry when the caller holds it;
// `userID` lets the avatar look them up otherwise.
const { CUserAvatar } = components

defineProps({
  name: { type: String, required: true },
  userID: { type: String, default: '' },
  user: { type: Object, default: null },
  removable: { type: Boolean, default: false },
  removeLabel: { type: String, default: '' },
  busy: { type: Boolean, default: false },
  testId: { type: String, default: undefined },
})

defineEmits(['remove'])
</script>
