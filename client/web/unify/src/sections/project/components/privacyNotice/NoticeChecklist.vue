<template>
  <div class="flex flex-col gap-3" data-test-id="pn-checklist">
    <div class="flex flex-col gap-0.5 min-w-0">
      <span class="text-item-title whitespace-normal break-words">{{ $t(`${C}.title`) }}</span>
      <span class="text-description" data-test-id="pn-checklist-count">
        {{ $t(`${C}.count`, { n: modelValue.length, total: NOTICE_CHECKLIST.length }) }}
      </span>
      <span class="text-caption whitespace-normal break-words">
        {{ $t(readonly ? `${C}.readHint` : `${C}.hint`) }}
      </span>
    </div>
    <ul v-if="readonly" class="m-0 p-0 list-none flex flex-col gap-2">
      <li
        v-for="item in options"
        :key="item.value"
        class="flex items-start gap-2"
        :data-test-id="item.testId"
        :data-state="modelValue.includes(item.value) ? 'on' : 'off'"
      >
        <i
          :class="[
            'pi mt-0.5',
            modelValue.includes(item.value)
              ? 'pi-check-circle text-primary'
              : 'pi-circle text-muted-color',
          ]"
        />
        <span class="flex flex-col min-w-0">
          <span class="text-body whitespace-normal break-words">{{ item.label }}</span>
          <span class="text-caption">{{ item.hint }}</span>
        </span>
      </li>
    </ul>
    <CInputChoices
      v-else
      :model-value="modelValue"
      :options="options"
      multiple
      input-id="pn-checklist"
      @update:model-value="$emit('update:modelValue', noticeChecklist($event))"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { NOTICE_CHECKLIST, noticeChecklist } from '../../config/endUsers'

// What GDPR Arts. 13–14 ask a privacy notice to say, ticked by its author as
// the text covers it; read-only on a published version.
defineProps({
  modelValue: { type: Array, default: () => [] },
  readonly: { type: Boolean, default: false },
})

defineEmits(['update:modelValue'])

const C = 'project.console.endUsers.notice.checklist'

const { CInputChoices } = components
const { t } = useI18n()

const options = computed(() =>
  NOTICE_CHECKLIST.map(i => ({
    value: i.key,
    label: t(`${C}.items.${i.key}`),
    hint: t(`${C}.art`, { ref: i.ref }),
    testId: `pn-checklist-${i.key}`,
  })),
)
</script>
