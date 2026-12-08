<template>
  <CEditorSection
    v-for="g in groups"
    :id="g.key"
    :key="g.key"
    :icon="ICONS[g.key]"
    :title="$t(`${BASE}.groups.${g.key}.title`)"
    :description="`${$t(`${BASE}.groups.${g.key}.blurb`)} ${$t('compose.settings.projects.encryption.declaredNote')}`"
    flush
    :data-test-id="`projects-enc-${g.key}`"
  >
    <template #actions>
      <CPill v-if="report" :tone="g.tone">{{ $t(`${BASE}.chips.${g.chip}`) }}</CPill>
    </template>
    <div
      v-for="r in g.rows"
      :key="r.key"
      class="flex flex-col sm:flex-row sm:items-start gap-1 sm:gap-3 px-4 py-3 border-b border-surface last:border-b-0"
      :data-test-id="`projects-enc-row-${r.key}`"
    >
      <label
        :for="DECLARED.includes(r.key) ? `projects-enc-${r.key}` : undefined"
        :class="LABEL"
        class="sm:w-52 sm:shrink-0 sm:pt-0.5"
      >
        {{ $t(`${BASE}.rows.${r.key}.label`) }}
      </label>
      <div class="flex-1 min-w-0">
        <template v-if="DECLARED.includes(r.key)">
          <InputText
            :id="`projects-enc-${r.key}`"
            :model-value="declared[r.key]"
            size="small"
            class="w-full"
            :placeholder="$t(`compose.settings.projects.encryption.placeholders.${r.key}`)"
            :data-test-id="`projects-encryption-${r.key}`"
            @update:model-value="emit('update', r.key, $event)"
          />
        </template>
        <template v-else>
          <span
            class="block text-sm font-medium whitespace-normal break-words"
            :class="{ 'text-muted-color': r.unknown || !report }"
          >
            {{ report ? value(r) : $t(`${BASE}.unknown`) }}
          </span>
          <span
            v-if="report && note(r)"
            class="block mt-0.5 text-caption whitespace-normal break-words"
          >
            {{ note(r) }}
          </span>
        </template>
      </div>
    </div>
  </CEditorSection>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { DECLARED, encryption } from '@/sections/project/config/encryption'
import { encryptionText } from '@/sections/project/components/encryption/encryptionText'

// A project's Setup › Encryption, laid out the same, for the organisation to
// declare in: the rows the server reports read-only, the DECLARED rows as
// inputs showing `declared` (by row key) and emitting `update` (key, value).
const props = defineProps({
  declared: { type: Object, required: true },
  // The server's encryption report; null while it could not be read
  report: { type: Object, default: null },
})
const emit = defineEmits(['update'])

const { CEditorSection, CPill } = components
const { t, te } = useI18n()

const BASE = 'project.console.encryption'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'
const ICONS = { transit: 'pi pi-wifi', rest: 'pi pi-database' }

const { value, note } = encryptionText(t, te)

const groups = computed(() => encryption(props.report || {}, { encryption: props.declared }))
</script>
